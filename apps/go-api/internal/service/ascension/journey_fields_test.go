package ascension

import (
	"context"
	"testing"
	"time"

	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/prestige"
	"levelup/go-api/internal/progression/streaks"
)

type fakeLevels struct{ gains []port.JourneyLevelGain }

func (f fakeLevels) LevelGains(context.Context, string, time.Time) ([]port.JourneyLevelGain, error) {
	return f.gains, nil
}

func TestJourney_SerieRompue_PorteLaDateDInterruption(t *testing.T) {
	prog := fakeProgression{streaks: []streaks.Streak{
		{ID: "act", Type: streaks.StreakTypeDailyPlay, StartedAt: at(12), CurrentLength: 12, Status: streaks.StreakStatusActive, LastIncrementAt: ptr(at(0))},
		{ID: "brk", Type: streaks.StreakTypeDailyPlay, StartedAt: at(60), CurrentLength: 20, Status: streaks.StreakStatusBroken, LastIncrementAt: ptr(at(41)), BrokenAt: ptr(at(40))},
	}}
	got, _ := newTestService(prog, &fakeActivity{}, nil).Journey(context.Background(), "jg", "halo_infinite", port.AscensionJourneyQuery{}, journeyNow)
	if len(got.Streaks) != 2 {
		t.Fatalf("séries: %+v", got.Streaks)
	}
	if b := got.Streaks[0].BrokenAt; b == nil || *b != at(40).Format("2006-01-02") {
		t.Errorf("série rompue sans broken_at: %+v", got.Streaks[0])
	}
	if got.Streaks[1].BrokenAt != nil {
		t.Errorf("une série active n'a pas de broken_at: %+v", got.Streaks[1])
	}
}

func TestJourney_PrestigeNiveaux(t *testing.T) {
	fp := &fakePrestige{state: port.JourneyPrestigeState{
		Points: 600,
		Levels: []prestige.LevelThreshold{{Name: "Recrue", Threshold: 0}, {Name: "Soldat", Threshold: 500}},
	}}
	svc := newTestService(fakeProgression{}, &fakeActivity{}, func(d *JourneyDeps) { d.Prestige = fp })
	got, _ := svc.Journey(context.Background(), "jg", "halo_infinite", port.AscensionJourneyQuery{}, journeyNow)
	if got.Prestige == nil || len(got.Prestige.Levels) != 2 || got.Prestige.Levels[1].Label != "Soldat" || got.Prestige.Levels[1].Threshold != 500 {
		t.Errorf("niveaux: %+v", got.Prestige)
	}
}

func TestJourney_NiveauGagne_LigneDuJournal(t *testing.T) {
	svc := newTestService(fakeProgression{}, &fakeActivity{}, func(d *JourneyDeps) {
		d.Levels = fakeLevels{gains: []port.JourneyLevelGain{{ID: "2", At: at(3), Level: 2, Name: "Vétéran"}}}
	})
	got, _ := svc.Journey(context.Background(), "jg", "halo_infinite", port.AscensionJourneyQuery{Kinds: []string{"niveau"}}, journeyNow)
	if len(got.Events) != 1 || got.Events[0].ID != "2" || got.Events[0].Kind != "niveau" ||
		got.Events[0].Label != "Niveau de prestige gagné : Vétéran" {
		t.Errorf("événements: %+v", got.Events)
	}
	en, _ := svc.Journey(i18n.WithContext(context.Background(), i18n.Locale("en")), "jg", "halo_infinite", port.AscensionJourneyQuery{Kinds: []string{"niveau"}}, journeyNow)
	if en.Events[0].Label != "Prestige level reached: Vétéran" {
		t.Errorf("en: %+v", en.Events)
	}
}

func TestJourney_ObjectifTermine_DetailCibleEtPoints(t *testing.T) {
	svc := newTestService(fakeProgression{}, &fakeActivity{}, func(d *JourneyDeps) {
		d.Objectives = fakeObjectives{objs: []port.JourneyObjective{
			{ID: "o1", Label: "Frags", Status: port.JourneyObjectiveCompleted, At: at(1), Points: 40, Target: 36.2},
			{ID: "o2", Label: "Sans cible", Status: port.JourneyObjectiveCompleted, At: at(2), Points: 10},
		}}
	})
	got, _ := svc.Journey(context.Background(), "jg", "halo_infinite", port.AscensionJourneyQuery{Kinds: []string{"objectif"}}, journeyNow)
	d := map[string]string{}
	for _, e := range got.Events {
		d[e.ID] = e.Detail
	}
	if d["o1"] != "Cible atteinte : 36,2 · +40 points" || d["o2"] != "+10 points" {
		t.Errorf("détails: %+v", d)
	}
}
