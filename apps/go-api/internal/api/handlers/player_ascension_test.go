package handlers_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

type fakeAscension struct {
	err        error
	gotPlayer  string
	gotWindow  string
	gotScope   string
	callsCount int
}

func (f *fakeAscension) Profile(ctx context.Context, player, window string, now time.Time) (*domain.AscensionProfile, error) {
	return f.ProfileInScope(ctx, player, window, "", now)
}

func (f *fakeAscension) ProfileInScope(_ context.Context, player, window, scope string, _ time.Time) (*domain.AscensionProfile, error) {
	f.callsCount++
	f.gotPlayer, f.gotWindow, f.gotScope = player, window, scope
	if f.err != nil {
		return nil, f.err
	}
	pos := 72.5
	return &domain.AscensionProfile{
		Window:     domain.AscensionWindow{Matches: 41, FilmMatches: 12},
		EnoughData: true,
		Type:       &domain.AscensionLabeled{Key: "shooting", Label: "Tireur"},
		Dimensions: []domain.AscensionDimension{{
			Key: "shooting", Label: "Tir", Position: &pos,
			Measures: []domain.AscensionMeasure{{Key: "accuracy", Label: "Précision", Value: 0.5, Unit: "fraction", HigherIsBetter: true, Position: &pos, Matches: 41, Source: "all"}},
		}},
		Strengths: []domain.AscensionHighlight{}, ToImprove: []domain.AscensionHighlight{},
		Contexts: []domain.AscensionContext{}, SessionCurve: []domain.AscensionSessionPoint{},
	}, nil
}

func ascensionRouter(svc port.PlayerAscensionService) *chi.Mux {
	r := chi.NewRouter()
	h := handlers.NewPlayerAscensionHandler(svc)
	r.Route("/api/v1/players/{player_slug}", func(sub chi.Router) { h.Mount(sub) })
	return r
}

func TestPlayerAscensionHandler_FenetreEtProjection(t *testing.T) {
	for _, c := range []struct{ query, want string }{{"", "90d"}, {"?window=30d", "30d"}, {"?window=season", "season"}, {"?window=12m", "12m"}} {
		fake := &fakeAscension{}
		code, body := getJSON(t, ascensionRouter(fake), "/api/v1/players/jg/ascension/profile"+c.query, "")
		if code != http.StatusOK || body["enough_data"] != true {
			t.Fatalf("%q : %d %v", c.query, code, body)
		}
		if fake.gotWindow != c.want || fake.gotPlayer != "jg" {
			t.Errorf("%q : fenêtre %q, joueur %q ; attendu %q, jg", c.query, fake.gotWindow, fake.gotPlayer, c.want)
		}
		dims, _ := body["dimensions"].([]any)
		if len(dims) != 1 {
			t.Fatalf("dimensions = %v", body["dimensions"])
		}
		typ, _ := body["type"].(map[string]any)
		if typ["key"] != "shooting" || typ["label"] != "Tireur" {
			t.Errorf("type = %v", typ)
		}
	}
}

func TestPlayerAscensionHandler_FenetreInvalideRefuseeAvantLeService(t *testing.T) {
	fake := &fakeAscension{}
	code, _ := getJSON(t, ascensionRouter(fake), "/api/v1/players/jg/ascension/profile?window=7d", "")
	if code < 400 || code >= 500 {
		t.Fatalf("code = %d, attendu un refus 4xx", code)
	}
	if fake.callsCount != 0 {
		t.Error("le service ne doit pas être appelé pour une fenêtre hors énumération")
	}
}

func TestPlayerAscensionHandler_ErreursTypees(t *testing.T) {
	notFound := &fakeAscension{err: &port.ProgressionError{Kind: port.ProgErrPlayerNotFound, Err: context.Canceled}}
	if code, _ := getJSON(t, ascensionRouter(notFound), "/api/v1/players/x/ascension/profile", ""); code != http.StatusNotFound {
		t.Errorf("joueur inconnu : %d, attendu 404", code)
	}
	boom := &fakeAscension{err: context.DeadlineExceeded}
	if code, _ := getJSON(t, ascensionRouter(boom), "/api/v1/players/x/ascension/profile", ""); code != http.StatusInternalServerError {
		t.Errorf("échec du service : %d, attendu 500", code)
	}
}

func TestPlayerAscensionHandler_Perimetre(t *testing.T) {
	for _, c := range []struct{ query, want string }{{"", "all"}, {"?scope=ranked", "ranked"}, {"?window=30d&scope=social", "social"}} {
		fake := &fakeAscension{}
		if code, _ := getJSON(t, ascensionRouter(fake), "/api/v1/players/jg/ascension/profile"+c.query, ""); code != http.StatusOK {
			t.Fatalf("%q : %d", c.query, code)
		}
		if fake.gotScope != c.want {
			t.Errorf("%q : périmètre %q, attendu %q", c.query, fake.gotScope, c.want)
		}
	}
	fake := &fakeAscension{}
	code, _ := getJSON(t, ascensionRouter(fake), "/api/v1/players/jg/ascension/profile?scope=firefight", "")
	if code < 400 || code >= 500 || fake.callsCount != 0 {
		t.Errorf("périmètre hors énumération : code %d, appels %d", code, fake.callsCount)
	}
}
