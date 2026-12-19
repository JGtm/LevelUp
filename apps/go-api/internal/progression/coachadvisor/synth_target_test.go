package coachadvisor_test

import (
	"context"
	"math"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/prestige"
	"levelup/go-api/internal/progression/coachadvisor"
)

// constReach rend, à chaque unité, la valeur de `values` (répétée) : un joueur dont la précision vaut
// 0,40 sur 14 unités et 0,60 sur 6, soit 0,46 en moyenne.
type constReach struct{ values []float64 }

// shareReach rend 20 unités dont `hits` valent 0,9 et les autres 0,1 : des valeurs dans l'échelle d'une
// part, que le plafond de la métrique ne rabat pas (une valeur de 1e9 n'est pas une précision).
func shareReach(hits int) constReach {
	vals := make([]float64, coachadvisor.ReachUnits)
	for i := range vals {
		vals[i] = 0.1
		if i < hits {
			vals[i] = 0.9
		}
	}
	return constReach{values: vals}
}

func (c constReach) at(n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = c.values[i%len(c.values)]
	}
	return out
}

func (c constReach) RecentMatches(_ context.Context, _, _ string, window int) ([]prestige.MatchData, error) {
	vals := c.at(window)
	out := make([]prestige.MatchData, len(vals))
	for i, v := range vals {
		out[i] = prestige.MatchData{MetricValue: v}
	}
	return out, nil
}

func (c constReach) SliceValues(_ context.Context, _, _ string, _ bool, _, slices int, _ time.Time) ([]float64, error) {
	return c.at(slices), nil
}

// Un modèle fabriqué par le coach porte des ratios d'étirement ; l'objectif créé à l'acceptation doit
// porter une valeur dans l'unité de la métrique (moyenne du joueur x ratio), la même que celle que la
// preuve d'atteignabilité a jugée.
func TestSynthesized_LaCibleDeLObjectifEstUneValeurDansLUniteDeLaMetrique(t *testing.T) {
	_, _, pw, deps := buildFullDeps(t)

	deps.Reach = constReach{values: []float64{0.40, 0.40, 0.60}}
	svc := coachadvisor.NewService(deps)
	out, err := svc.GenerateProposals(context.Background(), coachadvisor.GenerateInput{
		UserID: "u1", TitleSlug: "halo_infinite", ProactiveEnabled: true,
		Signals: []coachadvisor.Signal{
			{Kind: coachadvisor.SignalLOWESSSoftNegative, Metric: "accuracy", LUSRComponent: "accuracy_delta", RadarAxis: "combat", Strength: 0.75},
		},
	})
	if err != nil || len(out) != 1 || out[0].Origin != coachadvisor.OriginSynthesized {
		t.Fatalf("proposition synthétisée attendue, got %+v (err %v)", out, err)
	}
	if _, err := svc.AcceptProposal(context.Background(), out[0].ID); err != nil {
		t.Fatalf("AcceptProposal: %v", err)
	}
	if len(pw.createdChallenges) != 1 {
		t.Fatalf("objectifs créés: %d, attendu 1", len(pw.createdChallenges))
	}
	var sum float64
	vals := constReach{values: []float64{0.40, 0.40, 0.60}}.at(coachadvisor.ReachUnits)
	for _, v := range vals {
		sum += v
	}
	want := sum / float64(len(vals)) * coachadvisor.DefaultSynthesisConfig().StretchFactors[1]
	if got := pw.createdChallenges[0].Target; math.Abs(got-want) > 1e-9 {
		t.Errorf("cible de l'objectif = %v, attendu %v (moyenne du joueur x ratio) ; 1,25 serait le ratio pris pour une valeur", got, want)
	}
	// La preuve rangée juge cette même valeur : valeurs >= cible sur les 20 unités.
	hits := 0
	for _, v := range vals {
		if v >= want {
			hits++
		}
	}
	if r, ok := coachadvisor.ReachFromParams(out[0].ReasonParams); !ok || r.Hits != hits {
		t.Errorf("preuve = %+v (%v), attendu %d coups au but sur la cible %v", r, ok, hits, want)
	}
}

type fakeTelemetry struct{ events []prestige.PrestigeTelemetry }

func (f *fakeTelemetry) Emit(_ context.Context, ev prestige.PrestigeTelemetry) error {
	f.events = append(f.events, ev)
	return nil
}

// Chaque candidate jugée par la règle d'atteignabilité laisse une ligne de télémétrie (INSERT seul) :
// retenue, trop dure ou trop facile.
func TestReachFilter_EnregistreChaqueJugement(t *testing.T) {
	cases := []struct {
		name   string
		values []float64
		want   string
	}{
		{"retenue", []float64{0.40, 0.40, 0.60}, domain.CoachReachKept},
		{"trop dure", []float64{0.40}, domain.CoachReachTooHard},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, _, _, deps := buildFullDeps(t)
			tel := &fakeTelemetry{}
			deps.Telemetry = tel
			deps.Reach = constReach{values: c.values}
			svc := coachadvisor.NewService(deps)
			_, err := svc.GenerateProposals(context.Background(), coachadvisor.GenerateInput{
				UserID: "u1", TitleSlug: "halo_infinite", ProactiveEnabled: true,
				Signals: []coachadvisor.Signal{
					{Kind: coachadvisor.SignalLOWESSSoftNegative, Metric: "accuracy", LUSRComponent: "accuracy_delta", RadarAxis: "combat", Strength: 0.75},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, ev := range tel.events {
				if ev.EventType == c.want {
					found = true
				}
				if ev.UserID != "u1" || ev.ID == "" {
					t.Errorf("événement mal formé: %+v", ev)
				}
			}
			if !found {
				t.Errorf("aucun événement %q parmi %+v", c.want, tel.events)
			}
		})
	}
}

func accuracySignal() coachadvisor.Signal {
	return coachadvisor.Signal{Kind: coachadvisor.SignalLOWESSSoftNegative, Metric: "accuracy", LUSRComponent: "accuracy_delta", RadarAxis: "combat", Strength: 0.75}
}

// Une part ne dépasse jamais son maximum : moyenne 0,87 x 1,25 = 1,09 pour une précision (maximum 1) ;
// la cible de l'objectif et celle que la preuve a jugée valent le maximum.
func TestSynthesized_LaCibleDUnePartNeDepassePasLeMaximumDeLEchelle(t *testing.T) {
	_, _, pw, deps := buildFullDeps(t)
	deps.Reach = constReach{values: []float64{1.0, 0.8, 0.8}}
	svc := coachadvisor.NewService(deps)
	out, err := svc.GenerateProposals(context.Background(), coachadvisor.GenerateInput{
		UserID: "u1", TitleSlug: "halo_infinite", ProactiveEnabled: true,
		Signals: []coachadvisor.Signal{accuracySignal()},
	})
	if err != nil || len(out) != 1 {
		t.Fatalf("une proposition attendue, got %+v (err %v)", out, err)
	}
	if _, err := svc.AcceptProposal(context.Background(), out[0].ID); err != nil {
		t.Fatalf("AcceptProposal: %v", err)
	}
	if got := pw.createdChallenges[0].Target; got != 1.0 {
		t.Errorf("cible de l'objectif = %v, attendu 1 (maximum d'une précision)", got)
	}
	vals := constReach{values: []float64{1.0, 0.8, 0.8}}.at(coachadvisor.ReachUnits)
	hits := 0
	for _, v := range vals {
		if v >= 1.0 {
			hits++
		}
	}
	if r, ok := coachadvisor.ReachFromParams(out[0].ReasonParams); !ok || r.Hits != hits {
		t.Errorf("preuve = %+v (%v), attendu %d coups au but sur la cible 1", r, ok, hits)
	}
}

// Un joueur déjà au maximum n'a plus d'effort à fournir : la cible bornée n'est pas au-dessus de sa
// moyenne, aucune proposition n'est émise.
func TestSynthesized_UneCibleBorneeQuiNEstPlusUnEffortNEstPasEmise(t *testing.T) {
	_, _, _, deps := buildFullDeps(t)
	deps.Reach = constReach{values: []float64{1.0}}
	svc := coachadvisor.NewService(deps)
	out, err := svc.GenerateProposals(context.Background(), coachadvisor.GenerateInput{
		UserID: "u1", TitleSlug: "halo_infinite", ProactiveEnabled: true,
		Signals: []coachadvisor.Signal{accuracySignal()},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 0 {
		t.Errorf("aucune proposition attendue quand la cible bornée n'excède pas la moyenne, got %+v", out)
	}
}
