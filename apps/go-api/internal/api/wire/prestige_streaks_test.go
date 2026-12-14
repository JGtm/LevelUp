package wire

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/progression/streaks"
)

func TestStreakMultiplierSource(t *testing.T) {
	lists := map[string][]streaks.Streak{
		"huit":   {{Status: streaks.StreakStatusActive, CurrentLength: 8}},
		"cassee": {{Status: streaks.StreakStatusBroken, CurrentLength: 30}},
	}
	src := streakMultiplierSource{list: func(_ context.Context, slug, _ string) ([]streaks.Streak, error) {
		if slug == "panne" {
			return nil, errors.New("lecture impossible")
		}
		return lists[slug], nil
	}}
	cases := map[string]float64{"huit": 1.25, "cassee": 1, "absent": 1}
	for slug, want := range cases {
		got, err := src.StreakMultiplier(context.Background(), slug, "halo_infinite")
		if err != nil || got != want {
			t.Errorf("%s : %v (err %v), want %v", slug, got, err, want)
		}
	}
	if _, err := src.StreakMultiplier(context.Background(), "panne", "halo_infinite"); err == nil {
		t.Error("une lecture en panne doit rendre une erreur")
	}
}
