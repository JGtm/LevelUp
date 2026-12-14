package coachadvisor_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"levelup/go-api/internal/prestige"
	"levelup/go-api/internal/progression/coachadvisor"
)

// fakeReach sert vingt valeurs dont `hits` atteignent n'importe quelle cible, les autres aucune.
type fakeReach struct {
	hits      int
	err       error
	matchCall int
	sliceCall int
	lastDays  int
	lastCumul bool
}

// values rend ReachUnits valeurs dont `hits` atteignent n'importe quelle cible : très hautes pour une métrique
// « au moins », très basses pour une métrique « au plus » ; les autres sont du côté opposé.
func (f *fakeReach) values(metric string) []float64 {
	hit, miss := 1e9, 1e-9
	if prestige.MetricDirection(metric).AtMost() {
		hit, miss = miss, hit
	}
	out := make([]float64, coachadvisor.ReachUnits)
	for i := range out {
		if i < f.hits {
			out[i] = hit
		} else {
			out[i] = miss
		}
	}
	return out
}

func (f *fakeReach) RecentMatches(_ context.Context, _, metric string, window int) ([]prestige.MatchData, error) {
	f.matchCall++
	if f.err != nil {
		return nil, f.err
	}
	vals := f.values(metric)[:window]
	out := make([]prestige.MatchData, len(vals))
	for i, v := range vals {
		out[i] = prestige.MatchData{MetricValue: v}
	}
	return out, nil
}

func (f *fakeReach) SliceValues(_ context.Context, _, metric string, cumulative bool, sliceDays, slices int, _ time.Time) ([]float64, error) {
	f.sliceCall++
	f.lastDays, f.lastCumul = sliceDays, cumulative
	if f.err != nil {
		return nil, f.err
	}
	return f.values(metric)[:slices], nil
}

func generateWithReach(t *testing.T, reach *fakeReach, tpl prestige.Template) []coachadvisor.Proposal {
	t.Helper()
	_, tplRepo, _, deps := buildFullDeps(t)
	tplRepo.templates[tpl.ID] = tpl
	deps.Reach = reach
	out, err := coachadvisor.NewService(deps).GenerateProposals(context.Background(), coachadvisor.GenerateInput{
		UserID: "u1", TitleSlug: "halo_infinite", ProactiveEnabled: true,
		Signals: []coachadvisor.Signal{
			{Kind: coachadvisor.SignalCombatPatternActive, Metric: "accuracy", RadarAxis: "combat", Strength: 0.75},
		},
	})
	if err != nil {
		t.Fatalf("GenerateProposals: %v", err)
	}
	return out
}

func reachTemplate(windowType prestige.WindowType, windowValue string, eval prestige.EvalType) prestige.Template {
	return prestige.Template{
		ID: "catalog_reach", TitleSlug: "halo_infinite", Metric: "accuracy",
		WindowType: windowType, WindowValue: windowValue, EvalType: eval,
		Cadence: prestige.CadenceWeekly, ModeFilter: "universal",
		RadarAxes:    []string{"combat"},
		NormalTarget: 1, HeroicTarget: 2, LegendaryTarget: 3, MythicTarget: 4,
	}
}

// Bornes du contrat : 3 à 12 coups au but sur 20 ; la preuve est rangée et relue.
func TestGenerateProposals_Reach_Bornes(t *testing.T) {
	cases := []struct {
		hits int
		want bool
	}{{0, false}, {2, false}, {3, true}, {12, true}, {13, false}, {20, false}}
	for _, tc := range cases {
		out := generateWithReach(t, &fakeReach{hits: tc.hits}, reachTemplate(prestige.WindowLastNMatches, "10", prestige.EvalThreshold))
		if got := len(out) == 1; got != tc.want {
			t.Errorf("%d coups au but sur 20 : proposition émise = %v, attendu %v", tc.hits, got, tc.want)
			continue
		}
		if !tc.want {
			continue
		}
		r, ok := coachadvisor.ReachFromParams(out[0].ReasonParams)
		if !ok || r.Hits != tc.hits || r.Of != coachadvisor.ReachUnits {
			t.Errorf("preuve rangée = %+v (ok %v), attendu %d sur %d", r, ok, tc.hits, coachadvisor.ReachUnits)
		}
	}
}

// Fenêtre de matchs : l'unité est le match ; fenêtre en jours ou cumul : une tranche de durée égale.
func TestGenerateProposals_Reach_Unite(t *testing.T) {
	cases := []struct {
		name      string
		tpl       prestige.Template
		wantMatch bool
		wantDays  int
		wantCumul bool
	}{
		{"matchs", reachTemplate(prestige.WindowLastNMatches, "10", prestige.EvalThreshold), true, 0, false},
		{"session", reachTemplate(prestige.WindowSession, "3", prestige.EvalThreshold), true, 0, false},
		{"jours en moyenne", reachTemplate(prestige.WindowRollingDays, "14", prestige.EvalThreshold), false, 14, false},
		{"cumul sur 30 jours", reachTemplate(prestige.WindowRollingDays, "30", prestige.EvalCumulative), false, 30, true},
		{"cumul sans durée", reachTemplate(prestige.WindowDeadline, "", prestige.EvalCumulative), false, 7, true},
	}
	for _, tc := range cases {
		f := &fakeReach{hits: 5}
		if out := generateWithReach(t, f, tc.tpl); len(out) != 1 {
			t.Fatalf("%s : %d proposition(s), attendu 1", tc.name, len(out))
		}
		if (f.matchCall > 0) != tc.wantMatch || (f.sliceCall > 0) == tc.wantMatch {
			t.Errorf("%s : lectures par match=%d, par tranche=%d", tc.name, f.matchCall, f.sliceCall)
		}
		if !tc.wantMatch && (f.lastDays != tc.wantDays || f.lastCumul != tc.wantCumul) {
			t.Errorf("%s : tranche de %d j (cumul %v), attendu %d j (cumul %v)", tc.name, f.lastDays, f.lastCumul, tc.wantDays, tc.wantCumul)
		}
	}
}

// Une mesure impossible n'émet rien, et un service sans source de mesure refuse de générer.
func TestGenerateProposals_Reach_ErreurEtDependance(t *testing.T) {
	out := generateWithReach(t, &fakeReach{hits: 5, err: errors.New("lecture impossible")},
		reachTemplate(prestige.WindowLastNMatches, "10", prestige.EvalThreshold))
	if len(out) != 0 {
		t.Errorf("mesure en erreur : %d proposition(s), attendu 0", len(out))
	}

	_, _, _, deps := buildFullDeps(t)
	deps.Reach = nil
	_, err := coachadvisor.NewService(deps).GenerateProposals(context.Background(), coachadvisor.GenerateInput{
		UserID: "u1", TitleSlug: "halo_infinite", ProactiveEnabled: true,
	})
	if err == nil {
		t.Error("sans source de mesure : une erreur est attendue")
	}
}

func TestReachFromParams(t *testing.T) {
	if r, ok := coachadvisor.ReachFromParams(`{"reach_hits":4,"reach_of":20,"label_fr":"x"}`); !ok || r.Hits != 4 || r.Of != 20 {
		t.Errorf("preuve relue = %+v (ok %v)", r, ok)
	}
	for _, raw := range []string{`{"label_fr":"x"}`, `{"reach_hits":4}`, `pas du json`, ``} {
		if _, ok := coachadvisor.ReachFromParams(raw); ok {
			t.Errorf("%q : aucune preuve attendue", raw)
		}
	}
}
