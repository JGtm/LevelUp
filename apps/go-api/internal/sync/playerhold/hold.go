// Package playerhold : tenue de la base d'un joueur par un travail long (après-synchronisation,
// recalcul des notes). Voir Hold.
package playerhold

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/platform/dblease"
	"levelup/go-api/internal/platform/verrous"
)

// CounterRefused compte les travaux longs dont la prise ou la reprise du verrou
// d'écriture de la base du joueur a échoué : le travail s'est arrêté sans écrire cette base.
const CounterRefused = "player_write_hold_refused_total"

// ErrClosed : reprise demandée sur une tenue déjà rendue.
var ErrClosed = errors.New("tenue de la base du joueur déjà rendue")

// workTurns porte le TOUR DE TRAVAIL LONG de chaque base de joueur (clé : chemin de la
// base), servi dans l'ordre d'arrivée.
var workTurns verrous.Jetons

// Hold est la tenue de la base d'un joueur par un travail long. Elle réunit deux
// prises :
//
//   - le TOUR DE TRAVAIL LONG, tenu d'un seul tenant de Acquire à Release. Deux
//     travaux longs du même joueur qui le prennent ne s'entrelacent jamais, même quand l'un a rendu
//     le verrou : deux rejeux des notes croisés (sentinelle de remise à zéro puis rejeu complet)
//     donneraient une chaîne fausse. Les écrivains courts (persistance des matchs, accueil,
//     `sync_meta`) ne le prennent pas. Le tour n'ordonne que ceux qui le prennent, dans ce
//     processus : le post-score de la synchronisation en direct de Halo 5 rejoue le LUSR
//     incrémental sans le tour ni le verrou du joueur, et peut écrire entre deux rafales d'un
//     rejeu complet du même joueur ;
//   - le VERROU D'ÉCRITURE de la base (dblease.KindPlayer, ADR 0013), que le travail rend
//     (Yield) pendant ses étapes qui n'écrivent pas cette base et reprend (Resume) avant d'y
//     écrire : un écrivain court passe pendant ce temps.
//
// Invariants :
//   - l'ordre de prise est toujours tour puis verrou, et la libération verrou puis tour ; aucun
//     détenteur du verrou n'attend le tour (un écrivain court ne prend jamais le tour, un travail
//     long ne prend le tour qu'en ne tenant rien) : pas d'attente croisée entre les deux ;
//   - le détenteur n'écrit la base du joueur qu'entre une prise réussie (Acquire, Resume) et le
//     Yield suivant. Une reprise refusée (contexte fini) laisse le verrou rendu et rend l'erreur :
//     l'appelant saute ses écritures restantes ;
//   - un pointeur nil est une tenue « sans cession » : Yield ne fait rien, Resume rend nil. C'est
//     le cas d'un appelant qui tient lui-même le verrou pour tout son travail (synchronisation
//     sans file d'écriture, outils, tests).
type Hold struct {
	path string
	turn *verrous.Jeton

	mu    sync.Mutex
	lease *dblease.LeasedWriter // nil quand le verrou est rendu
	done  bool                  // Release passé : plus de reprise
}

// SeuilAttenteLongue : au-delà, l'attente d'une tenue (tour puis verrou) est journalisée en
// avertissement. C'est le délai d'un écrivain court (dblease.PlayerLeaseTimeout) : un travail long
// qui attend davantage attend derrière un autre travail long du même joueur.
const SeuilAttenteLongue = dblease.PlayerLeaseTimeout

// seuilAttente vaut SeuilAttenteLongue ; les tests du paquet l'abaissent.
var seuilAttente = SeuilAttenteLongue

// Acquire prend le tour de travail long de la base `path`, puis son verrou
// d'écriture. `qui` nomme le travail qui attend, pour le journal. L'attente des deux n'est bornée
// que par ctx ; au-delà de SeuilAttenteLongue elle est journalisée en avertissement (durée du tour,
// du verrou, issue). Un échec ne laisse rien de tenu et est compté (CounterRefused).
func Acquire(ctx context.Context, path, qui string) (*Hold, error) {
	turn := workTurns.De(path)
	a := attenteTenue{qui: qui, path: path, debut: time.Now()}
	if err := turn.Prendre(ctx); err != nil {
		a.tourPris = time.Now()
		a.noter(ctx)
		observability.IncCounter(CounterRefused)
		return nil, fmt.Errorf("tour de travail de la base joueur %s: %w", path, errors.Join(dblease.ErrDBLocked, err))
	}
	a.tourPris = time.Now()
	lease, err := dblease.AcquireWriterCtx(ctx, nil, path, dblease.KindPlayer)
	if err != nil {
		turn.Rendre()
		a.noter(ctx)
		observability.IncCounter(CounterRefused)
		return nil, fmt.Errorf("verrou d'écriture de la base joueur %s: %w", path, err)
	}
	a.prise = true
	a.noter(ctx)
	return &Hold{path: path, turn: turn, lease: lease}, nil
}

// attenteTenue décrit l'attente d'une tenue : qui attend, quelle base, quand l'attente a commencé,
// quand le tour a été pris (début de l'attente du verrou), et si la tenue est prise.
type attenteTenue struct {
	qui, path       string
	debut, tourPris time.Time
	prise           bool
}

// noter journalise l'attente : avertissement au-delà de seuilAttente, debug sinon.
func (a attenteTenue) noter(ctx context.Context) {
	fin := time.Now()
	attente := fin.Sub(a.debut)
	attrs := []any{"qui", a.qui, "path", a.path, "prise", a.prise, "attente_ms", attente.Milliseconds(),
		"attente_tour_ms", a.tourPris.Sub(a.debut).Milliseconds(), "attente_verrou_ms", fin.Sub(a.tourPris).Milliseconds()}
	if attente > seuilAttente {
		slog.WarnContext(ctx, "tenue de la base joueur : attente longue", append(attrs, "seuil_ms", seuilAttente.Milliseconds())...)
		return
	}
	slog.DebugContext(ctx, "tenue de la base joueur : attente", attrs...)
}

// Yield rend le verrou d'écriture, en gardant le tour. Sans effet si le verrou est déjà rendu ou
// si la tenue est nil. `step` nomme l'étape qui commence, pour le journal.
func (h *Hold) Yield(ctx context.Context, step string) {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.lease == nil {
		return
	}
	h.lease.Release()
	h.lease = nil
	slog.DebugContext(ctx, "verrou de la base joueur rendu", "path", h.path, "step", step)
}

// Resume reprend le verrou d'écriture, en attendant au plus la fin de ctx. Sans effet s'il est
// déjà tenu. Un refus est compté et rend une erreur qui enveloppe dblease.ErrDBLocked ; le verrou
// reste rendu.
func (h *Hold) Resume(ctx context.Context, step string) error {
	if h == nil {
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.done {
		return fmt.Errorf("reprise du verrou de la base joueur %s avant %s: %w", h.path, step, ErrClosed)
	}
	if h.lease != nil {
		return nil
	}
	start := time.Now()
	lease, err := dblease.AcquireWriterCtx(ctx, nil, h.path, dblease.KindPlayer)
	if err != nil {
		observability.IncCounter(CounterRefused)
		return fmt.Errorf("reprise du verrou de la base joueur %s avant %s: %w", h.path, step, err)
	}
	h.lease = lease
	slog.DebugContext(ctx, "verrou de la base joueur repris", "path", h.path, "step", step,
		"wait_ms", time.Since(start).Milliseconds())
	return nil
}

// Release rend le verrou s'il est tenu, puis le tour. Idempotent ; sans effet sur une tenue nil.
func (h *Hold) Release() {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.done {
		return
	}
	h.done = true
	if h.lease != nil {
		h.lease.Release()
		h.lease = nil
	}
	h.turn.Rendre()
}
