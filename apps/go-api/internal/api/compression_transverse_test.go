// compression_transverse_test.go : la compression des réponses suit la capacité
// CompressResponses du profil, par la pile transverse RÉELLE (applyTransverseMiddlewares).
package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/middleware"
	"levelup/go-api/internal/config"
	titlePkg "levelup/go-api/internal/domain/title"
	session_platform "levelup/go-api/internal/platform/session"
)

// contentEncodingOf sert un JSON volumineux sous la pile transverse configurée avec la
// capacité donnée et renvoie l'en-tête Content-Encoding de la réponse à une requête gzip.
func contentEncodingOf(t *testing.T, compress bool) string {
	t.Helper()
	cfg := &config.AppConfig{}
	cfg.Capabilities.CompressResponses = compress
	store := session_platform.NewStore(t.TempDir(), session_platform.DefaultTTL,
		"secret-de-test-de-trente-deux-octets!") // pragma: allowlist secret
	r := chi.NewRouter()
	applyTransverseMiddlewares(r, cfg, store, middleware.SecureCookiePolicy{}, titlePkg.DefaultRegistry())
	r.Get("/api/v1/probe/json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"v":"` + strings.Repeat("a", 64<<10) + `"}`))
	})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/probe/json", nil)
	req.RemoteAddr = "127.0.0.1:40000"
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("statut %d, attendu 200", rec.Code)
	}
	return rec.Header().Get("Content-Encoding")
}

func TestTransverseCompression_ProfilHeberge(t *testing.T) {
	if got := contentEncodingOf(t, true); got != "gzip" {
		t.Errorf("Content-Encoding = %q, attendu gzip", got)
	}
}

func TestTransverseCompression_ProfilBureau(t *testing.T) {
	if got := contentEncodingOf(t, false); got != "" {
		t.Errorf("Content-Encoding = %q, attendu aucun", got)
	}
}
