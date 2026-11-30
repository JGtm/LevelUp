//go:build !scene3d

package scene3d

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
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
