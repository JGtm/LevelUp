package handlers_test

// weapon_precision_contract_test.go — ce que les handlers touchés par le bloc « Précision » transmettent et
// servent : la clé `precision_weapon` du corps des Séries temporelles arrive au service, et les champs
// `precision_series` et `weapon_precision` sortent sous leur nom de contrat.

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// recordingTimeseriesService retient la requête reçue.
type recordingTimeseriesService struct {
	got  domain.TimeseriesQueryRequest
	page domain.TimeseriesPageResponse
}

func (m *recordingTimeseriesService) GetPage(_ context.Context, req domain.TimeseriesQueryRequest) (domain.TimeseriesPageResponse, error) {
	m.got = req
	return m.page, nil
}

func TestTimeseriesHandler_PrecisionWeaponEtPrecisionSeries(t *testing.T) {
	mock := &recordingTimeseriesService{page: domain.TimeseriesPageResponse{
		PrecisionSeries: &domain.PrecisionSeries{
			Weapons:          []domain.PrecisionSeriesWeapon{{Label: "Toutes armes", HeadState: domain.PrecisionHeadUnavailable}},
			SelectedWeaponID: "0xBR75",
			Points:           []domain.PrecisionSeriesPoint{},
		},
	}}
	r := newTimeseriesRouter(func(_ context.Context, _ string) (port.TimeseriesService, error) { return mock, nil })
	body := strings.NewReader(`{"filters":{},"precision_weapon":"0xBR75","precision_role":"sniper"}`)
	req := httptest.NewRequest(http.MethodPost, "/players/test-player/pages/timeseries", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("attendu 200, obtenu %d : %s", w.Code, w.Body.String())
	}
	if mock.got.PrecisionWeapon != "0xBR75" {
		t.Errorf("precision_weapon transmis = %q, attendu 0xBR75", mock.got.PrecisionWeapon)
	}
	if mock.got.PrecisionRole != "sniper" {
		t.Errorf("precision_role transmis = %q, attendu sniper", mock.got.PrecisionRole)
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("réponse illisible : %v", err)
	}
	if _, ok := out["precision_series"]; !ok {
		t.Errorf("clé precision_series absente : %s", w.Body.String())
	}
	if _, ok := out["weapon_accuracy"]; ok {
		t.Error("l'ancienne clé weapon_accuracy ne doit plus sortir")
	}
}

func TestTimeseriesHandler_SansPrecisionLaCleEstOmise(t *testing.T) {
	mock := &recordingTimeseriesService{}
	r := newTimeseriesRouter(func(_ context.Context, _ string) (port.TimeseriesService, error) { return mock, nil })
	body, _ := json.Marshal(domain.TimeseriesQueryRequest{})
	req := httptest.NewRequest(http.MethodPost, "/players/test-player/pages/timeseries", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "precision_series") {
		t.Errorf("titre sans précision : clé omise attendue, code %d : %s", w.Code, w.Body.String())
	}
}

func TestTrendsHandler_WeaponPrecision(t *testing.T) {
	page := domain.TrendsPageResponse{WeaponPrecision: &domain.TrendsWeaponPrecision{Rows: []domain.TrendsWeaponRow{
		{Label: "Toutes armes"},
	}}}
	w := postTrends(t, &mockTrendsService{page: page}, nil, "{}")
	if w.Code != http.StatusOK {
		t.Fatalf("attendu 200, obtenu %d : %s", w.Code, w.Body.String())
	}
	var out struct {
		WeaponPrecision *struct {
			Rows []struct {
				Label string `json:"label"`
			} `json:"rows"`
		} `json:"weapon_precision"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("réponse illisible : %v", err)
	}
	if out.WeaponPrecision == nil || len(out.WeaponPrecision.Rows) != 1 || out.WeaponPrecision.Rows[0].Label != "Toutes armes" {
		t.Errorf("weapon_precision mal servi : %s", w.Body.String())
	}

	w = postTrends(t, &mockTrendsService{}, nil, "{}")
	if strings.Contains(w.Body.String(), "weapon_precision") {
		t.Error("sans précision, weapon_precision doit être omis")
	}
}
