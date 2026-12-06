package verrous

import (
	"context"
	"sync"
	"time"
)

// Jetons associe à chaque clé un Jeton : une place unique, servie dans l'ordre d'arrivée, dont
// l'attente se borne par un contexte ou un délai. Il complète Registre (verrous `sync.Mutex`,
// sans ordre ni attente bornée) pour les tenues qui se rendent et se reprennent pendant qu'on
// attend derrière elles.
//
// Même contrat que Registre : la valeur zéro est prête, le registre est sûr en concurrence et
// ne rétrécit jamais (retirer le jeton d'une clé tenue en ferait naître un second).
type Jetons struct {
	mu     sync.Mutex
	parCle map[string]*Jeton
}

// De rend le jeton d'une clé, créé au premier appel ; deux appels pour la même clé rendent le
// MÊME jeton.
func (r *Jetons) De(cle string) *Jeton {
	r.mu.Lock()
	defer r.mu.Unlock()
	if j, ok := r.parCle[cle]; ok {
		return j
	}
	if r.parCle == nil {
		r.parCle = map[string]*Jeton{}
	}
	j := &Jeton{place: make(chan struct{}, 1)}
	r.parCle[cle] = j
	return j
}

// Jeton est une place exclusive. Invariants :
//   - un seul détenteur à la fois ;
//   - ORDRE D'ARRIVÉE : à chaque Rendre, la place passe directement au plus ancien demandeur
//     encore en attente (file des envois bloqués du canal, servie dans l'ordre par le moteur
//     Go). Un détenteur qui rend puis reprend aussitôt se range derrière ceux qui attendaient :
//     aucun demandeur n'attend sans fin derrière un détenteur qui rend et reprend ;
//   - un demandeur qui renonce (contexte, délai) quitte la file sans prendre la place.
//
// La place est un canal de capacité 1 : prendre = y déposer, rendre = la retirer.
type Jeton struct {
	place chan struct{}
}

// Prendre attend la place jusqu'à l'obtenir ou jusqu'à la fin de ctx. Un contexte déjà fini est
// refusé AVANT toute tentative, même place libre : une prise sur un contexte mort (arrêt du
// processus) ne doit jamais réussir.
func (j *Jeton) Prendre(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if j.EssayerDePrendre() {
		return nil
	}
	select {
	case j.place <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// PrendreAvant attend la place au plus `delai` et dit si elle est prise. Un délai nul ou négatif
// fait un essai unique.
func (j *Jeton) PrendreAvant(delai time.Duration) bool {
	if j.EssayerDePrendre() {
		return true
	}
	if delai <= 0 {
		return false
	}
	minuterie := time.NewTimer(delai)
	defer minuterie.Stop()
	select {
	case j.place <- struct{}{}:
		return true
	case <-minuterie.C:
		return false
	}
}

// EssayerDePrendre prend la place si elle est libre ET qu'aucun demandeur n'attend déjà (la
// place rendue est remise au premier d'entre eux), sans attendre. Place libre implique file
// vide : cet essai ne double donc personne, et Prendre / PrendreAvant le font d'abord pour
// éviter la mise en file quand la place est libre.
func (j *Jeton) EssayerDePrendre() bool {
	select {
	case j.place <- struct{}{}:
		return true
	default:
		return false
	}
}

// Rendre libère la place. Rendre une place qui n'est pas prise est une faute de programmation :
// panique, comme `sync.Mutex.Unlock` sur un verrou libre.
func (j *Jeton) Rendre() {
	select {
	case <-j.place:
	default:
		panic("verrous: Rendre d'un jeton qui n'est pas pris")
	}
}
