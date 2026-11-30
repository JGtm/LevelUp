//go:build !scene3d

package scene3d

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"levelup/go-api/internal/domain"
)

func TestSansEtiquetteLaSceneEstIndisponible(t *testing.T) {
	if Compiled {
		t.Fatal("Compiled doit être faux sans l'étiquette scene3d")
	}
	h, err := Open(context.Background(), Config{DataDir: t.TempDir()})
	if !errors.Is(err, ErrUnavailable) || h != nil {
		t.Fatalf("Open sans l'étiquette : attendu ErrUnavailable et un hôte nil, obtenu %v, %v", h, err)
	}
	h.Close(0)
}

func TestSansEtiquetteLeGestionnaireRepond404(t *testing.T) {
	var h *Host
	w := httptest.NewRecorder()
	h.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/matches/m1/mesh/state", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("sans l'étiquette, toute route répond 404, obtenu %d", w.Code)
	}
	h.PrepareLibraries()
}

// Sans l'étiquette, toutes les commandes de préparation rendent « indisponible » ou l'erreur d'indisponibilité.
func TestSansEtiquetteLesCommandesDePreparationSontIndisponibles(t *testing.T) {
	var h *Host
	if err := h.Register(context.Background(), "x", domain.Replay3DMatch{}); !errors.Is(err, ErrUnavailable) {
		t.Errorf("Register : %v", err)
	}
	for name, st := range map[string]domain.Replay3DBuildStatus{
		"StartBuild": h.StartBuild("m", "standard"), "Status": h.Status("m", "high"),
		"Cancel": h.Cancel("m", "standard"), "LibrariesStatus": h.LibrariesStatus(),
	} {
		if st.State != domain.Replay3DBuildUnavailable {
			t.Errorf("%s : état %q", name, st.State)
		}
	}
	if _, err := h.Usage(); !errors.Is(err, ErrUnavailable) {
		t.Errorf("Usage : %v", err)
	}
	if _, err := h.RemoveMatch("m"); !errors.Is(err, ErrUnavailable) {
		t.Errorf("RemoveMatch : %v", err)
	}
	if _, err := h.RemoveMap("k"); !errors.Is(err, ErrUnavailable) {
		t.Errorf("RemoveMap : %v", err)
	}
}
