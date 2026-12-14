package coachadvisor_test

import (
	"context"
	"strings"
	"testing"

	"levelup/go-api/internal/prestige"
	"levelup/go-api/internal/progression/coachadvisor"
	"levelup/go-api/internal/sync/skill"
)

func TestSignalsFromProfileInput_LesLeviersPrecedentEtLeSansMetriqueEstEcarte(t *testing.T) {
	got := coachadvisor.SignalsFromProfileInput(coachadvisor.ProfileInput{Levers: []coachadvisor.LeverRef{
		{Component: "damage_efficiency", Gain: 5},
		{Component: "kills_vs_expected", Gain: 4},
		{Component: "accuracy_delta", Gain: 2},
	}, Measures: []coachadvisor.MeasureRef{weakAccuracy()}})
	if len(got) != 2 {
		t.Fatalf("signaux = %+v, attendu 2 : la précision du profil double le levier de précision", got)
	}
	if got[0].Kind != coachadvisor.SignalNoteLever || got[0].LUSRComponent != "kills_vs_expected" || got[0].Metric != "kills_vs_expected" {
		t.Errorf("premier signal = %+v", got[0])
	}
	if got[1].Kind != coachadvisor.SignalNoteLever || got[1].LUSRComponent != "accuracy_delta" || got[1].Metric != "accuracy" {
		t.Errorf("deuxième signal = %+v", got[1])
	}
	if got[0].Strength < 0.6 {
		t.Errorf("la force du levier doit atteindre le plancher de synthèse : %v", got[0].Strength)
	}
}

// Seules les composantes de la note ont une entrée, et chaque entrée est une vraie composante.
func TestLeviers_CleDeLaTableEstUneComposanteDeLaNote(t *testing.T) {
	for name := range skill.CompositeWeights {
		sigs := coachadvisor.SignalsFromProfileInput(coachadvisor.ProfileInput{Levers: []coachadvisor.LeverRef{{Component: name}}})
		if len(sigs) > 1 {
			t.Errorf("%s : %d signaux", name, len(sigs))
		}
	}
	if got := coachadvisor.SignalsFromProfileInput(coachadvisor.ProfileInput{Levers: []coachadvisor.LeverRef{{Component: "kpm"}}}); len(got) != 0 {
		t.Errorf("une clé hors de la note n'a pas de métrique d'objectif : %+v", got)
	}
}

// Un profil équilibré (aucune mesure sous les seuils, donc aucune mesure à travailler) mais avec une note
// fiable : le levier de la note donne au moins une proposition, cible atteignable.
func TestGenerate_ProfilEquilibreProposeLeLevierDeLaNote(t *testing.T) {
	_, tplRepo, _, deps := buildFullDeps(t)
	catalogWithAccuracy(tplRepo)
	tplRepo.templates["catalog_kve"] = prestige.Template{
		ID: "catalog_kve", TitleSlug: "halo_infinite", Metric: "kills_vs_expected", WindowType: "rolling_days",
		WindowValue: "14", Cadence: "weekly", EvalType: "threshold", ModeFilter: "universal",
		NormalTarget: 1.0, HeroicTarget: 1.1, LegendaryTarget: 1.2, MythicTarget: 1.3,
		LUSRComponents: []string{"kills_vs_expected"}, Source: "catalog",
	}
	out, err := coachadvisor.NewService(deps).GenerateProposals(context.Background(), coachadvisor.GenerateInput{
		UserID: "u1", TitleSlug: "halo_infinite", ProactiveEnabled: true,
		Signals: coachadvisor.SignalsFromProfileInput(coachadvisor.ProfileInput{
			Levers: []coachadvisor.LeverRef{{Component: "medal_exploit", Gain: 3}, {Component: "kills_vs_expected", Gain: 2}},
			// Mesure entre les deux seuils : le profil n'en classe aucune à travailler.
			Measures: nil,
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || out[0].TemplateID != "catalog_kve" || out[0].SourceSignal != coachadvisor.SignalNoteLever {
		t.Fatalf("propositions = %+v, attendu le modèle des frags attendus sur le levier de la note", out)
	}
	if r, ok := coachadvisor.ReachFromParams(out[0].ReasonParams); !ok || r.Hits != 6 {
		t.Errorf("la preuve d'atteignabilité reste servie : %+v %v", r, ok)
	}
	if why := coachadvisor.Why(out[0], "fr"); why == "" {
		t.Error("le motif d'un levier de la note doit se dire")
	}
}

func levelTemplate(id, metric string, components ...string) prestige.Template {
	return prestige.Template{
		ID: id, TitleSlug: "halo_infinite", Metric: metric, WindowType: "rolling_days",
		WindowValue: "14", Cadence: "weekly", EvalType: "threshold", ModeFilter: "universal",
		NormalTarget: 1.0, HeroicTarget: 1.1, LegendaryTarget: 1.2, MythicTarget: 1.3,
		LUSRComponents: components, Source: "catalog",
	}
}

// axisTemplate : un modèle de mesure du profil, trouvé par sa métrique et par la dimension de la mesure.
func axisTemplate(id, metric, axis string) prestige.Template {
	t := levelTemplate(id, metric)
	t.RadarAxes = []string{axis}
	return t
}

func weakDamagePerKill() coachadvisor.MeasureRef {
	return coachadvisor.MeasureRef{
		Key: "damage_per_kill", Dimension: "shooting", Unit: "damage",
		Value: 210, Reference: f64(180), Position: 20, Kind: coachadvisor.MeasureKindLevel,
	}
}

func generateForLevers(t *testing.T, tpls []prestige.Template, levers []coachadvisor.LeverRef) []coachadvisor.Proposal {
	t.Helper()
	_, tplRepo, _, deps := buildFullDeps(t)
	for _, tpl := range tpls {
		tplRepo.templates[tpl.ID] = tpl
	}
	out, err := coachadvisor.NewService(deps).GenerateProposals(context.Background(), coachadvisor.GenerateInput{
		UserID: "u1", TitleSlug: "halo_infinite", ProactiveEnabled: true,
		Signals: coachadvisor.SignalsFromProfileInput(coachadvisor.ProfileInput{Levers: levers}),
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// (a) Un levier dont un sous-levier a un objectif atteignable : la proposition porte sur le sous-levier, pas
// sur le levier, et son motif cite le levier servi.
func TestGenerate_LeSousLevierPasseAvantLeLevier(t *testing.T) {
	out := generateForLevers(t,
		[]prestige.Template{
			levelTemplate("catalog_oc", "offensive_conversion", "offensive_conversion"),
			axisTemplate("catalog_dpk", "damage_per_kill", "shooting"),
		},
		[]coachadvisor.LeverRef{{Component: "offensive_conversion", Gain: 4, Subs: []coachadvisor.MeasureRef{weakDamagePerKill()}}})
	if len(out) != 1 || out[0].TemplateID != "catalog_dpk" {
		t.Fatalf("propositions = %+v, attendu une seule, sur le sous-levier (dégâts par frag)", out)
	}
	if m, ok := coachadvisor.MeasureFromParams(out[0].ReasonParams); !ok || m.Key != "damage_per_kill" {
		t.Errorf("la mesure du sous-levier est rangée avec la proposition : %+v %v", m, ok)
	}
	if out[0].SourceSignal != coachadvisor.SignalNoteLever {
		t.Errorf("signal source = %s", out[0].SourceSignal)
	}
	fr, en := coachadvisor.Why(out[0], "fr"), coachadvisor.Why(out[0], "en")
	if !strings.Contains(fr, "Conversion offensive") || !strings.Contains(en, "Offensive conversion") {
		t.Errorf("le motif cite le levier servi : fr=%q en=%q", fr, en)
	}
	if !strings.Contains(fr, "Dégâts") && !strings.Contains(fr, "dégâts") {
		t.Errorf("le motif garde la mesure : %q", fr)
	}
}

// (b) Aucun sous-levier ne donne d'objectif atteignable : retombée sur le levier lui-même.
func TestGenerate_SansSousLevierAtteignableLeLevierRepond(t *testing.T) {
	out := generateForLevers(t,
		[]prestige.Template{levelTemplate("catalog_oc", "offensive_conversion", "offensive_conversion")},
		[]coachadvisor.LeverRef{{Component: "offensive_conversion", Gain: 4, Subs: []coachadvisor.MeasureRef{weakDamagePerKill()}}})
	if len(out) != 1 || out[0].TemplateID != "catalog_oc" {
		t.Fatalf("propositions = %+v, attendu le levier (conversion offensive)", out)
	}
	if _, ok := coachadvisor.MeasureFromParams(out[0].ReasonParams); ok {
		t.Error("la proposition du levier ne porte pas de mesure")
	}
}

// (c) Un levier sans entrée dans la table des métriques et sans sous-levier est laissé de côté : le levier
// suivant répond.
func TestGenerate_LevierSansMetriqueNiSousLevierSeSaute(t *testing.T) {
	out := generateForLevers(t,
		[]prestige.Template{levelTemplate("catalog_kve", "kills_vs_expected", "kills_vs_expected")},
		[]coachadvisor.LeverRef{{Component: "damage_efficiency", Gain: 5, Subs: nil}, {Component: "kills_vs_expected", Gain: 3}})
	if len(out) != 1 || out[0].TemplateID != "catalog_kve" {
		t.Fatalf("propositions = %+v, attendu le levier suivant", out)
	}
}

// Un levier sans métrique directe mais dont un sous-levier est atteignable répond par ce sous-levier ; sans
// sous-levier atteignable il ne donne rien (pas de retombée sur une métrique qu'il n'a pas).
func TestGenerate_LevierSansMetriqueRepondParSonSousLevier(t *testing.T) {
	levers := []coachadvisor.LeverRef{{Component: "damage_efficiency", Gain: 5, Subs: []coachadvisor.MeasureRef{weakDamagePerKill()}}}
	out := generateForLevers(t, []prestige.Template{axisTemplate("catalog_dpk", "damage_per_kill", "shooting")}, levers)
	if len(out) != 1 || out[0].TemplateID != "catalog_dpk" {
		t.Fatalf("propositions = %+v, attendu le sous-levier", out)
	}
	if out := generateForLevers(t, nil, levers); len(out) != 0 {
		t.Fatalf("propositions = %+v, attendu aucune", out)
	}
}

// Un sous-levier que le coach ne sait pas mesurer est laissé de côté.
func TestSignalsFromProfileInput_SousLevierSansObjectifMesurable(t *testing.T) {
	got := coachadvisor.SignalsFromProfileInput(coachadvisor.ProfileInput{Levers: []coachadvisor.LeverRef{
		{Component: "damage_efficiency", Subs: []coachadvisor.MeasureRef{{Key: "outnumbered_death_share", Position: 10}}},
	}})
	if len(got) != 0 {
		t.Fatalf("signaux = %+v, attendu aucun", got)
	}
}
