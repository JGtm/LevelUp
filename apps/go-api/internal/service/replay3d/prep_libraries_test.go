package replay3d_test

// prep_libraries_test.go — la garde d'espace libre s'applique aussi à la construction des éléments communs (armes,
// armures, bras, peintures), qui se lance à chaque ouverture de la scène.

import (
	"context"
	"strings"
	"testing"
	"time"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/service/replay3d"
)

func (b *bench) libraryBuilds() int {
	n := 0
	for _, e := range b.journal() {
		if len(e) >= 8 && e[:8] == "prepare:" {
			n++
		}
	}
	return n
}

// Sur un disque qui n'a pas la place des éléments communs plus la garde, rien ne se construit à l'ouverture : l'onglet
// Jeux lit « place insuffisante ». La place libérée, la construction part seule.
func TestElementsCommuns_PlaceInsuffisante(t *testing.T) {
	h := newHarness(t)
	h.b.m.libraries = domain.Replay3DBuildStatus{State: domain.Replay3DBuildAbsent}
	h.free.Store(12 * gib) // il manque 1 Go : 3 Go d'éléments communs + 10 Go de garde
	h.start()

	if n := h.b.libraryBuilds(); n != 0 {
		t.Fatalf("aucune construction sur un disque trop plein : %v", h.b.journal())
	}
	st, err := h.s.DesktopState(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if st.Libraries.State != domain.Replay3DBuildNoSpace {
		t.Fatalf("bibliothèques = %+v", st.Libraries)
	}
	if want := "Place insuffisante pour préparer les éléments communs de la 3D : il manque 1,0 Go sur le disque."; st.Libraries.Message != want {
		t.Errorf("message = %q", st.Libraries.Message)
	}

	h.free.Store(freeLarge)
	eventually(t, "construction lancée après libération", func() bool { return h.b.libraryBuilds() == 1 })
	st, _ = h.s.DesktopState(context.Background())
	if st.Libraries.State == domain.Replay3DBuildNoSpace {
		t.Errorf("la place est revenue : %+v", st.Libraries)
	}
}

// Des éléments communs déjà construits ne demandent aucune place : la garde ne retient rien.
func TestElementsCommuns_DejaConstruitsPasDeGarde(t *testing.T) {
	h := newHarness(t)
	h.b.m.libraries = domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady, Progress: 1}
	h.free.Store(2 * gib)
	h.start()
	if n := h.b.libraryBuilds(); n != 1 {
		t.Errorf("journal = %v", h.b.journal())
	}
}

// Tant que les éléments communs sont refusés faute de place, un rejeu à construire lit le même refus.
func TestElementsCommuns_RefusLuParUnRejeu(t *testing.T) {
	h := newHarness(t)
	h.b.m.libraries = domain.Replay3DBuildStatus{State: domain.Replay3DBuildAbsent}
	h.match("m00", t0)
	h.free.Store(12 * gib)
	h.start()

	st, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard)
	if err != nil {
		t.Fatal(err)
	}
	if st.Standard.State != domain.Replay3DBuildNoSpace || !strings.Contains(st.Standard.Message, "il manque 1,0 Go") {
		t.Errorf("état = %+v", st.Standard)
	}
	if got := h.registered(); len(got) != 0 {
		t.Errorf("rien ne s'enregistre : %v", got)
	}
}

func (b *bench) setLibraries(st domain.Replay3DBuildStatus) {
	b.m.mu.Lock()
	defer b.m.mu.Unlock()
	b.m.libraries = st
}

func failedLibraries(cause error) domain.Replay3DBuildStatus {
	return domain.Replay3DBuildStatus{State: domain.Replay3DBuildFailed, Err: cause}
}

// Tant que Steam télécharge le jeu, l'état d'ensemble le dit et la préparation se redemande seule ; le
// téléchargement fini, elle n'est plus redemandée.
func TestElementsCommuns_JeuEnTelechargement(t *testing.T) {
	h := newHarness(t, func(p *replay3d.PrepConfig) { p.LibrariesRetryEvery = time.Millisecond })
	h.b.setLibraries(failedLibraries(domain.ErrReplay3DGameDownloading))
	h.start()

	for loc, want := range map[i18n.Locale]string{
		i18n.Parse("fr"): "Halo Infinite est encore en cours de téléchargement. Les fichiers 3D se prépareront ensuite.",
		i18n.Parse("en"): "Halo Infinite is still downloading. The 3D files will be prepared afterward.",
	} {
		st, err := h.s.DesktopState(ctxkeys.WithLocale(context.Background(), string(loc)))
		if err != nil {
			t.Fatal(err)
		}
		if st.Libraries.State != domain.Replay3DBuildFailed || st.Libraries.Message != want {
			t.Errorf("%s : bibliothèques = %+v", loc, st.Libraries)
		}
	}
	eventually(t, "préparation redemandée", func() bool { return h.b.libraryBuilds() >= 3 })

	h.b.setLibraries(domain.Replay3DBuildStatus{State: domain.Replay3DBuildBuilding})
	time.Sleep(50 * time.Millisecond) // un tour déjà engagé se termine
	n := h.b.libraryBuilds()
	time.Sleep(50 * time.Millisecond)
	if got := h.b.libraryBuilds(); got != n {
		t.Errorf("préparation redemandée après le téléchargement : %d puis %d", n, got)
	}
}

// La reprise suit son propre rythme, pas celui de la boucle ; un jeu introuvable ne se redemande pas.
func TestElementsCommuns_RepriseEspacee(t *testing.T) {
	for name, c := range map[string]struct {
		cause error
		every time.Duration
	}{
		"téléchargement, reprise lointaine": {domain.ErrReplay3DGameDownloading, time.Hour},
		"jeu introuvable":                   {domain.ErrReplay3DGameNotFound, time.Millisecond},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, func(p *replay3d.PrepConfig) { p.LibrariesRetryEvery = c.every })
			h.b.setLibraries(failedLibraries(c.cause))
			h.start()
			time.Sleep(100 * time.Millisecond)
			if n := h.b.libraryBuilds(); n != 1 {
				t.Errorf("préparations demandées = %d, attendu 1", n)
			}
		})
	}
}
