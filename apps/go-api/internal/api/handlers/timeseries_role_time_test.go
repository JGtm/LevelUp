package handlers_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"levelup/go-api/internal/domain"
)

func TestTimeseriesHandler_RolesOverTime(t *testing.T) {
	page := domain.TimeseriesPageResponse{RolesOverTime: &domain.RolesOverTime{
		Granularity: "month",
		Points: []domain.RolePeriodPoint{{PeriodLabel: "2026-10", StartedAtUTC: "2026-10-01T00:00:00Z",
			RoleTime: domain.RoleTime{MVPMS: 30_000, LVPMS: 60_000, RankedMS: 500_000, Matches: 2}}},
	}}
	w := postTimeseriesPage(t, page)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	want := `{"granularity":"month","points":[{"period_label":"2026-10","started_at_utc":"2026-10-01T00:00:00Z","mvp_ms":30000,"lvp_ms":60000,"ranked_ms":500000,"matches":2}]}`
	if got := string(body["roles_over_time"]); got != want {
		t.Errorf("roles_over_time %s, attendu %s", got, want)
	}

	w = postTimeseriesPage(t, domain.TimeseriesPageResponse{})
	body = nil
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if _, has := body["roles_over_time"]; has {
		t.Error("aucun match mesuré : roles_over_time doit être absent")
	}
}
