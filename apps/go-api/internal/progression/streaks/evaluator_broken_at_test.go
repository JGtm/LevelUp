package streaks

import (
	"testing"
	"time"
)

// La date de coupure d'une série rompue par l'évaluateur est le début de la première période manquée,
// jamais l'instant de la synchronisation, et c'est la même date que celle de la lecture d'une série
// périmée (StaleBreak) : l'écran ne change pas de date selon qu'une synchronisation a tourné ou non.

func brokenAtAfterAbsence(t *testing.T, st StreakType, initial []MatchActivity, played, syncAt time.Time) (evaluated, stale time.Time) {
	t.Helper()
	repo := newFakeRepo()
	ev := newEvaluator(repo)
	thresholds := map[StreakType]float64{st: 0}
	evalOnce(t, ev, EvaluateInput{
		UserID: "u1", TitleSlug: "halo_infinite", Now: played,
		Matches: initial, Thresholds: thresholds,
	})
	before, err := repo.GetActive(t.Context(), "u1", "halo_infinite", st)
	if err != nil || before == nil {
		t.Fatalf("série initiale absente: %v", err)
	}
	cut, isStale := before.StaleBreak(syncAt)
	if !isStale {
		t.Fatalf("la série devrait être périmée à %s", syncAt)
	}
	res := evalOnce(t, ev, EvaluateInput{
		UserID: "u1", TitleSlug: "halo_infinite", Now: syncAt, Matches: initial, Thresholds: thresholds,
	})
	if res.Transition != TransitionBroken || res.Streak.BrokenAt == nil {
		t.Fatalf("attendu une rupture datée, obtenu %s (BrokenAt %v)", res.Transition, res.Streak.BrokenAt)
	}
	return *res.Streak.BrokenAt, cut
}

func TestEvaluate_RuptureApresLongueAbsence_JourDatePremierJourManque(t *testing.T) {
	played := fixedDate(2026, 11, 10, 20)
	syncAt := fixedDate(2026, 12, 14, 9)
	got, stale := brokenAtAfterAbsence(t, StreakTypeDailyPlay, []MatchActivity{{PlayedAt: played}}, played, syncAt)
	want := fixedDate(2026, 11, 11, 0)
	if !got.Equal(want) {
		t.Errorf("BrokenAt = %s, attendu le premier jour manqué %s (pas la synchronisation)", got, want)
	}
	if !got.Equal(stale) {
		t.Errorf("évaluateur %s et lecture périmée %s doivent donner la même date", got, stale)
	}
}

func TestEvaluate_RuptureApresLongueAbsence_SerieHebdoDateeAuLundi(t *testing.T) {
	played := fixedDate(2026, 11, 10, 20) // mardi, semaine du lundi 9 novembre
	syncAt := fixedDate(2026, 12, 14, 9)
	var week []MatchActivity
	for i := 0; i < 5; i++ {
		week = append(week, MatchActivity{PlayedAt: played.Add(time.Duration(i) * time.Minute)})
	}
	got, stale := brokenAtAfterAbsence(t, StreakTypeWeeklyPlay, week, played, syncAt)
	want := fixedDate(2026, 11, 16, 0)
	if !got.Equal(want) {
		t.Errorf("BrokenAt = %s, attendu le lundi de la première semaine manquée %s", got, want)
	}
	if !got.Equal(stale) {
		t.Errorf("évaluateur %s et lecture périmée %s doivent donner la même date", got, stale)
	}
}
