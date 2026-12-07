package api

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// clipsMountQueue : une file qui répond « vide » à tout, pour sonder les montages.
type clipsMountQueue struct{ calls int }

func (q *clipsMountQueue) Request(context.Context, port.ClipRequestCall) ([]domain.ClipRequestResult, error) {
	q.calls++
	return []domain.ClipRequestResult{}, nil
}
func (q *clipsMountQueue) State(context.Context) (domain.ClipQueueState, error) {
	q.calls++
	return domain.ClipQueueState{Jobs: []domain.ClipJobView{}}, nil
}
func (q *clipsMountQueue) Cancel(context.Context, string) (domain.ClipQueueState, error) {
	q.calls++
	return domain.ClipQueueState{Jobs: []domain.ClipJobView{}}, nil
}
func (q *clipsMountQueue) SetWarnBytes(context.Context, int64) (domain.ClipQueueState, error) {
	q.calls++
	return domain.ClipQueueState{Jobs: []domain.ClipJobView{}}, nil
}
func (q *clipsMountQueue) NextTask(context.Context) (domain.ClipNextResponse, error) {
	q.calls++
	return domain.ClipNextResponse{Wait: "idle"}, nil
}
func (q *clipsMountQueue) Progress(context.Context, string, string, float64) (domain.ClipProgressResponse, error) {
	q.calls++
	return domain.ClipProgressResponse{}, nil
}
func (q *clipsMountQueue) Fail(context.Context, string, string, string, string) error {
	q.calls++
	return nil
}
func (q *clipsMountQueue) Receive(context.Context, string, string, io.Reader) error {
	q.calls++
	return nil
}

func clipsMountRouter(renderClips bool, q port.ClipQueue) http.Handler {
	cfg := &config.AppConfig{}
	cfg.Capabilities.RenderClips = renderClips
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		mountDesktopClips(r, cfg, q)
		r.Route("/players/{player_slug}", func(r chi.Router) { mountClipsRequest(r, cfg, q) })
	})
	return r
}

// toutesLesRoutesDesClips : chaque route de la file, avec sa méthode et son corps.
var toutesLesRoutesDesClips = []struct{ method, path, ctype, body string }{
	{http.MethodGet, "/api/v1/desktop/clips", "", ""},
	{http.MethodPost, "/api/v1/desktop/clips/cancel", "application/json", `{"job_id":"abc"}`},
	{http.MethodPost, "/api/v1/desktop/clips/settings", "application/json", `{"warn_bytes":1073741824}`},
	{http.MethodPost, "/api/v1/desktop/clips/render/next", "", ""},
	{http.MethodPost, "/api/v1/desktop/clips/render/abc/progress", "application/json", `{"claim":"t","progress":0.5}`},
	{http.MethodPost, "/api/v1/desktop/clips/render/abc/fail", "application/json", `{"claim":"t"}`},
	{http.MethodPut, "/api/v1/desktop/clips/render/abc/video?claim=t", "video/mp4", "x"},
	{http.MethodPost, "/api/v1/players/JoueurA/clips", "application/json", `{"items":[{"match_id":"0edb8512-1111-4222-8333-444455556666","moment_id":"aa"}]}`},
}

// Hors du bureau (capacité RenderClips absente) AUCUNE route de clips n'existe : 404 sur chacune, et la file n'est jamais
// appelée. Avec la capacité, chacune répond.
func TestMountClips_SousLaCapaciteSeulement(t *testing.T) {
	for _, c := range []struct {
		nom    string
		render bool
	}{{"sans la capacité", false}, {"avec la capacité", true}} {
		t.Run(c.nom, func(t *testing.T) {
			q := &clipsMountQueue{}
			h := clipsMountRouter(c.render, q)
			for _, rt := range toutesLesRoutesDesClips {
				req := httptest.NewRequest(rt.method, rt.path, strings.NewReader(rt.body))
				if rt.ctype != "" {
					req.Header.Set("Content-Type", rt.ctype)
				}
				w := httptest.NewRecorder()
				h.ServeHTTP(w, req)
				if !c.render {
					if w.Code != http.StatusNotFound && w.Code != http.StatusMethodNotAllowed {
						t.Errorf("%s %s sans la capacité = %d, attendu 404", rt.method, rt.path, w.Code)
					}
					continue
				}
				if w.Code >= http.StatusBadRequest {
					t.Errorf("%s %s avec la capacité = %d %s", rt.method, rt.path, w.Code, w.Body.String())
				}
			}
			if !c.render && q.calls != 0 {
				t.Errorf("la file ne doit jamais être appelée sans la capacité : %d appels", q.calls)
			}
			if c.render && q.calls != len(toutesLesRoutesDesClips) {
				t.Errorf("%d appels de la file, attendu %d", q.calls, len(toutesLesRoutesDesClips))
			}
		})
	}
}

// clipsMountRouterOf monte les routes des clips sur la configuration que le serveur charge pour ce profil : la capacité vient
// du profil résolu, jamais posée à la main.
func clipsMountRouterOf(t *testing.T, launch, env, demo string, q port.ClipQueue) (http.Handler, *config.AppConfig) {
	t.Helper()
	t.Setenv("LEVELUP_REPO_ROOT", t.TempDir())
	t.Setenv("LEVELUP_ENV", env)
	t.Setenv("LEVELUP_DEMO_MODE", demo)
	t.Setenv("LEVELUP_AUTH_MODE", "")
	t.Setenv("LEVELUP_API_HOST", "")
	cfg, err := config.LoadServer(launch)
	if err != nil {
		t.Fatalf("LoadServer : %v", err)
	}
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		mountDesktopClips(r, cfg, q)
		r.Route("/players/{player_slug}", func(r chi.Router) { mountClipsRequest(r, cfg, q) })
	})
	return r, cfg
}

// Sur l'instance de démonstration, chargée par le profil `demo` (et non une capacité posée à la main), AUCUNE route de clips
// n'existe : la capacité de rendu en est absente, la file n'est jamais appelée. Le bureau, lui, les monte.
func TestMountClips_LaDemoNeMontePasLesClips(t *testing.T) {
	for _, c := range []struct {
		nom, launch, env, demo string
		profil                 config.Deployment
		monte                  bool
	}{
		{"démo", config.LaunchModeDefault, "", "true", config.DeploymentDemo, false},
		{"démo en production", config.LaunchModeDefault, "production", "true", config.DeploymentDemo, false},
		{"bureau", config.LaunchModeDesktop, "", "", config.DeploymentDesktop, true},
	} {
		t.Run(c.nom, func(t *testing.T) {
			q := &clipsMountQueue{}
			h, cfg := clipsMountRouterOf(t, c.launch, c.env, c.demo, q)
			if cfg.Deployment != c.profil || cfg.Capabilities.RenderClips != c.monte {
				t.Fatalf("profil = %q, capacité RenderClips = %v ; attendu %q, %v", cfg.Deployment, cfg.Capabilities.RenderClips, c.profil, c.monte)
			}
			for _, rt := range toutesLesRoutesDesClips {
				req := httptest.NewRequest(rt.method, rt.path, strings.NewReader(rt.body))
				if rt.ctype != "" {
					req.Header.Set("Content-Type", rt.ctype)
				}
				w := httptest.NewRecorder()
				h.ServeHTTP(w, req)
				absente := w.Code == http.StatusNotFound || w.Code == http.StatusMethodNotAllowed
				if c.monte == absente {
					t.Errorf("%s %s = %d : route montée = %v, attendu %v", rt.method, rt.path, w.Code, !absente, c.monte)
				}
			}
			if !c.monte && q.calls != 0 {
				t.Errorf("la file ne doit jamais être appelée : %d appels", q.calls)
			}
		})
	}
}
