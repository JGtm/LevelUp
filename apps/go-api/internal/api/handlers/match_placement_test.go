package handlers_test

// match_placement_test.go — la place et le titre de fin de match d'une ligne passent tels quels par les
// deux routes qui servent les lignes de l'historique (page Historique et Explorateur).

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

func pageAvecPlacement() domain.MatchHistoryPageResponse {
	rang, taille := 1, 8
	return domain.MatchHistoryPageResponse{Table: domain.MatchHistoryTable{Items: []domain.MatchHistoryRow{
		{MatchID: "m1", MatchPlacementFields: domain.MatchPlacementFields{LobbyRank: &rang, LobbySize: &taille, FinalRole: domain.FinalRoleMVP}},
		{MatchID: "m2"},
	}}}
}

// lignesBrutes décode les lignes de la réponse en cartes, pour voir les clés absentes.
func lignesBrutes(t *testing.T, body []byte) []map[string]any {
	t.Helper()
	var resp struct {
		Table struct {
			Items []map[string]any `json:"items"`
		} `json:"table"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("décodage : %v", err)
	}
	if len(resp.Table.Items) != 2 {
		t.Fatalf("%d lignes, attendu 2 : %s", len(resp.Table.Items), body)
	}
	return resp.Table.Items
}

func exigerPlacement(t *testing.T, items []map[string]any) {
	t.Helper()
	if items[0]["lobby_rank"] != float64(1) || items[0]["lobby_size"] != float64(8) || items[0]["final_role"] != "mvp" {
		t.Fatalf("ligne mesurée : %v", items[0])
	}
	for _, k := range []string{"lobby_rank", "lobby_size", "final_role"} {
		if _, ok := items[1][k]; ok {
			t.Fatalf("ligne sans tableau : clé %s présente, attendu absente", k)
		}
	}
}

func TestMatchHistoryQuery_PlaceEtTitreDeFin(t *testing.T) {
	mock := &mockMatchHistoryService{page: pageAvecPlacement()}
	r := newMatchHistoryRouter(func(_ context.Context, _ string) (port.MatchHistoryService, string, string, error) {
		return mock, testXUID1, testGamertag, nil
	})
	body, _ := json.Marshal(domain.MatchHistoryQueryRequest{})
	req := httptest.NewRequest(http.MethodPost, "/players/test-player/pages/match-history/query", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("code %d : %s", w.Code, w.Body.String())
	}
	exigerPlacement(t, lignesBrutes(t, w.Body.Bytes()))
}

func TestExplorerMatchesQuery_PlaceEtTitreDeFin(t *testing.T) {
	body, _ := json.Marshal(domain.ExplorerMatchesQueryRequest{})
	w := postMatchesQuery(t, &capturingMatchHist{page: pageAvecPlacement()}, body)
	if w.Code != http.StatusOK {
		t.Fatalf("code %d : %s", w.Code, w.Body.String())
	}
	exigerPlacement(t, lignesBrutes(t, w.Body.Bytes()))
}
