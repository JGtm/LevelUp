package replay3d_test

// prep_construction_test.go — l'état « une construction 3D tourne » que la file des clips consulte : vrai seulement
// quand la scène construit vraiment, jamais pour une demande qui attend dans la file ou qui attend son film.

import (
	"context"
	"testing"

	"levelup/go-api/internal/domain"
)

// Sans scène ouverte, aucune construction ne tourne.
func TestConstructionRunning_SansScene(t *testing.T) {
	h := newHarness(t)
	if h.s.ConstructionRunning() {
		t.Error("sans scène ouverte, aucune construction ne tourne")
	}
}

// Une construction en cours est vue ; terminée, elle ne l'est plus.
func TestConstructionRunning_PendantLaConstruction(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.b.m.prepare = func(string, string) domain.Replay3DBuildStatus {
		return domain.Replay3DBuildStatus{State: domain.Replay3DBuildBuilding}
	}
	h.start()
	if h.s.ConstructionRunning() {
		t.Fatal("rien ne se construit avant la demande")
	}
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
	eventually(t, "construction vue", h.s.ConstructionRunning)

	h.b.m.setStatus("m00", domain.Replay3DQualityStandard, domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady, Progress: 1})
	eventually(t, "construction terminée", func() bool { return !h.s.ConstructionRunning() })
}

// Le compte du travail 3D (état publié à la coquille de bureau) : la demande en cours plus celles qui attendent ; zéro sans
// scène et quand tout est prêt.
func TestPendingCount_EnCoursPlusEnFile(t *testing.T) {
	h := newHarness(t)
	if n := h.s.PendingCount(); n != 0 {
		t.Fatalf("sans scène : %d, attendu 0", n)
	}
	h.match("m00", t0)
	h.match("m01", t0)
	// m00 se construit jusqu'à ce que le test le dise prêt ; m01 est prêt dès qu'il est donné à la scène.
	h.b.m.prepare = func(id, _ string) domain.Replay3DBuildStatus {
		if id == "m00" {
			return domain.Replay3DBuildStatus{State: domain.Replay3DBuildBuilding}
		}
		return domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady, Progress: 1}
	}
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00", "m01"})
	eventually(t, "une en cours et une en file", func() bool { return h.s.ConstructionRunning() && h.s.PendingCount() == 2 })

	h.b.m.setStatus("m00", domain.Replay3DQualityStandard, domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady, Progress: 1})
	eventually(t, "tout est prêt", func() bool { return h.s.PendingCount() == 0 })
}

// Une demande qui attend son film absent n'est pas une construction : elle ne retient rien.
func TestConstructionRunning_FilmAbsentNeCompteasPas(t *testing.T) {
	a := &filmArchive{}
	h := newHarness(t, withFilmArchive(a, 50))
	h.setClock(t0)
	h.match("m00", t0)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
	waitFilmRetry(t, h, a, 1)
	if h.s.ConstructionRunning() {
		t.Fatal("une demande en attente de son film ne construit rien")
	}
}
