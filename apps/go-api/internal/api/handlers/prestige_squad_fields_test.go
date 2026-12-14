package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"levelup/go-api/internal/prestige"
)

// Le corps de création bâti depuis une proposition servie (règle du modèle + template_id) arrive intact au service.
func TestPrestigeHandler_CreateSquadChallenge_FromProposal(t *testing.T) {
	prop := prestige.SquadProposal{
		TemplateID: "t1", Label: "L", Points: 10,
		EvalType: prestige.EvalCumulative, WindowType: prestige.WindowRollingDays, WindowValue: "7", TargetPerMember: 25,
	}
	raw, err := json.Marshal(prop)
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	body["title_slug"], body["mode"], body["created_by"] = "halo_infinite", "collective", "u1"
	payload, _ := json.Marshal(body)

	mock := &mockPrestigeService{}
	router := newSquadRouter(mock)
	req := httptest.NewRequest(http.MethodPost, "/squads/squad_1/challenges", bytes.NewReader(payload))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	got := mock.lastCreateSquadChallReq
	if got.TemplateID != "t1" || got.EvalType != prestige.EvalCumulative || got.WindowType != prestige.WindowRollingDays ||
		got.WindowValue != "7" || got.TargetPerMember != 25 {
		t.Errorf("requête de création = %+v", got)
	}
}
