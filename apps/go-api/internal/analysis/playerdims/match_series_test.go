package playerdims

import (
	"testing"
	"time"
)

func TestDimensionMatchValues_MeanOfMeasurePositionsPerMatch(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	refs := []MatchRef{
		{MatchID: "b", StartedAt: t0.Add(time.Hour)},
		{MatchID: "a", StartedAt: t0},
		{MatchID: "c", StartedAt: t0.Add(2 * time.Hour)},
	}
	defs := []MeasureDef{
		{Key: MeasureAccuracy, Dimension: DimShooting, HigherIsBetter: true},
		{Key: MeasureDamagePerKill, Dimension: DimShooting, HigherIsBetter: false},
		{Key: MeasureAssists, Dimension: DimTeamplay, HigherIsBetter: true},
		{Key: MeasureKillDistance, Dimension: DimShooting, HigherIsBetter: true, Style: true},
	}
	obs := []Observation{
		// match a : le joueur est premier en précision (100) et dernier en dégâts par frag (0) : 50.
		{"a", "me", MeasureAccuracy, 0.6}, {"a", "x", MeasureAccuracy, 0.4},
		{"a", "me", MeasureDamagePerKill, 200}, {"a", "x", MeasureDamagePerKill, 100},
		// match b : précision seule, dernier : 0. La distance (style) ne compte pas.
		{"b", "me", MeasureAccuracy, 0.3}, {"b", "x", MeasureAccuracy, 0.5},
		{"b", "me", MeasureKillDistance, 10}, {"b", "x", MeasureKillDistance, 90},
		// match c : seul le joueur a la mesure : pas de rang, pas de valeur ; un bot ne fait pas population.
		{"c", "me", MeasureAccuracy, 0.9},
		// une mesure d'une autre dimension n'entre pas.
		{"a", "me", MeasureAssists, 5}, {"a", "x", MeasureAssists, 1},
	}
	got := DimensionMatchValues(Input{XUID: "me", Current: refs, Observations: obs, Defs: defs}, DimShooting)
	want := []float64{50, 0}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
		}
	}
}

func TestDimensionMatchValues_IgnoresMatchesOutsideCurrent(t *testing.T) {
	obs := []Observation{{"z", "me", MeasureAccuracy, 0.6}, {"z", "x", MeasureAccuracy, 0.4}}
	defs := []MeasureDef{{Key: MeasureAccuracy, Dimension: DimShooting, HigherIsBetter: true}}
	if got := DimensionMatchValues(Input{XUID: "me", Observations: obs, Defs: defs}, DimShooting); len(got) != 0 {
		t.Errorf("got %v, want empty", got)
	}
}

func TestIsDimension(t *testing.T) {
	for _, d := range AllDimensions() {
		if !IsDimension(string(d)) {
			t.Errorf("%s should be a dimension", d)
		}
	}
	if IsDimension("combat") || IsDimension("") {
		t.Error("an old radar axis is not a dimension")
	}
}
