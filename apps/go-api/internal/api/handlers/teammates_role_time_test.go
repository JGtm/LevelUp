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

// postTeammatesPage joue un POST /pages/teammates servi par une réponse figée et rend le corps brut.
func postTeammatesPage(t *testing.T, page domain.TeammatesPageResponse) map[string]json.RawMessage {
	t.Helper()
	mock := &mockTeammatesService{page: page}
	factory := func(_ context.Context, _ string) (port.TeammatesService, string, string, error) {
		return mock, testXUID1, testGamertag, nil
	}
	req := httptest.NewRequest(http.MethodPost, "/players/test-player/pages/teammates", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	newTeammatesRouter(factory).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body
}

func TestTeammatesHandler_RoleTimeByMember(t *testing.T) {
	body := postTeammatesPage(t, domain.TeammatesPageResponse{RoleTimeByMember: []domain.SquadMemberRoleTime{
		{XUID: "xu1", Gamertag: "Moi", RoleTime: domain.RoleTime{MVPMS: 90_000, RankedMS: 500_000, Matches: 2}},
	}})
	want := `[{"xuid":"xu1","gamertag":"Moi","mvp_ms":90000,"lvp_ms":0,"ranked_ms":500000,"matches":2}]`
	if got := string(body["role_time_by_member"]); got != want {
		t.Errorf("role_time_by_member %s, attendu %s", got, want)
	}
	if _, has := postTeammatesPage(t, domain.TeammatesPageResponse{})["role_time_by_member"]; has {
		t.Error("sans mesure : role_time_by_member doit être absent")
	}
}
