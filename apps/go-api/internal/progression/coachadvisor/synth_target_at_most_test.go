package coachadvisor_test

import (
	"context"
	"math"
	"testing"

	"levelup/go-api/internal/prestige"
	"levelup/go-api/internal/progression/coachadvisor"
)

// Une cible fabriquée pour une mesure où moins est mieux descend : moyenne du joueur x inverse du ratio
// d'étirement (1,25 donne 0,8), et la preuve compte les unités passées SOUS cette cible.
// atMostSynthesizer synthétise une mesure « au plus » : les dégâts par frag, dans une fenêtre de 10 matchs.
func atMostSynthesizer(t *testing.T) *coachadvisor.Synthesizer {
	t.Helper()
	g, err := coachadvisor.LoadSynthesisGrammar(writeGrammar(t, `
[[allow]]
metric    = "damage_per_kill"
windows   = ["last_n_matches:10"]
eval_type = "threshold"
`))
	if err != nil {
		t.Fatalf("LoadSynthesisGrammar: %v", err)
	}
	return coachadvisor.NewSynthesizer(g, coachadvisor.DefaultSynthesisConfig())
}

func TestSynthesized_AuPlus_LaCibleDescendEtLaPreuveCompteSousLaCible(t *testing.T) {
	_, _, pw, deps := buildFullDeps(t)
	// 8 unités à 200, 12 à 300 : moyenne 260, cible héroïque 260 x 0,8 = 208, huit unités sous la cible.
	values := make([]float64, 0, coachadvisor.ReachUnits)
	for i := 0; i < coachadvisor.ReachUnits; i++ {
		if i < 8 {
			values = append(values, 200)
		} else {
			values = append(values, 300)
		}
	}
	deps.Reach = constReach{values: values}
	deps.Synthesizer = atMostSynthesizer(t)
	svc := coachadvisor.NewService(deps)
	out, err := svc.GenerateProposals(context.Background(), coachadvisor.GenerateInput{
		UserID: "u1", TitleSlug: "halo_infinite", ProactiveEnabled: true,
		Signals: []coachadvisor.Signal{
			{Kind: coachadvisor.SignalLOWESSSoftNegative, Metric: "damage_per_kill", RadarAxis: "shooting", Strength: 0.75},
		},
	})
	if err != nil || len(out) != 1 || out[0].Origin != coachadvisor.OriginSynthesized {
		t.Fatalf("proposition synthétisée attendue, got %+v (err %v)", out, err)
	}
	if _, err := svc.AcceptProposal(context.Background(), out[0].ID); err != nil {
		t.Fatalf("AcceptProposal: %v", err)
	}
	want := 260 / coachadvisor.DefaultSynthesisConfig().StretchFactors[1]
	if got := pw.createdChallenges[0].Target; math.Abs(got-want) > 1e-9 || got >= 260 {
		t.Errorf("cible de l'objectif = %v, attendu %v (sous la moyenne 260)", got, want)
	}
	if r, ok := coachadvisor.ReachFromParams(out[0].ReasonParams); !ok || r.Hits != 8 {
		t.Errorf("preuve = %+v (%v), attendu 8 coups au but sous la cible", r, ok)
	}
}

// Un joueur dont aucune unité ne passe sous la cible fabriquée (0 coup au but sur 20) n'a pas de preuve que
// la cible est à sa portée : aucune proposition.
func TestSynthesized_AuPlus_TropDurPasDeProposition(t *testing.T) {
	_, _, _, deps := buildFullDeps(t)
	deps.Reach = constReach{values: []float64{250}} // moyenne 250, cible 200 : aucune unité à 200 ou moins
	deps.Synthesizer = atMostSynthesizer(t)
	svc := coachadvisor.NewService(deps)
	out, err := svc.GenerateProposals(context.Background(), coachadvisor.GenerateInput{
		UserID: "u1", TitleSlug: "halo_infinite", ProactiveEnabled: true,
		Signals: []coachadvisor.Signal{
			{Kind: coachadvisor.SignalLOWESSSoftNegative, Metric: "damage_per_kill", RadarAxis: "shooting", Strength: 0.75},
		},
	})
	if err != nil || len(out) != 0 {
		t.Fatalf("aucune proposition attendue (0 coup au but sur 20), got %+v (err %v)", out, err)
	}
}

// Le plancher d'une mesure « au plus » est le pendant du plafond : une part ne descend pas sous un point de
// pourcentage, une distance sous un demi-mètre ; une mesure « au moins » n'en a pas.
func TestMetricFloor(t *testing.T) {
	cases := map[string]float64{
		"isolated_death_share": 0.01, "teammate_distance": 0.5, "damage_per_kill": 0, "mvp_share": 0, "kills": 0,
	}
	for metric, want := range cases {
		if got := prestige.MetricFloor(metric); got != want {
			t.Errorf("MetricFloor(%q) = %v, attendu %v", metric, got, want)
		}
	}
}
