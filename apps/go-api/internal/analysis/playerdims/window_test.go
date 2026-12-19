package playerdims

import (
	"fmt"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

func matchesEvery(days float64, n int, last time.Time) []MatchRef {
	out := make([]MatchRef, n)
	for i := 0; i < n; i++ {
		out[n-1-i] = MatchRef{
			MatchID:   fmt.Sprintf("m%d", n-1-i),
			StartedAt: last.Add(-time.Duration(float64(i) * days * 24 * float64(time.Hour))),
		}
	}
	return out
}

func TestParseWindow(t *testing.T) {
	for in, want := range map[string]WindowKind{"": Window90d, "30d": Window30d, "season": WindowSeason, "12m": Window12m} {
		if got, ok := ParseWindow(in); !ok || got != want {
			t.Errorf("ParseWindow(%q) = %q, %v", in, got, ok)
		}
	}
	if _, ok := ParseWindow("7d"); ok {
		t.Error("7d n'est pas une fenêtre")
	}
}

func TestResolveRange(t *testing.T) {
	if r := ResolveRange(Window30d, now, nil); !r.From.Equal(now.AddDate(0, 0, -30)) {
		t.Errorf("30d : %v", r.From)
	}
	if r := ResolveRange(Window12m, now, nil); !r.From.Equal(now.AddDate(-1, 0, 0)) {
		t.Errorf("12m : %v", r.From)
	}
	start := now.AddDate(0, 0, -40)
	if r := ResolveRange(WindowSeason, now, &start); !r.From.Equal(start) {
		t.Errorf("saison : %v", r.From)
	}
	if r := ResolveRange(WindowSeason, now, nil); !r.From.Equal(now.AddDate(0, 0, -90)) {
		t.Errorf("saison inconnue : repli sur 90 jours, reçu %v", r.From)
	}
	old := now.AddDate(-3, 0, 0)
	if r := ResolveRange(WindowSeason, now, &old); !r.From.Equal(LookbackStart(now)) {
		t.Errorf("une saison ancienne ne dépasse pas 12 mois : %v", r.From)
	}
}

func TestSelectMatches_FenetreSuffisante(t *testing.T) {
	all := matchesEvery(1, 40, now.Add(-time.Hour))
	s := SelectMatches(all, ResolveRange(Window90d, now, nil), now)
	if s.Widened || !s.EnoughData || len(s.Matches) != 40 {
		t.Fatalf("fenêtre pleine : %+v", s)
	}
}

func TestSelectMatches_ElargieAuxCinquanteDerniers(t *testing.T) {
	// 60 matchs espacés de 4 jours : 30 jours n'en contiennent que 8, les 50 derniers couvrent 196 jours.
	all := matchesEvery(4, 60, now.Add(-time.Hour))
	s := SelectMatches(all, ResolveRange(Window30d, now, nil), now)
	if !s.Widened || !s.EnoughData || len(s.Matches) != WidenedMatchCount {
		t.Fatalf("élargissement attendu aux %d derniers : widened=%v n=%d", WidenedMatchCount, s.Widened, len(s.Matches))
	}
	if !s.Range.From.Equal(s.Matches[0].StartedAt) || s.Matches[0].StartedAt.After(s.Matches[1].StartedAt) {
		t.Fatalf("intervalle effectif ou ordre faux : %+v", s.Range)
	}
}

func TestSelectMatches_JamaisAuDelaDeDouzeMois(t *testing.T) {
	// 100 matchs espacés de 10 jours : seuls ceux des 12 derniers mois comptent.
	all := matchesEvery(10, 100, now.Add(-time.Hour))
	s := SelectMatches(all, ResolveRange(Window30d, now, nil), now)
	for _, m := range s.Matches {
		if m.StartedAt.Before(LookbackStart(now)) {
			t.Fatalf("match hors des 12 mois retenu : %v", m.StartedAt)
		}
	}
}

func TestSelectMatches_PasAssezDeDonnees(t *testing.T) {
	all := matchesEvery(1, 20, now.Add(-time.Hour))
	s := SelectMatches(all, ResolveRange(Window90d, now, nil), now)
	if s.EnoughData || s.Widened || len(s.Matches) != 20 {
		t.Fatalf("20 matchs : profil en construction, reçu %+v", s)
	}
	if s := SelectMatches(nil, ResolveRange(Window90d, now, nil), now); s.EnoughData || len(s.Matches) != 0 {
		t.Fatalf("aucun match : %+v", s)
	}
}

func TestPreviousMatches(t *testing.T) {
	all := matchesEvery(1, 200, now.Add(-time.Hour))
	r := ResolveRange(Window30d, now, nil)
	prev := PreviousMatches(all, r, now)
	if len(prev) == 0 {
		t.Fatal("la fenêtre précédente de 30 jours existe")
	}
	for _, m := range prev {
		if !m.StartedAt.Before(r.From) || m.StartedAt.Before(r.From.Add(-30*24*time.Hour)) {
			t.Fatalf("match hors de la fenêtre précédente : %v", m.StartedAt)
		}
	}
	if got := PreviousMatches(all, ResolveRange(Window12m, now, nil), now); got != nil {
		t.Fatalf("la précédente de 12 mois sortirait des 12 mois : %d matchs", len(got))
	}
}
