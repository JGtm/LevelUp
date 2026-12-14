package ascension

import (
	"context"
	"strings"
	"testing"
	"time"

	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/progression/records"
	"levelup/go-api/internal/progression/streaks"
)

var (
	locFR = i18n.Locale("fr")
	locEN = i18n.Locale("en")
)

func recordLabel(t *testing.T, loc i18n.Locale, metric string, value float64) string {
	t.Helper()
	got := journeyRecordEvents(context.Background(), []records.RecordHistory{
		{ID: "r", Metric: metric, Period: records.RecordPeriod90d, Value: value, AchievedAt: journeyNow},
	}, journeyNow.AddDate(0, 0, -1), loc)
	if len(got) != 1 {
		t.Fatalf("attendu un événement, reçu %d", len(got))
	}
	return got[0].Label
}

func TestJourneyRecordEvents_PrecisionEnPourcentageDansLaLangue(t *testing.T) {
	if got := recordLabel(t, locFR, "accuracy", 0.7364); got != "Record battu : Précision 73,6 %" {
		t.Errorf("fr: %q", got)
	}
	if got := recordLabel(t, locEN, "accuracy", 0.7364); got != "Record broken: Accuracy 73.6 %" {
		t.Errorf("en: %q", got)
	}
}

func TestJourneyRecordEvents_NombreDansLaLangue(t *testing.T) {
	if got := recordLabel(t, locFR, "pspm", 465.73); got != "Record battu : Score personnel par minute 465,73" {
		t.Errorf("fr: %q", got)
	}
	if got := recordLabel(t, locEN, "pspm", 465.73); got != "Record broken: Personal score per minute 465.73" {
		t.Errorf("en: %q", got)
	}
}

// Une ligne d'historique écrite avant les bornes de vraisemblance porte une précision en 0..100 : elle
// n'entre pas au journal plutôt que d'y paraître multipliée par cent.
func TestJourneyRecordEvents_ValeurHorsBornesIgnoree(t *testing.T) {
	got := journeyRecordEvents(context.Background(), []records.RecordHistory{
		{ID: "legacy", Metric: "accuracy", Period: records.RecordPeriod90d, Value: 69.64, AchievedAt: journeyNow},
	}, journeyNow.AddDate(0, 0, -1), locFR)
	if len(got) != 0 {
		t.Fatalf("une précision hors 0..1 ne doit pas être listée: %+v", got)
	}
}

func brokenStreak(id string, st streaks.StreakType, length int) streaks.Streak {
	return streaks.Streak{
		ID: id, Type: st, StartedAt: at(20), CurrentLength: length, BestLength: length,
		Status: streaks.StreakStatusBroken, BrokenAt: ptr(at(5)), LastIncrementAt: ptr(at(6)),
	}
}

func TestJourneyStreakEvents_SerieCourteInterrompueAbsente(t *testing.T) {
	list := []streaks.Streak{
		brokenStreak("d1", streaks.StreakTypeDailyPlay, journeyMinBrokenDays-1),
		brokenStreak("d3", streaks.StreakTypeDailyPlay, journeyMinBrokenDays),
		brokenStreak("w1", streaks.StreakTypeWeeklyPlay, journeyMinBrokenWeeks-1),
		brokenStreak("w2", streaks.StreakTypeWeeklyPlay, journeyMinBrokenWeeks),
	}
	got := journeyStreakEvents(list, at(100), locFR)
	ids := map[string]bool{}
	for _, e := range got {
		ids[e.ID] = true
	}
	if len(ids) != 2 || !ids["d3"] || !ids["w2"] {
		t.Fatalf("événements: %v", ids)
	}
}

func TestJourney_FiltreSeriesCourtesAvecLimite(t *testing.T) {
	var list []streaks.Streak
	for i := 0; i < 10; i++ {
		s := brokenStreak("short"+string(rune('a'+i)), streaks.StreakTypeDailyPlay, 1)
		list = append(list, s)
	}
	list = append(list, brokenStreak("long", streaks.StreakTypeDailyPlay, 7))
	svc := newTestService(fakeProgression{streaks: list}, &fakeActivity{}, nil)
	got, err := svc.Journey(ctxFR(), "p", "halo_infinite", portQuery("serie", 3), journeyNow)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Events) != 1 || got.Events[0].ID != "long" {
		t.Fatalf("événements: %+v", got.Events)
	}
}

func TestBreakStaleStreaks_SerieDontLeDernierJourEstLoin(t *testing.T) {
	last := time.Date(2026, 11, 10, 20, 0, 0, 0, time.UTC)
	stale := streaks.Streak{
		ID: "s", Type: streaks.StreakTypeDailyPlay, StartedAt: last, LastIncrementAt: &last,
		CurrentLength: 1, BestLength: 1, Status: streaks.StreakStatusActive,
	}
	fresh := stale
	fresh.ID, fresh.LastIncrementAt = "f", ptr(journeyNow.AddDate(0, 0, -1))
	weekly := stale
	weekly.ID, weekly.Type = "w", streaks.StreakTypeWeeklyPlay

	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	got := breakStaleStreaks([]streaks.Streak{stale, fresh, weekly}, now)
	if got[0].Status != streaks.StreakStatusBroken || got[0].BrokenAt == nil ||
		got[0].BrokenAt.Format("2006-01-02") != "2026-11-11" {
		t.Errorf("série quotidienne périmée: %+v", got[0])
	}
	if got[1].Status != streaks.StreakStatusActive {
		t.Errorf("une série jouée hier reste en cours: %+v", got[1])
	}
	if got[2].Status != streaks.StreakStatusBroken || got[2].BrokenAt.Format("2006-01-02") != "2026-11-16" {
		t.Errorf("série hebdomadaire périmée (coupure au lundi suivant): %+v", got[2])
	}
	if stale.Status != streaks.StreakStatusActive {
		t.Error("la liste d'entrée ne doit pas être modifiée")
	}
}

func TestJourney_SerieEnCoursPerimeeApparaitInterrompue(t *testing.T) {
	last := time.Date(2026, 11, 10, 20, 0, 0, 0, time.UTC)
	prog := fakeProgression{streaks: []streaks.Streak{{
		ID: "s", Type: streaks.StreakTypeDailyPlay, StartedAt: last, LastIncrementAt: &last,
		CurrentLength: 1, BestLength: 1, Status: streaks.StreakStatusActive,
	}}}
	svc := newTestService(prog, &fakeActivity{}, nil)
	got, _ := svc.Journey(ctxFR(), "p", "halo_infinite", portQuery("", 0), journeyNow)
	if len(got.Streaks) != 1 || got.Streaks[0].Status != "broken" || got.Streaks[0].BrokenAt == nil ||
		*got.Streaks[0].BrokenAt != "2026-11-11" {
		t.Fatalf("séries: %+v", got.Streaks)
	}
	for _, e := range got.Events {
		if strings.HasPrefix(e.Label, "Série en cours") {
			t.Errorf("une série périmée ne doit pas être annoncée en cours: %q", e.Label)
		}
	}
}

func ctxFR() context.Context { return i18n.WithContext(context.Background(), locFR) }

func portQuery(kind string, limit int) port.AscensionJourneyQuery {
	q := port.AscensionJourneyQuery{Limit: limit}
	if kind != "" {
		q.Kinds = []string{kind}
	}
	return q
}
