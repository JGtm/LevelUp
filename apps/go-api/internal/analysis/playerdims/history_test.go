package playerdims

import (
	"testing"
	"time"
)

func TestHistorySliceCount(t *testing.T) {
	for _, c := range []struct {
		kind    WindowKind
		matches int
		want    int
	}{
		{Window90d, 45, 2}, {Window90d, 39, 0}, {Window90d, 30, 0}, {Window90d, 40, 2}, {Window90d, 59, 2},
		{Window90d, 60, 3}, {Window90d, 130, 6}, {Window90d, 1000, 6}, {Window30d, 130, 6},
		{WindowSeason, 130, 6}, {WindowSeason, 240, 12}, {Window12m, 1000, 12}, {Window12m, 45, 2},
	} {
		if got := HistorySliceCount(c.kind, c.matches); got != c.want {
			t.Errorf("%s, %d matchs : %d tranches, attendu %d", c.kind, c.matches, got, c.want)
		}
	}
}

func TestSplitRange(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	r := Range{From: from, To: from.Add(90 * 24 * time.Hour)}
	parts := SplitRange(r, 6)
	if len(parts) != 6 || !parts[0].From.Equal(r.From) || !parts[5].To.Equal(r.To) {
		t.Fatalf("tranches = %+v", parts)
	}
	for i := 1; i < len(parts); i++ {
		if !parts[i].From.Equal(parts[i-1].To) || parts[i].To.Sub(parts[i].From) != 15*24*time.Hour {
			t.Errorf("tranche %d non contiguë ou de durée inégale : %+v", i, parts[i])
		}
	}
}
