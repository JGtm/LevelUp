package prestige

import (
	"context"
	"log/slog"

	"levelup/go-api/internal/observability"
)

// sync_hook.go — point d'extension Prestige post-sync.
//
// Référence : Annexe E du plan conceptuel + Phase 3 IMPL.
//
// Les chemins de sync appellent `RunPostSyncHook` (via PrestigeBundle.RunPostSync)
// après ingestion des matchs — cf. le détail du câblage sur RunPostSyncHook.
// La fonction est gardée par le réglage `prestige_enabled` d'app_settings.json :
// s'il est désactivé, aucune action — le module Prestige est totalement absent
// du flux de sync.

// RunPostSyncHook ré-évalue les défis actifs d'un joueur après une sync.
//
// Appelé par PrestigeBundle.RunPostSync une fois `match_participants` écrits.
// Câblage réel (VF-1, corrigé 2026-07-06) — le hook tourne sur TOUS les chemins
// de sync :
//   - V1 (auto-sync + HTTP delta + watcher) : SyncEngine.WithPrestigeHook, câblé
//     par scheduler.BuildEngine → fire à engine.run() (post-pipeline, lease tenu).
//   - HTTP sync initial : SyncHandler.newEngineFor câble le même hook engine.
//   - V2 (cycle orchestrator, ADR 0027) : CycleOrchestratorImpl invoque le hook
//     par joueur après RunPostSync (V2 ne passe pas par engine.run()).
//
// Le GATE Prestige est UNIQUE et vit chez l'appelant (PrestigeBundle.RunPostSync
// teste b.enabled = cfg.PrestigeEnabled avant d'appeler ce hook) — plus de
// re-lecture du flag ici (C7 : fin du double-gate env-only vs settings.json).
//
// Best-effort : log les erreurs mais ne casse pas le flux sync. Le sync
// engine ne doit pas dépendre du résultat de Prestige.
//
// notify (optionnel, nil = aucune notification) reçoit les événements de l'évaluation : objectif
// réussi, arc terminé, niveau de prestige gagné.
func RunPostSyncHook(ctx context.Context, svc Service, userID, titleSlug string, notify Notifier) {
	// Heartbeat feature (A6/DC-5) : pose au PASSAGE REEL — le cas « hook cable
	// mais jamais invoque » devient visible dans le panneau Crons & features.
	observability.Heartbeat("prestige_hook")
	if svc == nil {
		slog.WarnContext(ctx, "prestige: sync hook called with nil service")
		return
	}
	levelBefore := currentLevelIndex(ctx, svc, notify, userID, titleSlug)
	outcomes, err := svc.EvaluateForUser(ctx, userID, titleSlug)
	if err != nil {
		slog.WarnContext(ctx, "prestige: post-sync evaluation failed",
			"user_id", userID, "title_slug", titleSlug, "err", err)
		outcomes = nil
	} else {
		transitions := 0
		for _, o := range outcomes {
			if o.OldStatus != o.NewStatus {
				transitions++
			}
		}
		slog.InfoContext(ctx, "prestige: post-sync evaluation completed",
			"user_id", userID, "title_slug", titleSlug,
			"evaluated", len(outcomes), "transitions", transitions)
	}
	// Les défis d'escouade s'évaluent après chaque sync d'un membre, que l'évaluation des objectifs
	// perso ait réussi ou non : ce sont deux écritures indépendantes. Ils créditent des points : le niveau
	// se compare après eux, pas avant.
	credits, squadErr := svc.EvaluateSquadChallengesForUser(ctx, userID, titleSlug)
	if squadErr != nil {
		slog.WarnContext(ctx, "prestige: post-sync squad evaluation failed",
			"user_id", userID, "title_slug", titleSlug, "err", squadErr)
	}
	if notify == nil {
		return
	}
	notifyOutcomes(ctx, svc, notify, outcomes)
	notifyLevelGain(ctx, svc, notify, userID, titleSlug, levelBefore)
	notifyMembersLevelGain(ctx, notify, userID, credits)
}

// notifyMembersLevelGain annonce le niveau gagné par chaque AUTRE membre que l'évaluation d'escouade a crédité
// (le joueur synchronisé est annoncé par notifyLevelGain, une seule fois). Sans gain ou avec un niveau non lu,
// rien n'est annoncé ; un notifieur sans MemberNotifier ne l'annonce pas.
func notifyMembersLevelGain(ctx context.Context, notify Notifier, userID string, credits []SquadCredit) {
	mn, ok := notify.(MemberNotifier)
	if !ok {
		return
	}
	for _, c := range credits {
		if c.UserID == userID || c.LevelFrom < 0 || c.LevelTo <= c.LevelFrom {
			continue
		}
		mn.MemberLevelGained(ctx, c.UserID, c.Xuid, LevelEvent{From: c.LevelFrom, To: c.LevelTo, TotalPP: c.TotalPP})
	}
}

// currentLevelIndex lit l'indice du niveau de prestige du joueur ; -1 quand il n'est pas lu
// (pas de notifieur, ou lecture en échec : aucun gain de niveau n'est alors annoncé).
func currentLevelIndex(ctx context.Context, svc Service, notify Notifier, userID, titleSlug string) int {
	if notify == nil {
		return -1
	}
	up, err := svc.GetUserPrestige(ctx, userID, titleSlug)
	if err != nil || up.Level == nil {
		slog.WarnContext(ctx, "prestige: level read failed, level gain not announced",
			"user_id", userID, "title_slug", titleSlug, "err", err)
		return -1
	}
	return up.Level.Index
}

// notifyOutcomes annonce chaque objectif passé à « réussi » par cette évaluation, et l'arc qu'il
// termine le cas échéant. Une transition vers un autre état (expiré...) ne notifie rien.
func notifyOutcomes(ctx context.Context, svc Service, notify Notifier, outcomes []EvaluationOutcome) {
	for _, o := range outcomes {
		if o.OldStatus == StatusCompleted || o.NewStatus != StatusCompleted {
			continue
		}
		label := ""
		if c, err := svc.GetChallenge(ctx, o.ChallengeID); err == nil {
			label = c.Label
		} else {
			slog.WarnContext(ctx, "prestige: challenge read for notification failed",
				"challenge_id", o.ChallengeID, "err", err)
		}
		notify.ObjectiveSucceeded(ctx, ObjectiveEvent{ChallengeID: o.ChallengeID, Label: label, PP: o.PPCredited})
		if o.ArcCompletedID == "" {
			continue
		}
		title := ""
		if a, err := svc.GetArc(ctx, o.ArcCompletedID); err == nil {
			title = a.Title
		} else {
			slog.WarnContext(ctx, "prestige: arc read for notification failed",
				"arc_id", o.ArcCompletedID, "err", err)
		}
		notify.ArcCompleted(ctx, ArcEvent{ArcID: o.ArcCompletedID, Title: title, PP: o.ArcPPCredited})
	}
}

// notifyLevelGain annonce un niveau de prestige gagné pendant l'évaluation.
func notifyLevelGain(ctx context.Context, svc Service, notify Notifier, userID, titleSlug string, before int) {
	if before < 0 {
		return
	}
	up, err := svc.GetUserPrestige(ctx, userID, titleSlug)
	if err != nil || up.Level == nil {
		slog.WarnContext(ctx, "prestige: level read after evaluation failed",
			"user_id", userID, "title_slug", titleSlug, "err", err)
		return
	}
	if up.Level.Index > before {
		notify.LevelGained(ctx, LevelEvent{From: before, To: up.Level.Index, TotalPP: up.TotalPP})
	}
}
