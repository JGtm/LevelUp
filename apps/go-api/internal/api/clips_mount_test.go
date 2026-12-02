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
func (q *clipsMountQueue) Receive(_ context.Context, id, _ string, _ io.Reader) (domain.ClipReceivedResponse, error) {
	q.calls++
	return domain.ClipReceivedResponse{JobID: id, MediaPath: "x"}, nil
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
