// auto_sync_cycle.go : les deux issues du cycle de sync (auto_sync_run.go, runCycle) : l'orchestrator V2
// avec les joueurs live-only en parallèle, ou le filet de démarrage qui passe tout le monde par syncPlayer.
package scheduler

import (
	"context"
	"log/slog"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games/halo_5/livesync"
)

// cycleRun porte ce que runCycle a capturé avant le dispatch et que les deux issues du cycle relisent.
type cycleRun struct {
	trigger    string
	start      time.Time
	loadBefore cycleLoadSnapshot
	players    []domain.PlayerSummary
	watch      progressWatch
}

// splitLiveOnlyPlayers sépare les joueurs pilotés par le SyncEngine de ceux d'un titre live-only, dans
// l'ordre d'arrivée.
func splitLiveOnlyPlayers(players []domain.PlayerSummary) (orchPlayers, livePlayers []domain.PlayerSummary) {
	for _, p := range players {
		if livesync.HandlesTitle(resolveTitleSlug(p)) {
			livePlayers = append(livePlayers, p)
		} else {
			orchPlayers = append(orchPlayers, p)
		}
	}
	return orchPlayers, livePlayers
}

// runCycleV2 passe les joueurs moteur par l'orchestrator V2 et les joueurs live-only par syncPlayer, puis
// range et annonce le résultat du cycle complet.
func (s *AutoSyncScheduler) runCycleV2(ctx context.Context, run cycleRun, orchPlayers, livePlayers []domain.PlayerSummary) *RunOnceResult {
	players, start := run.players, run.start
	v2Res, v2Err := s.runOnceV2(ctx, orchPlayers)
	if v2Err != nil {
		slog.ErrorContext(ctx, "auto_sync: cycle V2 en échec (pas de fallback V1 — re-tenté au prochain cycle)",
			"err", v2Err)
		// runOnceV2 renvoie nil sur erreur globale : aucun joueur n'a pu dire où en est son historique.
		v2Res = &RunOnceResult{debt: cycleDebt{history: s.pendingHistoryOf(ctx, orchPlayers)}}
		s.recordFailedPasses(orchPlayers)
	}
	live := s.syncPlayersConcurrent(ctx, livePlayers)
	v2Res.debt.history = append(v2Res.debt.history, live.pending...)
	v2Res.debt.films = s.filmBacklogOf(players)
	v2Res.Synced += live.synced
	v2Res.Skipped += live.skipped
	v2Res.Failed += live.failed
	v2Res.addInserted(s.insertedSince(start))
	v2Res.debt.progressed = s.progressedSince(ctx, run.watch, players, v2Res)
	v2Res.Total = len(players)
	// Duration couvre le cycle COMPLET (orchestrator + sync live-only) —
	// runOnceV2 ne mesure que l'orchestrator (parité avec le filet ci-dessous).
	v2Res.Duration = time.Since(start)
	s.storeCycleResult(ctx, v2Res, run.trigger, captureCycleLoad().deltaSince(run.loadBefore))
	s.notifyDiscordSyncCycle(ctx, run.trigger, start, v2Res)
	return v2Res
}

// runCycleDirect est le filet de démarrage : tous les joueurs passent par syncPlayer.
func (s *AutoSyncScheduler) runCycleDirect(ctx context.Context, run cycleRun, res *RunOnceResult) *RunOnceResult {
	players, start := run.players, run.start
	// Filet structurel : orchestrator V2 non câblé (prérequis boot manquants —
	// pool/queue/metaDB). On sync directement via syncPlayer (qui route Infinite ET
	// live-only). Ce n'est PAS l'ancien pipeline V1 flag-sélectionnable (supprimé),
	// mais une sécurité de démarrage — en prod l'orchestrator est toujours câblé.
	// Contrat (D-18, plan 8.2.2) : ce filet ne rattrape PAS l'historique de Halo Infinite. Le moteur V1
	// de syncPlayer est un delta pur (aucune lecture ni écriture de l'état de l'historique, jamais
	// d'historyPending) : le rattrapage appartient au cycle de l'orchestrator V2. Halo 5 rattrape
	// toujours, dans son runner.
	slog.WarnContext(ctx, "auto_sync: orchestrator V2 non câblé — sync directe via syncPlayer (filet de boot)",
		"player_count", res.Total)
	all := s.syncPlayersConcurrent(ctx, players)
	res.Synced, res.Skipped, res.Failed, res.debt.history = all.synced, all.skipped, all.failed, all.pending
	res.debt.films = s.filmBacklogOf(players)
	res.addInserted(s.insertedSince(start))
	res.debt.progressed = s.progressedSince(ctx, run.watch, players, res)

	// PLAN_SPARTAN_IDENTITY_REFACTOR §11 Phase 5 (2026-05-25) :
	// customRefresher.RefreshAll(ctx) supprimé. La customisation est désormais
	// rafraîchie en LIVE à chaque visite home (CareerLiveService.kickoff).

	res.Duration = time.Since(start)

	s.storeCycleResult(ctx, res, run.trigger, captureCycleLoad().deltaSince(run.loadBefore))
	s.notifyDiscordSyncCycle(ctx, run.trigger, start, res)

	return res
}
