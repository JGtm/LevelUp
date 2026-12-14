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

// La période en cours n'est pas terminée : le lundi qui ouvre une semaine vide, une série hebdomadaire dont
// la dernière semaine réussie est la précédente n'est pas rompue, même sans protection restante.
func TestEvaluate_SemaineEnCoursVideNeRompPas(t *testing.T) {
	repo := newFakeRepo()
	ev := newEvaluator(repo)
	last := fixedDate(2026, 12, 9, 20) // mercredi, semaine du lundi 7 décembre
	if err := repo.Upsert(t.Context(), Streak{
		ID: "s1", UserID: "u1", TitleSlug: "halo_infinite", Type: StreakTypeWeeklyPlay,
		StartedAt: fixedDate(2026, 12, 1, 0), LastIncrementAt: &last, CurrentLength: 2, BestLength: 2,
		ShieldsUsed: MaxShieldsPerMonth, ShieldsAvailable: MaxShieldsPerMonth, Status: StreakStatusActive,
	}); err != nil {
		t.Fatal(err)
	}
	monday := fixedDate(2026, 12, 14, 9)
	res := evalOnce(t, ev, EvaluateInput{
		UserID: "u1", TitleSlug: "halo_infinite", Now: monday,
		Thresholds: map[StreakType]float64{StreakTypeWeeklyPlay: 0},
	})
	if res.Transition != TransitionNone {
		t.Fatalf("transition = %s, attendu aucune (semaine en cours, pas encore manquée)", res.Transition)
	}
	if res.Streak.Status == StreakStatusBroken || res.Streak.BrokenAt != nil || res.Streak.CurrentLength != 2 {
		t.Errorf("série = %+v, attendu active et intacte", res.Streak)
	}
	// Une fois la semaine finie sans match qualifiant, elle est bien manquée, datée du lundi de cette semaine.
	res = evalOnce(t, ev, EvaluateInput{
		UserID: "u1", TitleSlug: "halo_infinite", Now: fixedDate(2026, 12, 21, 9),
		Thresholds: map[StreakType]float64{StreakTypeWeeklyPlay: 0},
	})
	want := fixedDate(2026, 12, 14, 0)
	if res.Transition != TransitionBroken || res.Streak.BrokenAt == nil || !res.Streak.BrokenAt.Equal(want) {
		t.Errorf("rupture = %s %v, attendu à %s", res.Transition, res.Streak.BrokenAt, want)
	}
}
