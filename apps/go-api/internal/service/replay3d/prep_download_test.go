package replay3d_test

// prep_download_test.go — tant que Steam télécharge le jeu, aucun match non construit ne part en construction : il
// reste en file, son état le dit, et la file reprend seule. Un match déjà construit s'ouvre ; un jeu introuvable ne
// retient rien.

import (
	"context"
	"slices"
	"testing"
	"time"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/service/replay3d"
)

const (
	downloadingFR = "Halo Infinite est encore en cours de téléchargement. La préparation reprendra seule."
	downloadingEN = "Halo Infinite is still downloading. Preparation will resume on its own."
)

// gameSays fixe ce que la scène découvre du jeu à chaque demande des éléments communs.
func (b *bench) gameSays(st domain.Replay3DBuildStatus) {
	b.m.mu.Lock()
	defer b.m.mu.Unlock()
	b.m.seenByPrepare = &st
}

func downloadingHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t, func(p *replay3d.PrepConfig) { p.LibrariesRetryEvery = 5 * time.Millisecond })
	h.b.gameSays(failedLibraries(domain.ErrReplay3DGameDownloading))
	return h
}

func TestJeuEnTelechargement_MatchRetenuPuisReprisSeul(t *testing.T) {
	h := downloadingHarness(t)
	h.match("m00", t0)
	h.start()

	st, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard)
	if err != nil {
		t.Fatal(err)
	}
	if st.Standard.State != domain.Replay3DBuildQueued || !st.Standard.WaitingForDownload {
		t.Fatalf("état = %+v", st.Standard)
	}
	time.Sleep(50 * time.Millisecond) // dix tours de boucle : rien ne doit partir
	if got := h.registered(); len(got) != 0 {
		t.Fatalf("rien ne part pendant le téléchargement : %v", got)
	}
	for loc, want := range map[i18n.Locale]string{i18n.Parse("fr"): downloadingFR, i18n.Parse("en"): downloadingEN} {
		st, err = h.s.MatchState(ctxkeys.WithLocale(context.Background(), string(loc)), h.ref("m00"))
		if err != nil {
			t.Fatal(err)
		}
		if st.Standard.State != domain.Replay3DBuildQueued || st.Standard.Message != want {
			t.Errorf("%s : état = %+v", loc, st.Standard)
		}
	}
	if q := h.desktop().Queue; len(q) != 1 || q[0].WaitingFor != domain.Replay3DWaitDownload {
		t.Errorf("file = %+v", q)
	}

	h.b.gameSays(domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady, Progress: 1})
	eventually(t, "préparation reprise sans geste", func() bool {
		return h.state("m00").Standard.State == domain.Replay3DBuildReady
	})
}

func TestJeuEnTelechargement_MatchConstruitNonRetenu(t *testing.T) {
	h := downloadingHarness(t)
	h.match("m00", t0)
	h.match("m01", t0.Add(-time.Hour))
	h.b.m.setStatus("m01", domain.Replay3DQualityStandard, domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady, Progress: 1})
	h.start()

	st, err := h.s.Prepare(context.Background(), h.ref("m01"), domain.Replay3DQualityStandard)
	if err != nil {
		t.Fatal(err)
	}
	if st.Standard.State != domain.Replay3DBuildReady || st.Standard.Message != "" {
		t.Errorf("match construit : état = %+v", st.Standard)
	}
	// En file, le match construit passe aussi, derrière un match non construit qui reste retenu.
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00", "m01"})
	eventually(t, "match construit traité", func() bool { return len(h.registered()) == 1 && h.desktop().Active == nil })
	if got := h.registered(); !slices.Equal(got, []string{"m01@2533274800000001"}) {
		t.Errorf("enregistrés = %v", got)
	}
	if got := queueIDs(h.desktop()); !slices.Equal(got, []string{"m00"}) {
		t.Errorf("file = %v", got)
	}
}

// Après un redémarrage, la file reprise attend que la scène ait regardé le jeu.
func TestJeuEnTelechargement_FileRepriseAuDemarrage(t *testing.T) {
	h := downloadingHarness(t)
	h.match("m00", t0)
	h.start()
	if _, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	h.s.Close(context.Background())

	h.b.m.mu.Lock()
	h.b.m.libraries, h.b.m.prepareDelay = domain.Replay3DBuildStatus{}, 50*time.Millisecond
	h.b.m.mu.Unlock()
	h.s = h.service()
	h.start()
	time.Sleep(50 * time.Millisecond)
	if got := h.registered(); len(got) != 0 {
		t.Errorf("la file reprise ne part pas avant la scène : %v", got)
	}
	if q := h.desktop().Queue; len(q) != 1 {
		t.Errorf("file = %+v", q)
	}
}

func TestJeuIntrouvable_MatchNonRetenu(t *testing.T) {
	h := newHarness(t)
	h.b.gameSays(failedLibraries(domain.ErrReplay3DGameNotFound))
	h.match("m00", t0)
	h.start()
	if _, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	eventually(t, "le match part comme avant", func() bool { return len(h.registered()) == 1 })
}
