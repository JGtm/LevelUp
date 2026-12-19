package scheduler

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
	settings_platform "levelup/go-api/internal/platform/settings"
	syncv2 "levelup/go-api/internal/sync/v2"
)

// blockingCycleOrch simule le pipeline V2 d'un cycle qui vient de démarrer : il signale son entrée puis attend
// l'annulation.
type blockingCycleOrch struct{ started chan struct{} }

func (o *blockingCycleOrch) Run(ctx context.Context, _ []syncv2.PlayerProfile) (syncv2.CycleResult, error) {
	close(o.started)
	<-ctx.Done()
	return syncv2.CycleResult{}, ctx.Err()
}

// countingDeltaRunner compte les synchronisations de titre live (Halo 5) démarrées.
type countingDeltaRunner struct{ started atomic.Int32 }

func (r *countingDeltaRunner) RunDelta(context.Context, domain.SyncOptions) (domain.SyncResult, error) {
	r.started.Add(1)
	return domain.SyncResult{}, nil
}

// L'arrêt de l'application pendant qu'un cycle démarre : le pipeline V2 (Infinite) est en vol quand le contexte du
// scheduler est annulé. La boucle de Run rend la main bien avant le plafond de la phase d'arrêt « scheduler » (3 s), et
// le cycle ne lance PAS la synchronisation Halo 5 qui le suit : une synchronisation commencée sur un contexte déjà
// annulé n'a plus rien à faire, et son démarrage (lecture de l'historique, ouverture des bases) retenait l'arrêt.
func TestRun_ArretPendantUnCycleQuiDemarre_NeLancePasLaSuite(t *testing.T) {
	repoRoot := t.TempDir()
	settingsPath := filepath.Join(repoRoot, "app_settings.json")
	if err := os.WriteFile(settingsPath, []byte(`{"spnkr_auto_sync_enabled":true,"spnkr_auto_sync_interval_hours":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	profilesPath := filepath.Join(repoRoot, "db_profiles.json")
	if err := os.WriteFile(profilesPath, []byte(`{
		"version": "3.0",
		"profiles": {
			"halo_infinite": {"JGtm": {"db_path": "hi", "xuid": "1111111111111111", "waypoint_player": "JGtm"}},
			"halo_5": {"JGtm": {"db_path": "h5", "xuid": "1111111111111111", "waypoint_player": "JGtm"}}
		}
	}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.AppConfig{RepoRoot: repoRoot, AppSettingsPath: settingsPath, DBProfilesPath: profilesPath}
	s := New(cfg, settings_platform.NewStore(settingsPath), nil, &h5FakePool{has: map[string]bool{"JGtm": true}})

	orch := &blockingCycleOrch{started: make(chan struct{})}
	s.cycleOrchestrator = orch
	h5 := &countingDeltaRunner{}
	s.liveRunner = func(ctx context.Context, _, _, _ string) (DeltaRunner, context.Context, func(), error) {
		return h5, ctx, func() {}, nil
	}
	tk := newFakeTicker()
	s.newTicker = func(time.Duration) cycleTicker { return tk }

	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		s.Run(ctx)
	}()
	tk.ch <- time.Now()
	select {
	case <-orch.started:
	case <-time.After(5 * time.Second):
		t.Fatal("le pipeline V2 n'a pas démarré")
	}

	begin := time.Now()
	cancel()
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(phaseBudgetScheduler):
		t.Fatalf("le scheduler n'a pas rendu la main sous %s après l'annulation", phaseBudgetScheduler)
	}
	t.Logf("scheduler rendu en %s", time.Since(begin))
	if n := h5.started.Load(); n != 0 {
		t.Errorf("%d synchronisation(s) Halo 5 lancée(s) après l'arrêt, attendu 0", n)
	}
}

// phaseBudgetScheduler : le plafond de la phase d'arrêt « scheduler » (cmd/server, phaseSchedulerCap).
const phaseBudgetScheduler = 3 * time.Second
