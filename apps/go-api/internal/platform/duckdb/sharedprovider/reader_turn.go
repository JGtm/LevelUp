package sharedprovider

import (
	"context"
	"log/slog"
	"time"

	"levelup/go-api/internal/platform/readbusy"
)

// reader_turn.go — le tour des lecteurs : avant de fermer la porte, un écrivain laisse passer les
// lectures qui attendent.
//
// POURQUOI. Une libération d'écrivain rouvre la base en lecture et ferme `ready`, mais un lecteur
// réveillé par `ready` doit encore être ordonnancé puis reprendre p.mu. Un écrivain qui enchaîne
// des prises sans pause (les rafales du recalcul des notes) libère puis reprend dans la même
// goroutine : il peut atteindre gateToDraining avant que le lecteur ait repris p.mu, et le lecteur
// se rendort pour toute une prise. Rien ne lui garantissait un tour.
//
// CONTRAT. gateToDraining appelle accorderTourAuxLecteurs avant de fermer la porte :
//   - tant qu'une lecture attend (Get endormi parce que l'état n'est pas « lecture »), l'écrivain
//     attend qu'elles soient toutes admises ou parties, au plus readerTurnTimeout ;
//   - si au moins une lecture attendait, il laisse ensuite une fenêtre de lecture de readerWindow,
//     comptée depuis l'admission de la dernière lecture qui attendait (p.derniereAdmission : un
//     lecteur déjà admis avant que l'écrivain regarde compte autant qu'un lecteur encore endormi) :
//     une page enchaîne plusieurs lectures l'une après l'autre, et sans fenêtre chacune attendrait
//     une prise entière ;
//   - sans lecture en attente, aucun délai.
//
// Pendant l'attente l'état reste « lecture » : un nouveau lecteur est admis directement, donc le
// nombre d'attentes ne peut que baisser. L'écrivain tient déjà le verrou dblease (aucun autre
// écrivain n'entre) et le handle reste ouvert en lecture seule : la fermeture du handle et
// l'ouverture en écriture n'ont lieu qu'au swapToRW, après la vidange des lecteurs en vol.

// defaultReaderTurnTimeout borne l'attente de l'écrivain : au-delà, il continue (WARN + compteur).
// Un lecteur réveillé n'a besoin que d'un tour d'ordonnancement et de p.mu.
const defaultReaderTurnTimeout = 500 * time.Millisecond

// defaultReaderWindow est la fenêtre de lecture laissée après le passage de lecteurs en attente.
// Une page enchaîne jusqu'à cinq lectures l'une après l'autre.
const defaultReaderWindow = 150 * time.Millisecond

// lecteurEntreEnAttenteLocked inscrit un Get qui s'endort sur `ready`. p.mu tenu.
func (p *providerImpl) lecteurEntreEnAttenteLocked() {
	p.lecteursEnAttente++
}

// lecteurAdmisLocked retire du compte d'attente un Get qui vient d'être admis et date son admission
// (début de la fenêtre de lecture). p.mu tenu.
func (p *providerImpl) lecteurAdmisLocked() {
	p.derniereAdmission = time.Now()
	p.lecteurQuitteAttenteLocked()
}

// lecteurQuitteAttenteLocked retire un Get du compte d'attente (admis, expiré, annulé ou
// provider fermé) et réveille l'écrivain quand plus personne n'attend. p.mu tenu.
func (p *providerImpl) lecteurQuitteAttenteLocked() {
	p.lecteursEnAttente--
	if p.lecteursEnAttente == 0 && p.attentesVidesCh != nil {
		close(p.attentesVidesCh)
		p.attentesVidesCh = nil
	}
}

// accorderTourAuxLecteurs laisse passer les lectures en attente puis leur laisse la fenêtre de
// lecture (cf. le contrat en tête de fichier). Rend l'erreur du contexte de l'appelant s'il est
// annulé pendant l'attente ; l'appelant rend alors le verrou d'écriture.
func (p *providerImpl) accorderTourAuxLecteurs(ctx context.Context) error {
	p.mu.Lock()
	enAttente := p.lecteursEnAttente
	if p.readerTurnTimeout <= 0 || State(p.state.Load()) != StateRO {
		p.mu.Unlock()
		return nil
	}
	var vides chan struct{}
	if enAttente > 0 {
		if p.attentesVidesCh == nil {
			p.attentesVidesCh = make(chan struct{})
		}
		vides = p.attentesVidesCh
	}
	p.mu.Unlock()

	if vides != nil {
		if expire, err := p.attendreLecteursEnAttente(ctx, vides, enAttente); err != nil || expire {
			return err
		}
	}
	return p.laisserFenetreDeLecture(ctx)
}

// attendreLecteursEnAttente attend que le canal vides se ferme (plus aucune lecture en attente),
// au plus readerTurnTimeout. expire vaut vrai quand la borne a expiré : l'écrivain continue.
func (p *providerImpl) attendreLecteursEnAttente(ctx context.Context, vides <-chan struct{}, enAttente int) (expire bool, err error) {
	debut := time.Now()
	timer := time.NewTimer(p.readerTurnTimeout)
	defer timer.Stop()
	select {
	case <-vides:
		slog.DebugContext(ctx, "provider: lecteurs en attente passés",
			"path", p.path, "lecteurs_en_attente", enAttente, "attente_ms", time.Since(debut).Milliseconds())
		return false, nil
	case <-ctx.Done():
		return false, ctx.Err()
	case <-timer.C:
		readerTurnTimeoutTotal.Add(1)
		slog.WarnContext(ctx, "provider: tour des lecteurs expiré, l'écrivain continue",
			"path", p.path, "lecteurs_en_attente", enAttente,
			"timeout_ms", p.readerTurnTimeout.Milliseconds())
		return true, nil
	}
}

// laisserFenetreDeLecture attend la fin de la fenêtre de lecture, comptée depuis l'admission de la
// dernière lecture qui attendait ; sans admission récente, aucun délai.
func (p *providerImpl) laisserFenetreDeLecture(ctx context.Context) error {
	p.mu.Lock()
	reste := time.Duration(0)
	if !p.derniereAdmission.IsZero() {
		reste = p.readerWindow - time.Since(p.derniereAdmission)
	}
	p.mu.Unlock()
	if reste <= 0 {
		return nil
	}
	slog.DebugContext(ctx, "provider: fenêtre de lecture", "path", p.path, "reste_ms", reste.Milliseconds())
	fenetre := time.NewTimer(reste)
	defer fenetre.Stop()
	select {
	case <-fenetre.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// attendreRetourLecture bloque un Get jusqu'à la prochaine ouverture de la porte (`ready`), la
// fin du délai (ErrSwapTimeout, compté) ou l'annulation du contexte de l'appelant.
func attendreRetourLecture(ctx context.Context, ready <-chan struct{}, deadline time.Time) error {
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return expirerLecture(ctx)
	}
	timer := time.NewTimer(remaining)
	defer timer.Stop()
	select {
	case <-ready:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return expirerLecture(ctx)
	}
}

// expirerLecture est l'unique point qui rend ErrSwapTimeout : il compte l'expiration puis la signale
// à la requête en cours (lectureIndisponible).
func expirerLecture(ctx context.Context) error {
	getTimeoutTotal.Add(1)
	return lectureIndisponible(ctx, ErrSwapTimeout)
}

// lectureIndisponible est l'unique point qui signale à la requête en cours (readbusy) qu'une lecture
// a été perdue parce que la base est momentanément indisponible : la requête dira « application
// occupée » sans lister chaque lecture perdue. Il couvre les trois erreurs que
// dbfault.IsSharedSwapContention range ainsi (ErrSwapTimeout, ErrSwapFailed, ErrProviderClosed) :
// tout retour de Get avec l'une d'elles passe par ici, pour que le marqueur suive ce prédicat.
func lectureIndisponible(ctx context.Context, err error) error {
	readbusy.Mark(ctx)
	return err
}
