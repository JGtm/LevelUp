// auto_sync_relaunch_test.go — la relance du cycle demandée par la création d'un profil : jamais perdue
// quand un cycle tourne déjà, jamais plus d'un cycle de plus, jamais deux cycles à la fois.
package scheduler

import (
	"context"
	"testing"
	"time"
)

// Aucun cycle ne tourne : la relance en lance un, en arrière-plan.
func TestRelaunchCycle_SansCycleEnCoursLanceUnCycle(t *testing.T) {
	s := newCadenceScheduler(t, settings6h, false)
	orch := &scriptedOrch{outcome: okOutcome(false)}
	s.cycleOrchestrator = orch
	wg, _ := bindManual(t, s)

	s.RelaunchCycle(context.Background())
	wg.Wait()
	if orch.calls != 1 {
		t.Fatalf("cycles = %d, attendu 1", orch.calls)
	}
	if hist := s.History(); len(hist) != 1 || hist[0].Trigger != "login" {
		t.Fatalf("historique = %+v, attendu un cycle déclenché par login", hist)
	}
}

// Un cycle tourne (lancé par la première création, il a pu lister les profils avant la seconde) : la demande
// n'est pas ignorée, elle attend la fin du cycle puis lance UN cycle de plus, même demandée trois fois.
func TestRelaunchCycle_PendantUnCycleAttendSaFinPuisEnLanceUnDePlus(t *testing.T) {
	s := newCadenceScheduler(t, settings6h, false)
	orch := newBlockingOrch(false)
	s.cycleOrchestrator = orch
	s.relaunchPoll = 5 * time.Millisecond
	wg, _ := bindManual(t, s)

	if err := s.StartSyncNow(); err != nil {
		t.Fatalf("StartSyncNow = %v", err)
	}
	<-orch.started // premier cycle en cours
	for i := 0; i < 3; i++ {
		s.RelaunchCycle(context.Background())
	}
	select {
	case <-orch.started:
		t.Fatal("un second cycle a démarré pendant le premier : jamais deux cycles à la fois")
	case <-time.After(100 * time.Millisecond):
	}

	close(orch.release) // fin du premier cycle : la relance part, une seule fois
	<-orch.started
	wg.Wait()
	select {
	case <-orch.started:
		t.Fatal("trois demandes ont produit plus d'un cycle de plus")
	default:
	}
	if got := len(s.History()); got != 2 {
		t.Fatalf("cycles enregistrés = %d, attendu 2 (le premier et la relance)", got)
	}
}

// Sans contexte lié (serveur non démarré) ou serveur en arrêt : aucune relance, aucun cycle.
func TestRelaunchCycle_SansContexteLieOuEnArretNeLanceRien(t *testing.T) {
	s := newCadenceScheduler(t, settings6h, false)
	orch := &scriptedOrch{outcome: okOutcome(false)}
	s.cycleOrchestrator = orch
	s.RelaunchCycle(context.Background())
	if orch.calls != 0 {
		t.Fatalf("cycles = %d sans contexte lié, attendu 0", orch.calls)
	}

	wg, cancel := bindManual(t, s)
	cancel()
	s.RelaunchCycle(context.Background())
	wg.Wait()
	if orch.calls != 0 {
		t.Fatalf("cycles = %d serveur en arrêt, attendu 0", orch.calls)
	}
}
