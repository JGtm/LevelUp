// Package api — post_sync_runner_adapter.go : adapter qui expose
// BuildPostSyncDeltaHook comme une implémentation de port.PostSyncRunner.
//
// Phase 4 plan stabilisation 2026-05-22 — solution B1 (étape 2/3).
//
// Permet à SyncEngine (couche sync, hors api) d'invoquer le hook post-sync
// sans importer api directement. La résolution du PlayerDB via ServiceRegistry
// reste interne à api ; seul le wrapper conforme à port.PostSyncRunner traverse
// la frontière de package.
package wire

import (
	"context"
	"log/slog"
	"time"

	"levelup/go-api/internal/notifications"
	"levelup/go-api/internal/port"
)

// postSyncRunnerAdapter adapte la closure BuildPostSyncDeltaHook au
// contrat port.PostSyncRunner.
type postSyncRunnerAdapter struct {
	reg *ServiceRegistry
}

// BeforeSync ouvre la portée de notifications du joueur (plafond par synchronisation, voir
// notifications/budget.go), puis reprend l'état d'avant gardé par un report (post_sync_pending.go) ou, à
// défaut, délègue à BuildPostSyncDeltaHook(reg) qui capture le snapshot before via
// ServiceRegistry.resolve(slug) et retourne la closure after. Le finalizer rendu ferme la portée, qui écrit
// alors les notifications retenues : après les deltas sur un succès, seul sur un report
// (port.DeltasDeferred) ou un échec (port.SyncFailed).
func (a *postSyncRunnerAdapter) BeforeSync(ctx context.Context, slug string) port.PostSyncFinalizer {
	end := a.openNotificationScope(ctx, slug)
	key := pendingKey(ctx, slug)
	now := time.Now()
	pb, reused := a.reg.postSyncPending.take(ctx, key, now)
	if !reused {
		// On recrée la closure à chaque appel pour capturer correctement la
		// snapshot par invocation (state machine du hook = capture+emit).
		after := BuildPostSyncDeltaHook(a.reg)(ctx, slug)
		if after == nil {
			end(ctx)
			return nil
		}
		pb = pendingBefore{after: after, at: now}
	}
	return deferringFinalizer(&a.reg.postSyncPending, key, end, pb, reused)
}

// closingFinalizer compose le finalizer : after (deltas, progression, notifications) ne tourne que sur un
// succès ; end (fermeture de la portée de notifications) tourne toujours, y compris si after panique.
func closingFinalizer(end func(context.Context), after func(context.Context)) port.PostSyncFinalizer {
	return func(fctx context.Context) {
		defer end(fctx)
		if port.SyncFailed(fctx) {
			return
		}
		after(fctx)
	}
}

// openNotificationScope ouvre la portée de notifications du joueur ; sans émetteur, la fermeture est sans effet.
func (a *postSyncRunnerAdapter) openNotificationScope(ctx context.Context, slug string) func(context.Context) {
	pdb, err := a.reg.resolve(ctx, slug)
	if err != nil {
		slog.WarnContext(ctx, "post_sync: portée de notifications non ouverte", "slug", slug, "err", err)
		return func(context.Context) {}
	}
	em, err := a.reg.NotificationsEmitter(ctx, slug)
	if err != nil {
		slog.WarnContext(ctx, "post_sync: émetteur indisponible pour la portée", "slug", slug, "err", err)
		return func(context.Context) {}
	}
	return notifications.OpenSyncScope(ctx, em, parcoursScope(pdb.TitleSlug, slug))
}

// NewPostSyncRunner construit un port.PostSyncRunner depuis un ServiceRegistry.
// À appeler dans cmd/server/main.go au boot, puis injecter sur :
//   - SyncHandler.WithPostSyncRunner (HTTP)
//   - scheduler.AutoSyncScheduler.WithPostSyncRunner (auto-sync 15 min)
//   - cmd/levelup CLI sync subcommands (si applicable)
//
// Toutes les entry points utilisent le MÊME runner — garantie de cohérence
// (les 3 paths invoquent le même hook).
func NewPostSyncRunner(reg *ServiceRegistry) port.PostSyncRunner {
	if reg == nil {
		return nil
	}
	return &postSyncRunnerAdapter{reg: reg}
}
