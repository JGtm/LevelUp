// Package handlers_test — match_exclusion_test.go : tests unitaires MatchExclusionHandler.
package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// mockMatchExclusionService implémente port.MatchExclusionService.
type mockMatchExclusionService struct {
	setErr  error
	running bool
}

func (m *mockMatchExclusionService) ScoresRecomputing() bool { return m.running }

func (m *mockMatchExclusionService) SetExclusion(_ context.Context, _ string, _ bool) error {
	return m.setErr
}

func newMatchExclusionRouter(factory handlers.ServiceFactory[port.MatchExclusionService]) *chi.Mux {
	r := chi.NewRouter()
	h := handlers.NewMatchExclusionHandler(factory)
	r.Route("/players/{player_slug}", func(sub chi.Router) {
		h.Mount(sub)
	})
	return r
}

func TestMatchExclusionHandler_Set_OK(t *testing.T) {
	mock := &mockMatchExclusionService{}
	factory := func(_ context.Context, slug string) (port.MatchExclusionService, error) {
		if slug != testPlayerSlug {
			return nil, errors.New("player_not_found")
		}
		return mock, nil
	}
	r := newMatchExclusionRouter(factory)

	body, _ := json.Marshal(domain.SetMatchExclusionRequest{Excluded: true})
	req := httptest.NewRequest(http.MethodPatch, "/players/test-player/matches/match-abc/exclusion", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", w.Code, w.Body.String())
	}
}

func TestMatchExclusionHandler_Set_DBError(t *testing.T) {
	mock := &mockMatchExclusionService{setErr: errors.New("db error")}
	factory := func(_ context.Context, slug string) (port.MatchExclusionService, error) {
		if slug != testPlayerSlug {
			return nil, errors.New("player_not_found")
		}
		return mock, nil
	}
	r := newMatchExclusionRouter(factory)

	body, _ := json.Marshal(domain.SetMatchExclusionRequest{Excluded: true})
	req := httptest.NewRequest(http.MethodPatch, "/players/test-player/matches/match-abc/exclusion", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d: %s", w.Code, w.Body.String())
	}
}

func TestMatchExclusionHandler_Set_PlayerNotFound(t *testing.T) {
	factory := func(_ context.Context, _ string) (port.MatchExclusionService, error) {
		return nil, errors.New("player_not_found")
	}
	r := newMatchExclusionRouter(factory)

	body, _ := json.Marshal(domain.SetMatchExclusionRequest{Excluded: true})
	req := httptest.NewRequest(http.MethodPatch, "/players/unknown/matches/match-abc/exclusion", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestMatchExclusionHandler_Set_RankedNotExcludable(t *testing.T) {
	mock := &mockMatchExclusionService{setErr: domain.ErrRankedMatchNotExcludable}
	factory := func(_ context.Context, slug string) (port.MatchExclusionService, error) {
		if slug != testPlayerSlug {
			return nil, errors.New("player_not_found")
		}
		return mock, nil
	}
	r := newMatchExclusionRouter(factory)

	body, _ := json.Marshal(domain.SetMatchExclusionRequest{Excluded: true})
	req := httptest.NewRequest(http.MethodPatch, "/players/test-player/matches/match-ranked/exclusion", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d: %s", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("ranked_not_excludable")) {
		t.Fatalf("body should carry error code 'ranked_not_excludable', got %s", w.Body.String())
	}
}

func TestMatchExclusionHandler_Set_MatchNotFound(t *testing.T) {
	mock := &mockMatchExclusionService{setErr: domain.ErrMatchNotFound}
	factory := func(_ context.Context, slug string) (port.MatchExclusionService, error) {
		if slug != testPlayerSlug {
			return nil, errors.New("player_not_found")
		}
		return mock, nil
	}
	r := newMatchExclusionRouter(factory)

	body, _ := json.Marshal(domain.SetMatchExclusionRequest{Excluded: true})
	req := httptest.NewRequest(http.MethodPatch, "/players/test-player/matches/ghost/exclusion", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("match_not_found")) {
		t.Fatalf("body should carry error code 'match_not_found', got %s", w.Body.String())
	}
}

// TestMatchExclusionHandler_List_* supprimés en revue 2026-04-29 P0.2 Q6
// (endpoint GET /match-exclusions retiré, voir match_exclusion.go).

// GET .../score-recompute dit si les notes du joueur sont en cours de recalcul.
func TestMatchExclusionHandler_ScoreRecompute(t *testing.T) {
	for _, running := range []bool{true, false} {
		r := newMatchExclusionRouter(func(context.Context, string) (port.MatchExclusionService, error) {
			return &mockMatchExclusionService{running: running}, nil
		})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/players/test-player/score-recompute", nil))
		var got domain.ScoreRecomputeStatus
		if err := json.Unmarshal(w.Body.Bytes(), &got); w.Code != http.StatusOK || err != nil || got.Running != running {
			t.Fatalf("running=%v : statut %d, corps %s (%v)", running, w.Code, w.Body.String(), err)
		}
	}
}
