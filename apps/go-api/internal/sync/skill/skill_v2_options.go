package skill

// skill_v2_options.go — options d'un cycle du shadow LUSR v2. Variadiques : les appelants
// qui n'en ont pas (replay shadow-only, tests) restent inchangés.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync/atomic"

	skillv2 "levelup/go-api/internal/analysis/skill_v2"
)

// ErrCanonicalWriteHeld signale qu'au moins une écriture canonical (match_skill_rank) a
// échoué pendant un cycle : le filigrane de son groupe est tenu, le match n'a pas de note
// et ne sera retenté qu'au cycle suivant. Rendu seulement avec WithErrorOnHeldWrites.
var ErrCanonicalWriteHeld = errors.New("écriture LUSR canonical tenue")

// MedalExploitLoader rend le score brut d'exploit médailles par match_id du joueur traité,
// lu sur un handle de LECTURE shared. Il vit dans internal/sync (metadata DB, difficulté des
// médailles) ; le paquet skill n'importe pas sync, d'où l'injection.
type MedalExploitLoader func(ctx context.Context, sharedDB *sql.DB) map[string]float64

// ShadowOption règle un cycle du shadow LUSR v2.
type ShadowOption func(*shadowOptions)

type shadowOptions struct {
	// ownerOnly : ne persister que l'état du joueur traité (RunLUSRV2ShadowOwnerOnly).
	ownerOnly bool
	// medalExploit : nil = pas de score d'exploit (composante absente des 8).
	medalExploit MedalExploitLoader
	// matchFailures : compte les matchs dont le calcul ou l'écriture a échoué (nil : pas de comptage).
	matchFailures *atomic.Int64
	// errorOnHeldWrites : un cycle qui a tenu au moins une écriture canonical rend
	// ErrCanonicalWriteHeld au lieu de nil.
	errorOnHeldWrites bool
	// inMemory : rejeu complet en mémoire (WithInMemoryReplay).
	inMemory bool
	// betweenBursts : appelée entre deux rafales d'écriture (nil : rien entre les rafales).
	betweenBursts func(ctx context.Context) error
}

// WithBetweenBursts fait appeler fn entre deux rafales d'écriture d'un cycle : après une rafale,
// écrivain partagé rendu, quand il reste des matchs dans la file ; jamais avant la première ni
// après la dernière. C'est là que l'appelant rend puis reprend le verrou de la base du joueur,
// pour qu'un écrivain court passe pendant un long rejeu. Les écritures ne changent pas : chaque
// match s'écrit dans sa rafale, sous le verrou repris. Une erreur de fn arrête le cycle comme un
// contexte annulé entre deux rafales : la file n'est pas vidée, le cycle rend l'erreur
// enveloppée, et l'appelant ne range rien.
func WithBetweenBursts(fn func(ctx context.Context) error) ShadowOption {
	return func(o *shadowOptions) { o.betweenBursts = fn }
}

// WithInMemoryReplay fait tourner le cycle comme un rejeu complet (skill_v2_replay.go) : états de tous les joueurs et
// notes déjà écrites lus une fois, calcul sous des segments de LECTURE de la base partagée, états du joueur écrits en
// une seule rafale à la fin. Réservé à la variante « owner-only » : elle seule n'écrit l'état de personne d'autre, donc
// les états lus au départ restent justes. Les valeurs écrites sont celles du cycle ordinaire.
func WithInMemoryReplay() ShadowOption {
	return func(o *shadowOptions) { o.inMemory = o.ownerOnly }
}

// WithErrorOnHeldWrites fait rendre ErrCanonicalWriteHeld (avec le nombre de matchs traités)
// à un cycle dont au moins une écriture canonical a échoué. Pour les appelants qui n'ont
// pas de cycle suivant (rejeu complet, import, CLI) : sans elle, ces matchs restent sans
// note et l'appelant croit le rejeu complet. Le post-sync ne la pose pas : son prochain
// cycle retente.
func WithErrorOnHeldWrites() ShadowOption {
	return func(o *shadowOptions) { o.errorOnHeldWrites = true }
}

// heldWritesError rend l'erreur de fin de cycle demandée par WithErrorOnHeldWrites, ou nil.
func heldWritesError(cfg shadowOptions, s shadowRunStats) error {
	if !cfg.errorOnHeldWrites || s.skippedWriteFailed == 0 {
		return nil
	}
	return fmt.Errorf("RunLUSRV2Shadow: %d écriture(s) canonical tenue(s), %d match(s) traité(s): %w",
		s.skippedWriteFailed, s.processed, ErrCanonicalWriteHeld)
}

// WithMedalExploit fournit le chargeur du score d'exploit médailles, 6e composante des 8
// écrites dans lusr_component_history. Sans lui, cette composante est absente.
func WithMedalExploit(l MedalExploitLoader) ShadowOption {
	return func(o *shadowOptions) { o.medalExploit = l }
}

// WithMatchFailureCounter fait compter à n chaque match dont le chargement de l'état, le calcul,
// l'écriture de la note ou le persist de l'état échoue. Ces échecs sont journalisés sans arrêter
// la boucle : un appelant qui doit savoir que le rejeu est complet (rejeu après changement de
// formule) lit n à la fin. Sans l'option, le comportement est inchangé. Un match dont le solveur
// ne converge pas, même sans les observations de frags et de morts, n'est pas compté
// (noteComputeFailure).
func WithMatchFailureCounter(n *atomic.Int64) ShadowOption {
	return func(o *shadowOptions) { o.matchFailures = n }
}

// noteMatchFailure compte un match en échec quand un compteur est fourni.
func (c shadowRunContext) noteMatchFailure() {
	if c.matchFailures != nil {
		c.matchFailures.Add(1)
	}
}

// noteComputeFailure classe l'échec de calcul d'un match. Une non-convergence qui arrive ici a
// déjà été retentée sans les observations de frags et de morts (solveWithCountFallback) : un
// nouvel essai échouerait pareil, le rejeu est donc complet pour ce match, qui ne reçoit pas de
// note neuve. Elle est comptée à part ; toute autre erreur est un échec du match.
func (c shadowRunContext) noteComputeFailure(err error, s *shadowRunStats) {
	if errors.Is(err, skillv2.ErrNotConverged) {
		s.skippedNotConverged++
		return
	}
	c.noteMatchFailure()
}

func buildShadowOptions(ownerOnly bool, opts []ShadowOption) shadowOptions {
	o := shadowOptions{ownerOnly: ownerOnly}
	for _, opt := range opts {
		opt(&o)
	}
	return o
}
