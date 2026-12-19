package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// getMatchViewJSON sert `resp` par le handler de la vue du match et rend l'onglet `team_tab` brut.
func getMatchViewJSON(t *testing.T, resp domain.MatchViewResponse) map[string]json.RawMessage {
	t.Helper()
	factory := func(_ context.Context, _ string) (port.MatchViewService, error) {
		return &mockMatchViewService{resp: resp}, nil
	}
	req := httptest.NewRequest(http.MethodGet, "/players/test-player/matches/m1", nil)
	w := httptest.NewRecorder()
	newMatchViewRouter(factory).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var body struct {
		TeamTab map[string]json.RawMessage `json:"team_tab"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return body.TeamTab
}

func TestMatchViewHandler_RoleTimeline_MesureeSerialisee(t *testing.T) {
	resp := domain.MatchViewResponse{TeamTab: domain.MatchTeamTab{RoleTimeline: &domain.MatchRoleTimeline{
		Status: domain.RoleTimelineMeasured, SliceMS: 30_000, Estimated: true,
		Slices:  []domain.MatchRoleSlice{{StartMS: 0, EndMS: 30_000, MVPXUID: "a"}},
		Players: []domain.MatchRolePlayer{{XUID: "a", MVPMS: 30_000, RankedMS: 30_000}},
	}}}
	raw, ok := getMatchViewJSON(t, resp)["role_timeline"]
	if !ok {
		t.Fatal("role_timeline absent de team_tab")
	}
	var got struct {
		Status  string           `json:"status"`
		SliceMS int64            `json:"slice_ms"`
		Slices  []map[string]any `json:"slices"`
		Players []map[string]any `json:"players"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.Status != "measured" || got.SliceMS != 30_000 || len(got.Slices) != 1 || len(got.Players) != 1 {
		t.Fatalf("bloc sérialisé %s", raw)
	}
	if _, has := got.Slices[0]["lvp_xuid"]; has {
		t.Errorf("lvp_xuid vide sérialisé : %s", raw)
	}
	if got.Players[0]["lvp_ms"] != float64(0) || got.Players[0]["joined_ms"] != float64(0) {
		t.Errorf("durées nulles d'un joueur mesuré absentes : %s", raw)
	}
}

func TestMatchViewHandler_RoleTimeline_StatutSeulOuAbsent(t *testing.T) {
	sans := domain.MatchViewResponse{TeamTab: domain.MatchTeamTab{RoleTimeline: &domain.MatchRoleTimeline{Status: domain.RoleTimelineNoFilm}}}
	if raw := getMatchViewJSON(t, sans)["role_timeline"]; string(raw) != `{"status":"no_film"}` {
		t.Errorf("match sans film : %s, attendu le statut seul", raw)
	}
	if _, has := getMatchViewJSON(t, domain.MatchViewResponse{})["role_timeline"]; has {
		t.Error("titre sans la mesure : role_timeline doit être absent")
	}
}
