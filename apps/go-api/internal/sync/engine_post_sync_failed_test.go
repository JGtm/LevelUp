package sync

import (
	"context"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// failureTrackingRunner distingue le finalizer invoqué sur un succès de celui invoqué sur un échec.
type failureTrackingRunner struct {
	before, closedOnFailure, deltas int
}

func (r *failureTrackingRunner) BeforeSync(_ context.Context, _ string) port.PostSyncFinalizer {
	r.before++
	return func(ctx context.Context) {
		if port.SyncFailed(ctx) {
			r.closedOnFailure++
			return
		}
		r.deltas++ // ce que ferait l'adaptateur : deltas, progression, notifications
	}
}

// TestRun_EchecInvoqueLeFinalizerMarqueEchec : une sync qui échoue après BeforeSync n'émet AUCUN delta :
// le finalizer reçoit le contexte port.WithSyncFailed et ne fait que refermer ce que BeforeSync a ouvert.
// L'échec est provoqué par le contexte annulé, qui fait échouer l'acquisition du bail du joueur.
func TestRun_EchecInvoqueLeFinalizerMarqueEchec(t *testing.T) {
	runner := &failureTrackingRunner{}
	e := NewSyncEngine(t.TempDir(), "JGtm", "xuid-123", nil, nil).
		WithPostSyncRunner(runner, "JGtm")
	e.playerDBPath = t.TempDir() + "/stats.duckdb"

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := e.RunDelta(ctx, domain.DefaultSyncOptions()); err == nil {
		t.Fatal("la sync devait échouer (contexte annulé)")
	}
	if runner.before != 1 {
		t.Fatalf("BeforeSync appelé %d fois, attendu 1", runner.before)
	}
	if runner.deltas != 0 {
		t.Errorf("deltas émis sur une sync échouée : %d", runner.deltas)
	}
	if runner.closedOnFailure != 1 {
		t.Errorf("le finalizer doit être appelé une fois avec port.WithSyncFailed, obtenu %d", runner.closedOnFailure)
	}
}
