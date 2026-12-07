// Package scheduler — auto_sync_relaunch.go : la relance du cycle demandée par la création d'un profil.
//
// Le cycle lancé à la première création d'un profil liste les profils suivis au moment où il démarre ; un
// profil créé pendant ce cycle (les deux jeux choisis au premier lancement) lui échappe. RunOnceTrigger
// ignore une demande pendant un cycle : cette relance, elle, attend la fin du cycle puis en joue un.
package scheduler

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

// relaunchPollInterval : intervalle auquel une relance guette la fin du cycle en cours.
const relaunchPollInterval = 2 * time.Second

// triggerLogin : provenance d'un cycle lancé par une connexion ou une création de profil, comme celui que
// OnCredentialsWritten joue.
const triggerLogin = "login"

// RelaunchCycle demande un cycle de plus sans attendre le prochain tic, et ne bloque pas.
//
// Invariants :
//   - jamais deux cycles à la fois : la relance prend le drapeau cycleRunning comme tout cycle ; si un cycle
//     tourne, elle attend sa fin (guet toutes les relaunchPollInterval) au lieu d'être ignorée ;
//   - jamais plus d'un cycle de plus : les demandes faites pendant l'attente se fondent en une seule ; la
//     marque est levée AU DÉMARRAGE du cycle de relance, donc une demande faite pendant ce cycle (qui a déjà
//     listé les profils) attend le suivant ;
//   - le cycle liste les profils à son démarrage : tout profil créé avant l'appel est vu ;
//   - le cycle appartient au cycle de vie du serveur (contexte et groupe d'attente de BindManualCycles) :
//     sans eux, ou serveur en arrêt, aucune relance (journalisée).
func (s *AutoSyncScheduler) RelaunchCycle(ctx context.Context) {
	runCtx, wg := s.manualCtx, s.manualWG
	if runCtx == nil || wg == nil || runCtx.Err() != nil {
		slog.WarnContext(ctx, "auto_sync: relance du cycle impossible, serveur non démarré ou en arrêt")
		return
	}
	if !s.relaunchPending.CompareAndSwap(false, true) {
		slog.InfoContext(ctx, "auto_sync: une relance du cycle attend déjà, demande fondue avec elle")
		return
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() {
			if rec := recover(); rec != nil {
				s.relaunchPending.Store(false)
				slog.ErrorContext(runCtx, "auto_sync: panic pendant le cycle relancé", "recover", fmt.Sprint(rec))
			}
		}()
		s.runRelaunchedCycle(runCtx)
	}()
}

// runRelaunchedCycle attend que plus aucun cycle ne tourne, puis joue le cycle de relance.
func (s *AutoSyncScheduler) runRelaunchedCycle(ctx context.Context) {
	poll := s.relaunchPoll
	if poll <= 0 {
		poll = relaunchPollInterval
	}
	for !s.cycleRunning.CompareAndSwap(false, true) {
		select {
		case <-ctx.Done():
			s.relaunchPending.Store(false)
			return
		case <-time.After(poll):
		}
	}
	defer s.cycleRunning.Store(false)
	s.relaunchPending.Store(false)
	res := s.runCycle(ctx, triggerLogin)
	s.signalReplan(res.debt)
	slog.InfoContext(ctx, "auto_sync: cycle relancé terminé", "total", res.Total, "synced", res.Synced,
		"failed", res.Failed, "duration", res.Duration.Round(time.Millisecond))
}
