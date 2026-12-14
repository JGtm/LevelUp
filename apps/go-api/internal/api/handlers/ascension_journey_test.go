package handlers_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// fakeJourneyService enregistre la requête et rend le parcours préparé.
type fakeJourneyService struct {
	out domain.AscensionJourney
	err error

	gotPlayer, gotTitle string
	gotQuery            port.AscensionJourneyQuery
}

func (f *fakeJourneyService) Journey(_ context.Context, player, title string, q port.AscensionJourneyQuery, _ time.Time) (domain.AscensionJourney, error) {
	f.gotPlayer, f.gotTitle, f.gotQuery = player, title, q
	return f.out, f.err
}

func journeyRouter(svc port.AscensionJourneyService) *chi.Mux {
	r := chi.NewRouter()
	h := handlers.NewAscensionJourneyHandler(svc, "")
	r.Route("/api/v1/players/{player_slug}", func(sub chi.Router) { h.Mount(sub) })
	return r
}

func TestAscensionJourneyHandler_ProjetteLeParcoursEtTransmetLaRequete(t *testing.T) {
	next := 1500
	fake := &fakeJourneyService{out: domain.AscensionJourney{
		RatingYear: []domain.AscensionJourneyPoint{{Date: "2026-12-01", Value: 24.5}},
		Events: []domain.AscensionJourneyEvent{{
			ID: "ch-1", Kind: domain.JourneyKindObjective, Date: time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC),
			Label: "Objectif réussi", Detail: "+40 points",
		}},
		Prestige: &domain.AscensionJourneyPrestige{
			Level: 3, LevelName: "Sergent", Points: 1200, NextThreshold: &next, Bonus: 1.25,
			Weekly:  []domain.AscensionJourneyWeek{{Week: "2026-12-07", Objectives: 40}},
			Friends: []domain.AscensionJourneyFriend{{Gamertag: "Ami", Points: 800}},
		},
		Records:        []domain.AscensionJourneyRecord{},
		Calendar:       []domain.ActivityDay{{Date: "2026-12-10", Count: 3}},
		Streaks:        []domain.AscensionJourneyStreak{{From: "2026-12-01", To: "2026-12-10", Status: "active"}},
		NextMilestones: []domain.AscensionJourneyMilestone{{Label: "Mille frags", Value: 950, Threshold: 1000}},
	}}
	code, body := getJSON(t, journeyRouter(fake), "/api/v1/players/jg/ascension/journey?kinds=objectif,%20palier&limit=20", "fr")
	if code != http.StatusOK {
		t.Fatalf("statut %d: %v", code, body)
	}
	if fake.gotPlayer != "jg" || fake.gotTitle != "halo_infinite" || fake.gotQuery.Limit != 20 ||
		len(fake.gotQuery.Kinds) != 2 || fake.gotQuery.Kinds[0] != "objectif" || fake.gotQuery.Kinds[1] != "palier" {
		t.Errorf("requête transmise: player=%q title=%q query=%+v", fake.gotPlayer, fake.gotTitle, fake.gotQuery)
	}
	for _, key := range []string{"rating_year", "events", "prestige", "records", "calendar", "streaks", "next_milestones"} {
		if _, ok := body[key]; !ok {
			t.Errorf("clé %q absente de la réponse", key)
		}
	}
	prestige, _ := body["prestige"].(map[string]any)
	if prestige["level"] != float64(3) || prestige["next_threshold"] != float64(1500) || prestige["bonus"] != 1.25 {
		t.Errorf("prestige: %v", prestige)
	}
	events, _ := body["events"].([]any)
	first, _ := events[0].(map[string]any)
	if first["id"] != "ch-1" || first["kind"] != "objectif" || first["detail"] != "+40 points" {
		t.Errorf("événement: %v", first)
	}
}

func TestAscensionJourneyHandler_SansPrestigeLeBlocEstOmis(t *testing.T) {
	fake := &fakeJourneyService{}
	code, body := getJSON(t, journeyRouter(fake), "/api/v1/players/jg/ascension/journey", "")
	if code != http.StatusOK {
		t.Fatalf("statut %d: %v", code, body)
	}
	if _, ok := body["prestige"]; ok {
		t.Error("le bloc prestige doit être omis quand le module est absent")
	}
	if fake.gotQuery.Limit != 0 || len(fake.gotQuery.Kinds) != 0 {
		t.Errorf("requête par défaut: %+v", fake.gotQuery)
	}
}

func TestAscensionJourneyHandler_GenreInconnuEstRefuse(t *testing.T) {
	fake := &fakeJourneyService{}
	code, _ := getJSON(t, journeyRouter(fake), "/api/v1/players/jg/ascension/journey?kinds=objectif,bidule", "")
	if code != http.StatusBadRequest {
		t.Fatalf("attendu 400, reçu %d", code)
	}
}

func TestAscensionJourneyHandler_LimiteAuDelaDuPlafondEstRefusee(t *testing.T) {
	code, _ := getJSON(t, journeyRouter(&fakeJourneyService{}), "/api/v1/players/jg/ascension/journey?limit=201", "")
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("attendu 422, reçu %d", code)
	}
}

func TestAscensionJourneyHandler_Erreurs(t *testing.T) {
	notFound := &port.ProgressionError{Kind: port.ProgErrPlayerNotFound, Err: errors.New("absent")}
	code, _ := getJSON(t, journeyRouter(&fakeJourneyService{err: notFound}), "/api/v1/players/zz/ascension/journey", "")
	if code != http.StatusNotFound {
		t.Errorf("joueur introuvable: attendu 404, reçu %d", code)
	}
	code, _ = getJSON(t, journeyRouter(&fakeJourneyService{err: errors.New("panne")}), "/api/v1/players/jg/ascension/journey", "")
	if code != http.StatusInternalServerError {
		t.Errorf("panne: attendu 500, reçu %d", code)
	}
}
