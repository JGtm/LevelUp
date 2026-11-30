package replay3d_test

// prep_libraries_test.go — la garde d'espace libre s'applique aussi à la construction des éléments communs (armes,
// armures, bras, peintures), qui se lance à chaque ouverture de la scène.

import (
	"context"
	"strings"
	"testing"

	"levelup/go-api/internal/domain"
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
