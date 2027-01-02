package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/api/middleware"
	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games/mappings"
	"levelup/go-api/internal/port"
)

// sceneMountFake est la scène du rejeu 3D vue du routeur : elle sert la route d'état d'un match et 404 le reste,
// comme l'hôte réel. Elle compte les requêtes reçues.
type sceneMountFake struct {
	open  bool
	calls int
}

func (f *sceneMountFake) ServeScene(w http.ResponseWriter, r *http.Request) bool {
	if !f.open {
		return false
	}
	f.calls++
	if r.Method == http.MethodGet && r.URL.Path == "/api/matches/m1/mesh/state" {
		w.WriteHeader(http.StatusOK)
		return true
	}
	http.NotFound(w, r)
	return true
}

func (*sceneMountFake) SettingsChanged(context.Context, domain.Replay3DSettings, domain.Replay3DSettings) {
}

var _ port.Replay3DService = (*sceneMountFake)(nil)

func newSceneMountRouter(useGameInstall bool, svc port.Replay3DService) http.Handler {
	cfg := &config.AppConfig{}
	cfg.Capabilities.UseGameInstall = useGameInstall
	r := chi.NewRouter()
	r.Route(apiV1BasePath, func(r chi.Router) {
		// Comme server_apiv1.go : la scène se monte dans un groupe déjà derrière la session.
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireAuth(false, "password"))
			mountScene3D(r, cfg, svc, func(string) bool { return true })
		})
	})
	return r
}

func sceneMountDo(h http.Handler, method, path string, signedIn bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if signedIn {
		user := "alice"
		req = req.WithContext(middleware.InjectSession(req.Context(), &domain.SessionData{SessionID: "s", Username: &user}))
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

// Sans session, la scène est refusée avant d'être atteinte ; avec une session, la route d'état est servie et la
// route de connexion de la scène reste en 404.
func TestMountScene3D_DerriereLaSession(t *testing.T) {
	scene := &sceneMountFake{open: true}
	h := newSceneMountRouter(true, scene)
	const state = "/api/v1/scene3d/api/matches/m1/mesh/state"

	if w := sceneMountDo(h, http.MethodGet, state, false); w.Code != http.StatusUnauthorized {
		t.Fatalf("sans session = %d, attendu 401", w.Code)
	}
	if scene.calls != 0 {
		t.Fatalf("la scène a reçu %d requête(s) sans session", scene.calls)
	}
	if w := sceneMountDo(h, http.MethodGet, state, true); w.Code != http.StatusOK {
		t.Fatalf("avec session, route d'état = %d, attendu 200", w.Code)
	}
	if w := sceneMountDo(h, http.MethodPost, "/api/v1/scene3d/api/auth/login", true); w.Code != http.StatusNotFound {
		t.Fatalf("route de connexion de la scène = %d, attendu 404", w.Code)
	}
}

// Hors du bureau (capacité UseGameInstall absente), la route n'existe pas, session ou non.
func TestMountScene3D_HorsBureauAbsente(t *testing.T) {
	scene := &sceneMountFake{open: true}
	h := newSceneMountRouter(false, scene)
	for _, signedIn := range []bool{false, true} {
		w := sceneMountDo(h, http.MethodGet, "/api/v1/scene3d/api/matches/m1/mesh/state", signedIn)
		if w.Code != http.StatusNotFound {
			t.Fatalf("hors bureau (session=%v) = %d, attendu 404", signedIn, w.Code)
		}
	}
	if scene.calls != 0 {
		t.Fatalf("hors bureau, la scène a reçu %d requête(s)", scene.calls)
	}
}

// Scène non ouverte (réglage inactif, jeu absent, scène non compilée) : 404 même avec une session.
func TestMountScene3D_SceneFermee404(t *testing.T) {
	h := newSceneMountRouter(true, &sceneMountFake{open: false})
	if w := sceneMountDo(h, http.MethodGet, "/api/v1/scene3d/api/matches/m1/mesh/state", true); w.Code != http.StatusNotFound {
		t.Fatalf("scène fermée = %d, attendu 404", w.Code)
	}
}

// La capacité `film.replay_3d` se lit dans les capabilities.toml du titre : Halo Infinite la porte, Halo 5 et un
// titre inconnu non.
func TestTitleCapability_FilmReplay3D(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "config", "titles")); err != nil {
		t.Skipf("config/titles introuvable depuis %s : %v", root, err)
	}
	reg := mappings.NewRegistry()
	for _, e := range reg.LoadFromConfigDir(root, []string{"halo_infinite", "halo_5"}, nil) {
		t.Fatalf("chargement des mappings : %v", e)
	}
	supports := titleSupportsReplay3D(reg)
	for slug, want := range map[string]bool{"halo_infinite": true, "halo_5": false, "titre_inconnu": false} {
		if got := supports(slug); got != want {
			t.Errorf("titleSupportsReplay3D(%q) = %v, attendu %v", slug, got, want)
		}
	}
}

// TestScene3DReadPrefix_SuitLePointDeMontage : le préfixe exempté du limiteur est celui où la scène se monte.
func TestScene3DReadPrefix_SuitLePointDeMontage(t *testing.T) {
	if want := apiV1BasePath + handlers.Scene3DMountPath + "/"; middleware.Scene3DReadPrefix != want {
		t.Fatalf("middleware.Scene3DReadPrefix = %q, attendu %q (point de montage de la scène)", middleware.Scene3DReadPrefix, want)
	}
}

// Le fichier de carte partagé (adresse que rend `mesh/file`, clé et requête comprises) et les modèles d'armes d'un
// match passent par le même montage que le reste de la scène : préfixe retiré, session exigée, bureau seulement.
func TestMountScene3D_FichierDeCartePartage(t *testing.T) {
	for _, path := range []string{
		"/api/matches/m1/mesh/file?quality=high",
		"/api/maps/carte-a/mesh.glb?quality=high&v=1f-2a",
		"/api/matches/m1/weapon-model-builds",
	} {
		var got string
		scene := &sceneMountPathFake{serve: func(r *http.Request) { got = r.URL.RequestURI() }}
		h := newSceneMountRouter(true, scene)
		if w := sceneMountDo(h, http.MethodGet, "/api/v1/scene3d"+path, false); w.Code != http.StatusUnauthorized || got != "" {
			t.Errorf("%s sans session = %d (scène atteinte : %q), attendu 401 sans l'atteindre", path, w.Code, got)
		}
		if w := sceneMountDo(h, http.MethodGet, "/api/v1/scene3d"+path, true); w.Code != http.StatusOK || got != path {
			t.Errorf("%s avec session = %d, la scène a reçu %q", path, w.Code, got)
		}
		got = ""
		if w := sceneMountDo(newSceneMountRouter(false, scene), http.MethodGet, "/api/v1/scene3d"+path, true); w.Code != http.StatusNotFound || got != "" {
			t.Errorf("%s hors bureau = %d (scène atteinte : %q), attendu 404", path, w.Code, got)
		}
	}
}

// sceneMountPathFake est une scène ouverte qui rend 200 et montre la requête reçue.
type sceneMountPathFake struct {
	sceneMountFake
	serve func(*http.Request)
}

func (f *sceneMountPathFake) ServeScene(w http.ResponseWriter, r *http.Request) bool {
	f.serve(r)
	w.WriteHeader(http.StatusOK)
	return true
}
