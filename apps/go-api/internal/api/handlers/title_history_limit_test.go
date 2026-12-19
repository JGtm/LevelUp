package handlers_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/platform/dbprofiles"
)

// PATCH .../history-limit règle la profondeur d'historique d'un titre : la limite est validée avant tout
// appel au port, rendue sous sa forme canonique, et les erreurs du magasin de profils se mappent.
func TestTitleSyncHandler_LimiteDHistorique(t *testing.T) {
	f := &fpTitleProfiles{}
	r := chi.NewRouter()
	r.Route("/players/{player_slug}/titles/{slug}", func(sub chi.Router) { handlers.NewTitleSyncHandler(f).Mount(sub) })
	patch := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPatch, "/players/Spartan/titles/halo_5/history-limit", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	if w := patch(`{"kind":"since","since":"2026-03-01"}`); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), `"since":"2026-03-01"`) || !strings.Contains(w.Body.String(), `"title_slug":"halo_5"`) {
		t.Fatalf("depuis une date : %d %s", w.Code, w.Body.String())
	}
	if w := patch(`{"kind":"last","matches":120}`); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"matches":120`) {
		t.Fatalf("derniers matchs : %d %s", w.Code, w.Body.String())
	}
	if w := patch(`{"kind":"all"}`); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"kind":"all"`) {
		t.Fatalf("tout : %d %s", w.Code, w.Body.String())
	}
	if got := strings.Join(f.calls, ";"); got != "limit halo_5 Spartan since:2026-03-01;limit halo_5 Spartan last:120;limit halo_5 Spartan all" {
		t.Errorf("appels du port : %s", got)
	}

	// Limite invalide : 400 sans appel au port.
	before := len(f.calls)
	for _, bad := range []string{`{"kind":"since","since":"demain"}`, `{"kind":"since","since":"2999-01-01"}`, `{"kind":"last","matches":0}`, `{"kind":"all","matches":4}`} {
		if w := patch(bad); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "history_limit_invalid") {
			t.Errorf("%s : %d %s, want 400 history_limit_invalid", bad, w.Code, w.Body.String())
		}
	}
	if len(f.calls) != before {
		t.Errorf("une limite invalide a atteint le port : %v", f.calls[before:])
	}

	f.err = fmt.Errorf("x: %w", dbprofiles.ErrEntryNotFound)
	if w := patch(`{"kind":"all"}`); w.Code != http.StatusNotFound {
		t.Errorf("couple inconnu : %d %s, want 404", w.Code, w.Body.String())
	}
	f.err = errors.New("disque")
	if w := patch(`{"kind":"all"}`); w.Code != http.StatusInternalServerError {
		t.Errorf("erreur disque : %d %s, want 500", w.Code, w.Body.String())
	}
}
