// Package handlers_test — scene3d_test.go : le montage de la scène du rejeu 3D sous /api/v1/scene3d/ : préfixe retiré
// avant la scène, 404 quand elle n'est pas ouverte ou pour un titre sans la capacité, routes inconnues de la scène
// en 404 de son côté.
package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// sceneFake est une scène ouverte simulée : elle ne connaît que la route d'état d'un match, comme l'hôte réel
// qui n'a ni connexion ni liste de matchs. Elle note le chemin reçu.
type sceneFake struct {
	open  bool
	paths []string
	mux   *http.ServeMux
}

func newSceneFake(open bool) *sceneFake {
	f := &sceneFake{open: open, mux: http.NewServeMux()}
	f.mux.HandleFunc("GET /api/matches/{id}/mesh/state", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"match": r.PathValue("id"), "state": "ready"})
	})
	return f
}

func (f *sceneFake) ServeScene(w http.ResponseWriter, r *http.Request) bool {
	if !f.open {
		return false
	}
	f.paths = append(f.paths, r.URL.Path)
	f.mux.ServeHTTP(w, r)
	return true
}

func (f *sceneFake) SettingsChanged(context.Context, domain.Replay3DSettings, domain.Replay3DSettings) {
}

var _ port.Replay3DService = (*sceneFake)(nil)

func doScene(h http.Handler, method, path, title string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if title != "" {
		req = req.WithContext(ctxkeys.WithTitleSlug(req.Context(), title))
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func sceneRouter(svc port.Replay3DService, supports func(string) bool) http.Handler {
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		handlers.NewScene3DHandler(svc, supports, "/api/v1").Mount(r)
	})
	return r
}

func supportsOnly(slug string) func(string) bool {
	return func(s string) bool { return s == slug }
}

func TestScene3D_ServiLaRouteDEtatSansLePrefixe(t *testing.T) {
	scene := newSceneFake(true)
	h := sceneRouter(scene, supportsOnly("titre_a"))

	w := doScene(h, http.MethodGet, "/api/v1/scene3d/api/matches/m1/mesh/state", "titre_a")
	if w.Code != http.StatusOK {
		t.Fatalf("route d'état = %d, attendu 200 : %s", w.Code, w.Body.String())
	}
	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body["match"] != "m1" || body["state"] != "ready" {
		t.Fatalf("corps = %q (%v)", w.Body.String(), err)
	}
	if len(scene.paths) != 1 || scene.paths[0] != "/api/matches/m1/mesh/state" {
		t.Fatalf("chemin vu par la scène = %v, attendu le chemin sans /api/v1/scene3d", scene.paths)
	}
}

// Le titre par défaut sert quand la requête n'en porte pas.
func TestScene3D_TitreAbsentPrendLeTitreParDefaut(t *testing.T) {
	scene := newSceneFake(true)
	h := sceneRouter(scene, supportsOnly("halo_infinite"))
	if w := doScene(h, http.MethodGet, "/api/v1/scene3d/api/matches/m1/mesh/state", ""); w.Code != http.StatusOK {
		t.Fatalf("sans titre = %d, attendu 200 (titre par défaut) : %s", w.Code, w.Body.String())
	}
}

func TestScene3D_LaRouteDeConnexionDeLaScene_404(t *testing.T) {
	scene := newSceneFake(true)
	h := sceneRouter(scene, supportsOnly("titre_a"))
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/api/v1/scene3d/api/auth/login"},
		{http.MethodGet, "/api/v1/scene3d/api/auth/state"},
		{http.MethodGet, "/api/v1/scene3d/api/matches"},
	} {
		if w := doScene(h, tc.method, tc.path, "titre_a"); w.Code != http.StatusNotFound {
			t.Errorf("%s %s = %d, attendu 404", tc.method, tc.path, w.Code)
		}
	}
}

func TestScene3D_SceneNonOuverte_404(t *testing.T) {
	scene := newSceneFake(false)
	w := doScene(sceneRouter(scene, supportsOnly("titre_a")), http.MethodGet, "/api/v1/scene3d/api/matches/m1/mesh/state", "titre_a")
	if w.Code != http.StatusNotFound {
		t.Fatalf("scène fermée = %d, attendu 404", w.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body["code"] != "scene3d_unavailable" {
		t.Fatalf("corps = %q, attendu le code scene3d_unavailable (%v)", w.Body.String(), err)
	}
}

func TestScene3D_TitreSansLaCapacite_404SansToucherLaScene(t *testing.T) {
	scene := newSceneFake(true)
	w := doScene(sceneRouter(scene, supportsOnly("titre_a")), http.MethodGet, "/api/v1/scene3d/api/matches/m1/mesh/state", "titre_b")
	if w.Code != http.StatusNotFound {
		t.Fatalf("titre sans capacité = %d, attendu 404", w.Code)
	}
	if len(scene.paths) != 0 {
		t.Fatalf("la scène ne doit rien recevoir pour un titre sans capacité : %v", scene.paths)
	}
}
