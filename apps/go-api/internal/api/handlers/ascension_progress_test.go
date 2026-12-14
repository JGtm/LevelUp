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

type fakeProgressService struct {
	out domain.AscensionProgress
	err error

	gotPlayer, gotTitle string
}

func (f *fakeProgressService) Progress(_ context.Context, player, title string, _ time.Time) (domain.AscensionProgress, error) {
	f.gotPlayer, f.gotTitle = player, title
	return f.out, f.err
}

func progressRouter(svc port.AscensionProgressService) *chi.Mux {
	r := chi.NewRouter()
	h := handlers.NewAscensionProgressHandler(svc, "")
	r.Route("/api/v1/players/{player_slug}", func(sub chi.Router) { h.Mount(sub) })
	return r
}

func TestAscensionProgressHandler_CasComplet(t *testing.T) {
	start, cur := 48.0, 55.0
	exp := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	fake := &fakeProgressService{out: domain.AscensionProgress{
		Focus: &domain.AscensionFocus{
			Axis:      domain.AscensionLabeled{Key: "survival", Label: "Survie"},
			StartedAt: time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC), Start: &start, Current: &cur,
			Target: &domain.AscensionFocusTarget{Label: "1,4 par match", Value: 1.1, Target: 1.4, Direction: "at_least"},
			Series: []float64{50, 55},
		},
		Objectives: []domain.AscensionObjective{{
			ID: "c1", Label: "1,4 par match", Source: "coach", Tier: "heroic", Points: 150, Value: 1.1, Target: 1.4,
			Pace: domain.AscensionPace{State: domain.PaceOnTrack, Label: "Dans les temps"}, ExpiresAt: &exp,
		}},
		Proposals: []domain.AscensionProposal{{
			ID: "p1", Label: "L", Why: "Précision : 42 %", Tier: "heroic", Points: 150,
			Measure: &domain.AscensionLabeled{Key: "accuracy", Label: "Précision"}, Reach: &domain.AscensionReach{Hits: 6, Of: 20},
		}},
		Arc: &domain.AscensionArc{Label: "Survivant", Steps: []domain.AscensionArcStep{{Label: "A", Status: domain.ArcStepDone, Progress: 1}}},
	}}
	code, body := getJSON(t, progressRouter(fake), "/api/v1/players/jg/ascension/progress", "fr")
	if code != http.StatusOK {
		t.Fatalf("statut %d: %v", code, body)
	}
	if fake.gotPlayer != "jg" || fake.gotTitle != "halo_infinite" {
		t.Errorf("requête transmise: %q %q", fake.gotPlayer, fake.gotTitle)
	}
	for _, key := range []string{"focus", "objectives", "proposals", "arc"} {
		if _, ok := body[key]; !ok {
			t.Errorf("clé %q absente", key)
		}
	}
	focus, _ := body["focus"].(map[string]any)
	target, _ := focus["target"].(map[string]any)
	if target["target"] != 1.4 || target["value"] != 1.1 || focus["start"] != float64(48) {
		t.Errorf("cap: %v", focus)
	}
	props, _ := body["proposals"].([]any)
	p, _ := props[0].(map[string]any)
	reach, _ := p["reach"].(map[string]any)
	if reach["hits"] != float64(6) || reach["of"] != float64(20) || p["why"] != "Précision : 42 %" {
		t.Errorf("proposition: %v", p)
	}
	objs, _ := body["objectives"].([]any)
	o, _ := objs[0].(map[string]any)
	pace, _ := o["pace"].(map[string]any)
	if pace["state"] != "on_track" || o["points"] != float64(150) {
		t.Errorf("objectif: %v", o)
	}
}

func TestAscensionProgressHandler_CasVide(t *testing.T) {
	fake := &fakeProgressService{out: domain.AscensionProgress{Objectives: []domain.AscensionObjective{}, Proposals: []domain.AscensionProposal{}}}
	code, body := getJSON(t, progressRouter(fake), "/api/v1/players/jg/ascension/progress", "")
	if code != http.StatusOK {
		t.Fatalf("statut %d: %v", code, body)
	}
	if _, ok := body["focus"]; ok {
		t.Error("focus doit être omis sans campagne")
	}
	if _, ok := body["arc"]; ok {
		t.Error("arc doit être omis sans arc en cours")
	}
	if objs, ok := body["objectives"].([]any); !ok || len(objs) != 0 {
		t.Errorf("objectives: %v", body["objectives"])
	}
	if props, ok := body["proposals"].([]any); !ok || len(props) != 0 {
		t.Errorf("proposals: %v", body["proposals"])
	}
}

func TestAscensionProgressHandler_Erreurs(t *testing.T) {
	notFound := &port.ProgressionError{Kind: port.ProgErrPlayerNotFound, Err: errors.New("absent")}
	if code, _ := getJSON(t, progressRouter(&fakeProgressService{err: notFound}), "/api/v1/players/zz/ascension/progress", ""); code != http.StatusNotFound {
		t.Errorf("joueur introuvable: attendu 404, reçu %d", code)
	}
	if code, _ := getJSON(t, progressRouter(&fakeProgressService{err: errors.New("panne")}), "/api/v1/players/jg/ascension/progress", ""); code != http.StatusInternalServerError {
		t.Errorf("panne: attendu 500, reçu %d", code)
	}
}
