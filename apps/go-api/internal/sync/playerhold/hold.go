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
//     travaux longs du même joueur ne s'entrelacent jamais, même quand l'un a rendu le verrou :
//     deux rejeux des notes croisés (sentinelle de remise à zéro puis rejeu complet) donneraient
//     une chaîne fausse. Les écrivains courts (persistance des matchs, accueil, `sync_meta`) ne
//     le prennent pas ;
//   - le VERROU D'ÉCRITURE de la base (dblease.KindPlayer, ADR 0013), que le travail rend
//     (Yield) pendant ses étapes qui n'écrivent pas cette base et reprend (Resume) avant d'y
//     écrire : un écrivain court passe pendant ce temps.
//
// Invariants :
//   - l'ordre de prise est toujours tour puis verrou, et la libération verrou puis tour ; aucun
//     détenteur du verrou n'attend le tour (un écrivain court ne prend jamais le tour, un travail
//     long ne prend le tour qu'en ne tenant rien) : pas d'attente croisée entre les deux ;
//   - le détenteur n'écrit la base du joueur que quand Held() est vrai. Une reprise refusée
//     (contexte fini) laisse le verrou rendu et rend l'erreur : l'appelant saute ses écritures
//     restantes ;
//   - un pointeur nil est une tenue « sans cession » : Yield ne fait rien, Resume rend nil,
//     Held rend vrai. C'est le cas d'un appelant qui tient lui-même le verrou pour tout son
//     travail (synchronisation sans file d'écriture, outils, tests).
type Hold struct {
	path string
	turn *verrous.Jeton

	mu    sync.Mutex
	lease *dblease.LeasedWriter // nil quand le verrou est rendu
	done  bool                  // Release passé : plus de reprise
}

// Acquire prend le tour de travail long de la base `path`, puis son verrou
// d'écriture. L'attente des deux n'est bornée que par ctx. Un échec ne laisse rien de tenu et est
// compté (CounterRefused).
func Acquire(ctx context.Context, path string) (*Hold, error) {
	turn := workTurns.De(path)
	start := time.Now()
	if err := turn.Prendre(ctx); err != nil {
		observability.IncCounter(CounterRefused)
		return nil, fmt.Errorf("tour de travail de la base joueur %s: %w", path, errors.Join(dblease.ErrDBLocked, err))
	}
	lease, err := dblease.AcquireWriterCtx(ctx, nil, path, dblease.KindPlayer)
	if err != nil {
		turn.Rendre()
		observability.IncCounter(CounterRefused)
		return nil, fmt.Errorf("verrou d'écriture de la base joueur %s: %w", path, err)
	}
	slog.DebugContext(ctx, "tenue de la base joueur prise", "path", path, "wait_ms", time.Since(start).Milliseconds())
	return &Hold{path: path, turn: turn, lease: lease}, nil
}

// Held dit si le verrou d'écriture est tenu en ce moment (vrai pour une tenue nil).
func (h *Hold) Held() bool {
	if h == nil {
		return true
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.lease != nil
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
