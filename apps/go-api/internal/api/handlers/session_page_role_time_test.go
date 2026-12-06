package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

func TestSessionPageHandler_RoleTime_SessionMesureeEtNon(t *testing.T) {
	mock := &mockSessionPageService{resp: domain.SessionPageResponse{
		CurrentSession: &domain.SessionCompareEntry{SessionLabel: "S1",
			RoleTime: &domain.RoleTime{MVPMS: 90_000, LVPMS: 0, RankedMS: 700_000, Matches: 2}},
		CompareSession: &domain.SessionCompareEntry{SessionLabel: "S0"},
	}}
	factory := func(_ context.Context, _ string) (port.SessionPageService, error) { return mock, nil }
	req := httptest.NewRequest(http.MethodPost, "/players/test-player/pages/sessions/detail",
		bytes.NewReader([]byte(`{"enable_compare":true}`)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	newSessionPageRouter(factory).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var body struct {
		Current map[string]json.RawMessage `json:"current_session"`
		Compare map[string]json.RawMessage `json:"compare_session"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	want := `{"mvp_ms":90000,"lvp_ms":0,"ranked_ms":700000,"matches":2}`
	if got := string(body.Current["role_time"]); got != want {
		t.Errorf("session affichée : role_time %s, attendu %s", got, want)
	}
	if _, has := body.Compare["role_time"]; has {
		t.Error("session comparée sans match mesuré : role_time doit être absent")
	}
}
