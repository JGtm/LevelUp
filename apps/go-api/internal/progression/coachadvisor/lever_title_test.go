package coachadvisor

import (
	"strings"
	"testing"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/i18n"
)

func subSignal(t *testing.T, lever, measureKey string) Signal {
	t.Helper()
	got := SignalsFromProfileInput(ProfileInput{Levers: []LeverRef{
		{Component: lever, Gain: 3, Subs: []MeasureRef{{Key: measureKey, Dimension: "combat", Position: 20}}},
	}})
	if len(got) == 0 || len(got[0].Subs) != 1 {
		t.Fatalf("signaux = %+v, attendu un levier avec un sous-levier", got)
	}
	return got[0].Subs[0]
}

// L'objectif d'un sous-levier se mesure par la métrique du levier servi quand la mesure ne se mesure que par
// celle d'une autre composante : titre, motif et portée parlent alors de la même chose.
func TestSousLevier_ObjectifALaMetriqueDuLevierServi(t *testing.T) {
	cases := []struct{ lever, measure, metric, component string }{
		{"offensive_conversion", playerdims.MeasurePerfectKills, "offensive_conversion", "offensive_conversion"},
		{"win_factor", playerdims.MeasureAssists, "win_rate", "win_factor"},
		// Une mesure dont l'objectif est elle-même garde sa cible.
		{"offensive_conversion", playerdims.MeasureDamagePerKill, playerdims.MeasureDamagePerKill, ""},
		// Un levier sans métrique directe laisse la cible de la mesure.
		{"damage_efficiency", playerdims.MeasurePerfectKills, "kills_vs_expected", "kills_vs_expected"},
	}
	for _, c := range cases {
		s := subSignal(t, c.lever, c.measure)
		if s.Metric != c.metric || s.LUSRComponent != c.component {
			t.Errorf("levier %s, mesure %s : métrique %q composante %q, attendu %q / %q",
				c.lever, c.measure, s.Metric, s.LUSRComponent, c.metric, c.component)
		}
	}
}

// Le titre d'un défi synthétisé se recompose à la lecture : une chaîne rangée avec la clé brute de la métrique
// ne sort plus, ni en français ni en anglais.
func TestResolveProposalParams_TitreSynthetiseRecompose(t *testing.T) {
	stored := `{"metric":"assists_per_kill","window_type":"last_n_matches","window_value":"20",` +
		`"label_fr":"Améliore assists per kill sur les 20 derniers matchs","label_en":"Improve assists per kill over the last 20 matches"}`
	p := Proposal{Kind: ProposalKindChallenge, TemplateID: "syn_abc", ReasonParams: stored}
	for l, want := range map[i18n.Locale]string{
		i18n.LocaleFR: "Améliore Assistances par frag sur les 20 derniers matchs",
		i18n.LocaleEN: "Improve Assists per kill over the last 20 matches",
	} {
		out, err := ResolveProposalParams(p, l)
		if err != nil {
			t.Fatal(err)
		}
		if got := decodeReason(t, out)[ReasonParamLabel]; got != want {
			t.Errorf("langue %s : titre %v, attendu %q", l, got, want)
		}
	}
	// Un modèle du catalogue garde son libellé rangé.
	p.TemplateID = "halo_infinite.weekly.kda"
	out, _ := ResolveProposalParams(p, i18n.LocaleFR)
	if got := decodeReason(t, out)[ReasonParamLabel]; !strings.Contains(got.(string), "assists per kill") {
		t.Errorf("le libellé d'un modèle du catalogue ne se recompose pas : %v", got)
	}
}

func TestHumanMetric_LibellesExistantsReutilises(t *testing.T) {
	cases := map[string][2]string{
		"kills_vs_expected":  {"Frags par rapport à l'attendu", "Kills versus expected"},
		"deaths_vs_expected": {"Morts par rapport à l'attendu", "Deaths versus expected"},
		"assists_per_kill":   {"Assistances par frag", "Assists per kill"},
	}
	for m, want := range cases {
		if got := humanMetric(i18n.LocaleFR, m); got != want[0] {
			t.Errorf("%s fr = %q", m, got)
		}
		if got := humanMetric(i18n.LocaleEN, m); got != want[1] {
			t.Errorf("%s en = %q", m, got)
		}
	}
}

// Sous « Mesure et portée », une proposition née d'un sous-levier montre la métrique de l'objectif.
func TestObjectiveMeasure(t *testing.T) {
	p := Proposal{
		SourceMetric: "offensive_conversion",
		ReasonParams: `{"measure_key":"perfect_kills","lever_key":"offensive_conversion"}`,
	}
	key, label, ok := ObjectiveMeasure(p, i18n.LocaleFR)
	if !ok || key != "offensive_conversion" || label != "Conversion offensive" {
		t.Errorf("objectif = %q %q %v", key, label, ok)
	}
	p.SourceMetric = "perfect_kills"
	if _, _, ok := ObjectiveMeasure(p, i18n.LocaleFR); ok {
		t.Error("une mesure qui est son propre objectif se montre telle quelle")
	}
}
