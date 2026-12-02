package handlers_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
)

type fakeMatchHighlights struct {
	page domain.MatchHighlightsPage
	err  error
	seen *string
}

func (f fakeMatchHighlights) GetMatchHighlights(_ context.Context, matchID string) (domain.MatchHighlightsPage, error) {
	if f.seen != nil {
		*f.seen = matchID
	}
	return f.page, f.err
}

type fakeScopeHighlights struct {
	page domain.HighlightsScopePage
	err  error
	seen *domain.HighlightsScopeQuery
}

func (f fakeScopeHighlights) QueryScope(_ context.Context, q domain.HighlightsScopeQuery) (domain.HighlightsScopePage, error) {
	if f.seen != nil {
		*f.seen = q
	}
	return f.page, f.err
}

func newHighlightsRouter(match port.MatchHighlightsService, matchErr error, scope port.HighlightsScopeService, scopeErr error) *chi.Mux {
	h := handlers.NewHighlightsHandler(
		func(context.Context, string) (port.MatchHighlightsService, error) { return match, matchErr },
		func(context.Context, string) (port.HighlightsScopeService, error) { return scope, scopeErr },
	)
	r := chi.NewRouter()
	r.Route("/players/{player_slug}", func(sub chi.Router) {
		h.MountMatch(sub)
		h.MountScope(sub)
	})
	return r
}

func serve(r http.Handler, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func sampleMatchPage() domain.MatchHighlightsPage {
	start := int64(8300)
	return domain.MatchHighlightsPage{
		MatchID: "m1", ClockKnown: true,
		Moments: []domain.HighlightMoment{{
			ID: "h1", Rank: 1, Kind: "clutch", KindLabel: "Coup décisif", Score: 91.5, XUID: "1001", Gamertag: "Alpha",
			StartReplayMs: 3300, EndReplayMs: 4290, StartMatchMs: &start,
		}},
	}
}

func TestHighlightsMatch_Champs(t *testing.T) {
	var seen string
	r := newHighlightsRouter(fakeMatchHighlights{page: sampleMatchPage(), seen: &seen}, nil, nil, nil)
	w := serve(r, http.MethodGet, "/players/JGtm/matches/m1/highlights", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if seen != "m1" {
		t.Errorf("match transmis = %q", seen)
	}
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	moments := got["moments"].([]any)
	m := moments[0].(map[string]any)
	for _, k := range []string{"id", "rank", "kind", "kind_label", "score", "xuid", "gamertag",
		"start_replay_ms", "end_replay_ms", "start_match_ms"} {
		if _, ok := m[k]; !ok {
			t.Errorf("champ %q absent : %v", k, m)
		}
	}
	if _, ok := m["clip_duration_s"]; ok {
		t.Error("clip_duration_s servi : la durée d'un clip est celle du web, appliquée aux bornes du moment")
	}
	if _, ok := m["end_match_ms"]; ok {
		t.Error("end_match_ms servi alors qu'aucun lecteur ne l'utilise")
	}
	if _, ok := got["frame_interval_ms"]; ok {
		t.Error("frame_interval_ms servi alors qu'aucun lecteur ne l'utilise")
	}
	if got["clock_known"] != true {
		t.Errorf("en-tête = %v", got)
	}
}

func TestHighlightsMatch_Erreurs(t *testing.T) {
	cases := []struct {
		name string
		svc  port.MatchHighlightsService
		fErr error
		want int
		code string
	}{
		{"joueur inconnu", nil, errors.New("no such player"), http.StatusNotFound, "player_not_found"},
		{"match sans fichier", fakeMatchHighlights{err: port.ErrHighlightsNotAvailable}, nil, http.StatusNotFound, "highlights_not_available"},
		{"titre sans temps forts", fakeMatchHighlights{err: games.ErrCapabilityNotSupported}, nil, http.StatusServiceUnavailable, "capability_not_supported"},
		{"panne", fakeMatchHighlights{err: errors.New("disque")}, nil, http.StatusInternalServerError, "match_highlights_error"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := serve(newHighlightsRouter(c.svc, c.fErr, nil, nil), http.MethodGet, "/players/JGtm/matches/m1/highlights", "")
			if w.Code != c.want || !strings.Contains(w.Body.String(), c.code) {
				t.Errorf("status=%d body=%s, attendu %d %s", w.Code, w.Body.String(), c.want, c.code)
			}
			if strings.Contains(w.Body.String(), "disque") {
				t.Error("le texte de l'erreur part au client")
			}
		})
	}
}

func TestHighlightsMatch_FichierSansMomentEstUneListeVide(t *testing.T) {
	page := domain.MatchHighlightsPage{MatchID: "m1", Moments: []domain.HighlightMoment{}}
	w := serve(newHighlightsRouter(fakeMatchHighlights{page: page}, nil, nil, nil), http.MethodGet, "/players/JGtm/matches/m1/highlights", "")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"moments":[]`) {
		t.Errorf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func sampleScopePage() domain.HighlightsScopePage {
	mapName, mode := "Live Fire", "Slayer"
	perf := 68
	kda := 3.5
	return domain.HighlightsScopePage{
		Summary: domain.HighlightsScopeSummary{TotalMoments: 1, MatchesWithMoments: 1, MatchesAwaitingHighlights: 3},
		Records: []domain.HighlightsScopeRecord{{
			Match: domain.MatchHistoryRow{
				MatchID: "m1", StartTime: time.Date(2026, 12, 1, 21, 5, 0, 0, time.UTC), MapUI: &mapName, ModeUI: &mode,
				Outcome: "win", OutcomeCode: 2, Kills: 22, Deaths: 14, Assists: 4, KDA: &kda, PerformanceScoreRelative: &perf, PerfTier: 2,
			},
			Moment: domain.HighlightMoment{ID: "h1", Kind: "series", KindLabel: "Série d'éliminations", XUID: "1001"},
		}},
		Pagination: domain.PaginationMeta{Total: 1, Page: 1, PageSize: 20},
	}
}

// fullFilters : l'objet `filters` complet, tel que l'Explorer l'envoie (modes : Slayer).
const fullFilters = `{"filter_mode":"period","period":{"start_date":null,"end_date":null},` +
	`"sessions":{"picked_session_label":null,"picked_solo_session_label":null,"picked_squad_session_label":null,"picked_sessions":[],"gap_minutes":0},` +
	`"cascade":{"experience_types":[],"playlists":[],"modes":["Slayer"],"maps":[]}}`

func TestHighlightsScope_LignesAuFormatDeLExplorer(t *testing.T) {
	var seen domain.HighlightsScopeQuery
	r := newHighlightsRouter(nil, nil, fakeScopeHighlights{page: sampleScopePage(), seen: &seen}, nil)
	body := `{"filters":` + fullFilters + `,"teammate_xuids":["1002"],` +
		`"pagination":{"page":2,"page_size":10},"sort_field":"kda","sort_dir":"desc"}`
	w := serve(r, http.MethodPost, "/players/JGtm/pages/highlights/query", body)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if len(seen.TeammateXUIDs) != 1 || seen.TeammateXUIDs[0] != "1002" || seen.Pagination.Page != 2 ||
		seen.SortField != "kda" || len(seen.Filters.Cascade.Modes) != 1 {
		t.Errorf("requête transmise = %+v", seen)
	}
	var got struct {
		Summary map[string]any `json:"summary"`
		Table   struct {
			Items []struct {
				Match  map[string]any `json:"match"`
				Moment map[string]any `json:"moment"`
			} `json:"items"`
			Pagination map[string]any `json:"pagination"`
		} `json:"table"`
		AvailableSortFields []string `json:"available_sort_fields"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Table.Items) != 1 {
		t.Fatalf("lignes = %d", len(got.Table.Items))
	}
	row := got.Table.Items[0]
	for _, k := range []string{"start_time", "map_ui", "mode_ui", "outcome", "kills", "deaths", "assists", "kda", "perf_score", "perf_tier"} {
		if _, ok := row.Match[k]; !ok {
			t.Errorf("colonne d'Explorer %q absente : %v", k, row.Match)
		}
	}
	if row.Moment["kind_label"] != "Série d'éliminations" {
		t.Errorf("moment = %v", row.Moment)
	}
	if got.Summary["matches_awaiting_highlights"].(float64) != 3 || len(got.AvailableSortFields) != len(domain.HighlightsSortFields) {
		t.Errorf("résumé ou champs de tri = %v / %v", got.Summary, got.AvailableSortFields)
	}
}

func TestHighlightsScope_PerimetreVideSansErreur(t *testing.T) {
	page := domain.HighlightsScopePage{Pagination: domain.PaginationMeta{Page: 1, PageSize: 20}}
	w := serve(newHighlightsRouter(nil, nil, fakeScopeHighlights{page: page}, nil), http.MethodPost, "/players/JGtm/pages/highlights/query", `{}`)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"items":[]`) {
		t.Errorf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestHighlightsScope_Erreurs(t *testing.T) {
	const url = "/players/JGtm/pages/highlights/query"
	ok := fakeScopeHighlights{}
	cases := []struct {
		name string
		r    http.Handler
		body string
		want int
		code string
	}{
		{"joueur inconnu", newHighlightsRouter(nil, nil, nil, errors.New("inconnu")), `{}`, http.StatusNotFound, "player_not_found"},
		{"champ de tri inconnu", newHighlightsRouter(nil, nil, ok, nil), `{"sort_field":"bogus"}`, http.StatusBadRequest, "invalid_request"},
		{"sens de tri inconnu", newHighlightsRouter(nil, nil, ok, nil), `{"sort_dir":"up"}`, http.StatusBadRequest, "invalid_request"},
		{"JSON invalide", newHighlightsRouter(nil, nil, ok, nil), `{"filters":`, http.StatusBadRequest, "invalid_body"},
		{"page trop grande", newHighlightsRouter(nil, nil, ok, nil), `{"pagination":{"page":1,"page_size":5000}}`, http.StatusBadRequest, "invalid_request"},
		{"xuid vide", newHighlightsRouter(nil, nil, ok, nil), `{"teammate_xuids":[" "]}`, http.StatusBadRequest, "invalid_request"},
		{"titre sans temps forts", newHighlightsRouter(nil, nil, fakeScopeHighlights{err: games.ErrCapabilityNotSupported}, nil), `{}`, http.StatusServiceUnavailable, "capability_not_supported"},
		{"panne", newHighlightsRouter(nil, nil, fakeScopeHighlights{err: errors.New("disque")}, nil), `{}`, http.StatusInternalServerError, "highlights_scope_error"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := serve(c.r, http.MethodPost, url, c.body)
			if w.Code != c.want || !strings.Contains(w.Body.String(), c.code) {
				t.Errorf("status=%d body=%s, attendu %d %s", w.Code, w.Body.String(), c.want, c.code)
			}
		})
	}
}

// TestHighlightsScope_CorpsReelDuWeb : le corps exact que l'application envoie (testdata/highlights_scope_request.json,
// relu aussi par le test web de useHighlightsList). Il n'a ni les trois libellés de session ni `match_context` :
// un corps typé par Huma le refusait en 422.
func TestHighlightsScope_CorpsReelDuWeb(t *testing.T) {
	raw, err := os.ReadFile("testdata/highlights_scope_request.json")
	if err != nil {
		t.Fatal(err)
	}
	var seen domain.HighlightsScopeQuery
	r := newHighlightsRouter(nil, nil, fakeScopeHighlights{page: sampleScopePage(), seen: &seen}, nil)
	w := serve(r, http.MethodPost, "/players/JGtm/pages/highlights/query", string(raw))
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if len(seen.TeammateXUIDs) != 2 || seen.Filters.Sessions.GapMinutes != 120 || seen.SortField != "start_time" || seen.Pagination.PageSize != 20 {
		t.Errorf("requête transmise = %+v", seen)
	}
}

// TestHighlightsScope_FiltresDeLExplorer : la route accepte l'ensemble des filtres de l'Explorer, dates nulles
// ou renseignées, sans libellé de session.
func TestHighlightsScope_FiltresDeLExplorer(t *testing.T) {
	r := newHighlightsRouter(nil, nil, fakeScopeHighlights{page: sampleScopePage()}, nil)
	for name, filters := range map[string]string{
		"dates nulles":        `{"period":{"start_date":null,"end_date":null}}`,
		"dates renseignées":   `{"filter_mode":"period","period":{"start_date":"2026-11-01T00:00:00Z","end_date":"2026-12-01T00:00:00Z"}}`,
		"sessions":            `{"filter_mode":"sessions","sessions":{"picked_sessions":["s1"],"gap_minutes":120}}`,
		"cascade":             `{"cascade":{"modes":["Slayer"],"maps":["Live Fire"]}}`,
		"contexte de match":   `{"match_context":"squad"}`,
		"libellés de session": `{"sessions":{"picked_session_label":null,"picked_squad_session_label":"x","gap_minutes":0}}`,
	} {
		t.Run(name, func(t *testing.T) {
			w := serve(r, http.MethodPost, "/players/JGtm/pages/highlights/query", `{"filters":`+filters+`}`)
			if w.Code != http.StatusOK {
				t.Errorf("status=%d body=%s", w.Code, w.Body.String())
			}
		})
	}
}
