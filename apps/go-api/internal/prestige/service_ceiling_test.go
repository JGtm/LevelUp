package prestige

import "testing"

// Le plafond d'une métrique est le maximum de son échelle ; 0 pour une métrique sans maximum.
func TestMetricCeiling(t *testing.T) {
	cases := map[string]float64{
		"accuracy": 1, "FieldAccuracy": 1, "win_rate": 100, "FieldWinRate": 100,
		"mvp_share": 1, "near_teammate_time": 1, "equipment_used_share": 0,
		"kda": 0, "kills": 0, "kills_per_min": 0,
	}
	for metric, want := range cases {
		if got := MetricCeiling(metric); got != want {
			t.Errorf("MetricCeiling(%q) = %v, attendu %v", metric, got, want)
		}
	}
}
