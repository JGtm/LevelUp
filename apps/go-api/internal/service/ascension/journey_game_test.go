package ascension

import (
	"context"
	"errors"
	"testing"
	"time"

	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
)

type fakeGameChallenges struct {
	list []port.JourneyGameChallenge
	err  error
}

func (f fakeGameChallenges) FinishedGameChallenges(context.Context, string, time.Time) ([]port.JourneyGameChallenge, error) {
	return f.list, f.err
}

func gameService(src port.JourneyGameChallengeSource) *JourneyService {
	return newTestService(fakeProgression{}, &fakeActivity{}, func(d *JourneyDeps) { d.GameChallenges = src })
}

func TestJourney_DefisOfficiels_EvenementsLangueEtFiltre(t *testing.T) {
	svc := gameService(fakeGameChallenges{list: []port.JourneyGameChallenge{
		{Path: "c1", FinishedAt: at(2), XP: 100, Titles: map[string]string{"fr": "Abattre dix ennemis", "en": "Defeat ten enemies"}},
		{Path: "c2", FinishedAt: at(5), XP: 40, Titles: map[string]string{"": "Titre sans langue"}},
		{Path: "c3", FinishedAt: at(6), XP: 10, Titles: map[string]string{}},
	}})
	q := port.AscensionJourneyQuery{Kinds: []string{"defi"}}

	fr, err := svc.Journey(context.Background(), "jg", "halo_infinite", q, journeyNow)
	if err != nil || len(fr.Events) != 3 {
		t.Fatalf("err=%v events=%+v", err, fr.Events)
	}
	if e := fr.Events[0]; e.ID != "c1" || e.Kind != "defi" || e.Label != "Abattre dix ennemis" || e.Detail != "+100 XP" {
		t.Errorf("fr: %+v", e)
	}
	if fr.Events[1].Label != "Titre sans langue" {
		t.Errorf("repli sur n'importe quelle capture : %+v", fr.Events[1])
	}
	if fr.Events[2].Label != "c3" {
		t.Errorf("sans titre : le chemin sert de libellé, got %+v", fr.Events[2])
	}

	ctx := i18n.WithContext(context.Background(), i18n.Locale("en"))
	en, _ := svc.Journey(ctx, "jg", "halo_infinite", q, journeyNow)
	if en.Events[0].Label != "Defeat ten enemies" {
		t.Errorf("en: %+v", en.Events[0])
	}

	// Un autre filtre n'en voit aucun.
	other, _ := svc.Journey(context.Background(), "jg", "halo_infinite", port.AscensionJourneyQuery{Kinds: []string{"arc"}}, journeyNow)
	if len(other.Events) != 0 {
		t.Errorf("kinds=arc : %+v", other.Events)
	}
}

func TestJourney_DefisOfficiels_BilanHebdomadaire(t *testing.T) {
	svc := gameService(fakeGameChallenges{list: []port.JourneyGameChallenge{
		{Path: "c1", FinishedAt: at(1), XP: 100}, // semaine courante (le dimanche 13)
		{Path: "c2", FinishedAt: at(2), XP: 50},  // même semaine
		{Path: "c3", FinishedAt: at(9), XP: 30},  // semaine précédente
		{Path: "c4", FinishedAt: at(200), XP: 999},
	}})
	got, _ := svc.Journey(context.Background(), "jg", "halo_infinite", port.AscensionJourneyQuery{}, journeyNow)
	if len(got.GameChallenges) != journeyWeeks {
		t.Fatalf("%d semaines, want %d (vides comprises)", len(got.GameChallenges), journeyWeeks)
	}
	last, prev := got.GameChallenges[journeyWeeks-1], got.GameChallenges[journeyWeeks-2]
	if last.Week != "2026-12-07" || last.Completed != 2 || last.XP != 150 {
		t.Errorf("semaine courante : %+v", last)
	}
	if prev.Completed != 1 || prev.XP != 30 {
		t.Errorf("semaine précédente : %+v", prev)
	}
	if first := got.GameChallenges[0]; first.Completed != 0 || first.XP != 0 {
		t.Errorf("semaine vide : %+v", first)
	}
}

func TestJourney_DefisOfficiels_SourceEnPanneOuAbsente(t *testing.T) {
	got, err := gameService(fakeGameChallenges{err: errors.New("base verrouillée")}).
		Journey(context.Background(), "jg", "halo_infinite", port.AscensionJourneyQuery{}, journeyNow)
	if err != nil || len(got.GameChallenges) != 0 || len(got.Events) != 0 {
		t.Errorf("err=%v %+v", err, got)
	}
	none, _ := gameService(nil).Journey(context.Background(), "jg", "halo_infinite", port.AscensionJourneyQuery{}, journeyNow)
	if none.GameChallenges == nil || len(none.GameChallenges) != 0 {
		t.Errorf("sans source : tableau vide attendu, got %#v", none.GameChallenges)
	}
}
