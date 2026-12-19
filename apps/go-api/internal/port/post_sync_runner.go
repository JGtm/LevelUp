// Package port — post_sync_runner.go : interface du runner post-sync invoqué
// par le SyncEngine après chaque sync réussi (HTTP, auto-sync, CLI).
//
// Phase 4 plan stabilisation 2026-05-22 — solution B1 de
// AUDIT_ASCENSION_PIPELINE_DISCONNECTED_2026-05-21.
//
// Contexte : avant ce fix, le hook post-sync (deltas + progression V2
// Ascension) était attaché uniquement au SyncHandler HTTP via
// `WithPostSyncDeltaHook`. L'auto-sync scheduler et les CLI court-circuitaient
// le handler en appelant `SyncEngine.RunDelta` directement → 100% des syncs
// en condition réelle (auto-sync 15 min) sautaient le pipeline progression.
// Conséquence : tables `streak`, `record_history`, `player_records`,
// `milestone_earned` restaient vides indéfiniment ; toutes les notifications
// post-sync (career_rank, skill_tier, citation_tier, threshold_crossed, etc.)
// étaient désactivées.
//
// Fix : déplacer l'invocation dans SyncEngine.runPostSyncPipeline. Toute
// sync (peu importe l'entry point) déclenche désormais le runner.
package port

import "context"

// PostSyncFinalizer est la closure invoquée APRÈS la sync (le caller a déjà
// committé les writes shared+player). Elle compare l'état avant/après et émet
// les deltas + lance le pipeline progression V2.
//
// Elle est invoquée UNE fois par BeforeSync, y compris quand la sync a échoué : le contexte porte alors
// [WithSyncFailed] et la closure ne fait que clore ce que BeforeSync a ouvert (portée de notifications),
// sans émettre de delta.
type PostSyncFinalizer func(ctx context.Context)

type syncFailedKey struct{}

// WithSyncFailed marque le contexte passé au finalizer d'une sync échouée.
func WithSyncFailed(ctx context.Context) context.Context {
	return context.WithValue(ctx, syncFailedKey{}, true)
}

// SyncFailed dit si le finalizer est invoqué après l'échec de la sync.
func SyncFailed(ctx context.Context) bool {
	v, _ := ctx.Value(syncFailedKey{}).(bool)
	return v
}

type deltasDeferredKey struct{}

// WithDeltasDeferred marque le contexte passé au finalizer d'une sync réussie dont des matchs ne sont pas
// encore en base (file d'écriture pas encore vidée). Le finalizer clôt la portée de notifications sans
// calculer les nouveautés, et le runner garde l'état d'avant : le BeforeSync suivant du même joueur le
// reprend, et les nouveautés de ces matchs partent avec la synchronisation suivante, une fois en base.
// [WithSyncFailed] l'emporte : une sync échouée n'annonce rien.
func WithDeltasDeferred(ctx context.Context) context.Context {
	return context.WithValue(ctx, deltasDeferredKey{}, true)
}

// DeltasDeferred dit si le finalizer doit reporter les nouveautés (voir [WithDeltasDeferred]).
func DeltasDeferred(ctx context.Context) bool {
	v, _ := ctx.Value(deltasDeferredKey{}).(bool)
	return v
}

// PostSyncRunner est l'interface implémentée par l'adapter
// `api.buildPostSyncRunner` (qui wrappe `buildPostSyncDeltaHook` + la couche
// progression). Injecté dans SyncEngine via `WithPostSyncRunner`.
//
// Contrat :
//   - BeforeSync est appelé AVANT la sync. Il capture un snapshot du joueur
//     (career_rank, citations, challenges, skill_rank, etc.) et retourne un
//     PostSyncFinalizer.
//   - Le SyncEngine invoque le PostSyncFinalizer APRÈS la sync. Sur succès, le
//     finalizer recapture le snapshot, émet les deltas via notifications.Emitter,
//     et lance EvaluateProgressionAfterSync. Sur échec (contexte [WithSyncFailed])
//     il ne fait que clore la portée de notifications ouverte par BeforeSync. En mode report (contexte
//     [WithDeltasDeferred]) il clôt la portée et garde l'état d'avant, que le BeforeSync suivant du même
//     joueur reprend.
//   - Si BeforeSync retourne nil (ex: resolve player échoué), aucun
//     finalizer n'est invoqué — la sync continue normalement.
//
// Non-bloquant : toute erreur dans le runner est loguée mais n'échoue jamais
// la sync.
type PostSyncRunner interface {
	BeforeSync(ctx context.Context, slug string) PostSyncFinalizer
}
