package coachadvisor_test

import (
	"context"
	"strings"
	"testing"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/progression/coachadvisor"
)

func f64(v float64) *float64 { return &v }

func weakAccuracy() coachadvisor.MeasureRef {
	return coachadvisor.MeasureRef{
		Key: playerdims.MeasureAccuracy, Dimension: "shooting", Unit: "fraction",
		Value: 0.42, Reference: f64(0.47), Position: 18, Kind: coachadvisor.MeasureKindLevel,
	}
}

func weakLifeDuration() coachadvisor.MeasureRef {
	return coachadvisor.MeasureRef{
		Key: playerdims.MeasureLifeDuration, Dimension: "survival", Unit: "seconds",
		Value: 31, Reference: f64(36), Position: 30, Kind: coachadvisor.MeasureKindTrend,
	}
}

func TestSignalsFromProfile_UneMesureDevientUnSignalSansAxeDeRadar(t *testing.T) {
	got := coachadvisor.SignalsFromProfile([]coachadvisor.MeasureRef{weakAccuracy()})
	if len(got) != 1 {
		t.Fatalf("signaux: got %d, want 1", len(got))
	}
	s := got[0]
	if s.Kind != coachadvisor.SignalProfileToImprove {
		t.Errorf("Kind: got %q", s.Kind)
	}
	if s.LUSRComponent != "accuracy_delta" || s.Metric != "accuracy" {
		t.Errorf("cible: got %q / %q", s.LUSRComponent, s.Metric)
	}
	if s.RadarAxis != "shooting" {
		t.Errorf("la portée est la dimension du profil, got %q", s.RadarAxis)
	}
	if s.Measure == nil || s.Measure.Key != playerdims.MeasureAccuracy {
		t.Errorf("la mesure doit accompagner le signal: %+v", s.Measure)
	}
	// Position 18 : (50-18)/50.
	if want := 0.64; s.Strength < want-1e-9 || s.Strength > want+1e-9 {
		t.Errorf("Strength: got %v, want %v", s.Strength, want)
	}
}

func TestSignalsFromProfile_LePlusEloigneDeLaMedianeVientEnPremier(t *testing.T) {
	got := coachadvisor.SignalsFromProfile([]coachadvisor.MeasureRef{weakLifeDuration(), weakAccuracy()})
	if len(got) != 2 || got[0].Measure.Key != playerdims.MeasureAccuracy {
		t.Fatalf("ordre: %+v", got)
	}
}

func TestSignalsFromProfile_DeuxMesuresDeLaMemeCibleDonnentUnSignal(t *testing.T) {
	a := weakLifeDuration()
	b := coachadvisor.MeasureRef{Key: playerdims.MeasureShieldRecharges, Dimension: "survival", Unit: "count",
		Value: 1, Position: 10, Kind: coachadvisor.MeasureKindLevel}
	got := coachadvisor.SignalsFromProfile([]coachadvisor.MeasureRef{a, b})
	if len(got) != 1 || got[0].Measure.Key != playerdims.MeasureShieldRecharges {
		t.Fatalf("attendu un seul signal, le plus fort: %+v", got)
	}
}

func TestSignalsFromProfile_MesureSansObjectifMesurableIgnoree(t *testing.T) {
	m := coachadvisor.MeasureRef{Key: playerdims.MeasureIsolatedKillShare, Dimension: "teamplay", Position: 5}
	if got := coachadvisor.SignalsFromProfile([]coachadvisor.MeasureRef{m}); len(got) != 0 {
		t.Fatalf("aucune proposition possible: %+v", got)
	}
}

// Toute mesure classée du catalogue a un objectif, sauf celles de cette liste fermée : ajouter une mesure
// oblige à trancher. Les mesures où moins est mieux (distance au coéquipier, dégâts par frag) ont leur modèle
// « au plus » : l'évaluateur, la preuve d'atteignabilité et la cible fabriquée suivent le sens de la mesure.
func TestProfileMeasureSupported_ListeFermee(t *testing.T) {
	sansObjectif := map[string]bool{
		// Mesures soumises au garde-fou de validité (playerdims/validity.go) : sans modèle tant qu'elles ne
		// sont pas gardées.
		playerdims.MeasureOutnumberedDeathShare: true,
		playerdims.MeasureLostDuelShield:        true,
		playerdims.MeasureIsolatedKillShare:     true,
	}
	for _, d := range playerdims.Catalog() {
		if d.Style {
			continue
		}
		if got, want := coachadvisor.ProfileMeasureSupported(d.Key), !sansObjectif[d.Key]; got != want {
			t.Errorf("mesure %q : supportée=%v, attendu %v", d.Key, got, want)
		}
	}
}

func generateFromProfile(t *testing.T, measures ...coachadvisor.MeasureRef) []coachadvisor.Proposal {
	t.Helper()
	_, tplRepo, _, deps := buildFullDeps(t)
	catalogWithAccuracy(tplRepo)
	out, err := coachadvisor.NewService(deps).GenerateProposals(context.Background(), coachadvisor.GenerateInput{
		UserID: "u1", TitleSlug: "halo_infinite", ProactiveEnabled: true,
		Signals: coachadvisor.SignalsFromProfile(measures),
	})
	if err != nil {
		t.Fatalf("GenerateProposals: %v", err)
	}
	return out
}

// Le coach choisit son modèle d'après la mesure à travailler : le modèle de précision porte la composante
// `accuracy_delta`, l'axe `combat` de l'ancien radar ne sert à rien ici (le signal porte `shooting`).
func TestGenerate_LeCoachChoisitSelonToImprove(t *testing.T) {
	out := generateFromProfile(t, weakAccuracy())
	if len(out) != 1 {
		t.Fatalf("propositions: got %d, want 1", len(out))
	}
	p := out[0]
	if p.TemplateID != "catalog_accuracy" || p.Origin != coachadvisor.OriginCatalog {
		t.Errorf("modèle: got %q (%s)", p.TemplateID, p.Origin)
	}
	if p.SourceSignal != coachadvisor.SignalProfileToImprove || p.RadarAxis != "shooting" {
		t.Errorf("signal: %q axe %q", p.SourceSignal, p.RadarAxis)
	}
	if r, ok := coachadvisor.ReachFromParams(p.ReasonParams); !ok || r.Hits != 6 {
		t.Errorf("la preuve d'atteignabilité reste servie: %+v %v", r, ok)
	}
}

func TestGenerate_AucunArcPourLesMesuresDuProfil(t *testing.T) {
	a := weakAccuracy()
	b := weakAccuracy()
	b.Key = playerdims.MeasurePerfectKills // même dimension, forte
	b.Position = 5
	out := generateFromProfile(t, a, b)
	for _, p := range out {
		if p.Kind == coachadvisor.ProposalKindArc {
			t.Fatalf("un arc a été composé à partir de mesures du profil: %+v", p)
		}
	}
}

func TestWhy_CiteLaMesureEtSaReference(t *testing.T) {
	out := generateFromProfile(t, weakAccuracy())
	if len(out) != 1 {
		t.Fatalf("propositions: %d", len(out))
	}
	fr := coachadvisor.Why(out[0], i18n.Locale("fr"))
	for _, want := range []string{"Précision", "42 %", "47 %", "18"} {
		if !strings.Contains(fr, want) {
			t.Errorf("why fr %q ne contient pas %q", fr, want)
		}
	}
	en := coachadvisor.Why(out[0], i18n.Locale("en"))
	for _, want := range []string{"Accuracy", "42%", "47%", "18"} {
		if !strings.Contains(en, want) {
			t.Errorf("why en %q ne contient pas %q", en, want)
		}
	}
	if strings.Contains(en, "Précision") {
		t.Errorf("why en reste en français: %q", en)
	}
}

func TestWhy_ValeurDecimaleSelonLaLangue(t *testing.T) {
	p := coachadvisor.Proposal{ReasonParams: `{"measure_key":"assists","measure_unit":"count","measure_value":4.1,"measure_reference":5.6,"measure_position":22,"measure_kind":"level"}`}
	if fr := coachadvisor.Why(p, i18n.Locale("fr")); !strings.Contains(fr, "4,1 par match") || !strings.Contains(fr, "5,6 par match") {
		t.Errorf("fr: %q", fr)
	}
	if en := coachadvisor.Why(p, i18n.Locale("en")); !strings.Contains(en, "4.1 per match") {
		t.Errorf("en: %q", en)
	}
}

func TestWhy_SansReferenceEtEnBaisse(t *testing.T) {
	p := coachadvisor.Proposal{ReasonParams: `{"measure_key":"life_duration","measure_unit":"seconds","measure_value":31,"measure_position":30,"measure_kind":"trend"}`}
	fr := coachadvisor.Why(p, i18n.Locale("fr"))
	if !strings.Contains(fr, "baisse") || !strings.Contains(fr, "31 s") || strings.Contains(fr, "contre") {
		t.Errorf("fr: %q", fr)
	}
}

func TestWhy_SignalSansMesure(t *testing.T) {
	p := coachadvisor.Proposal{SourceSignal: coachadvisor.SignalRecordApproach, ReasonParams: `{}`}
	if got := coachadvisor.Why(p, i18n.Locale("fr")); !strings.Contains(got, "record") {
		t.Errorf("why du signal: %q", got)
	}
	if got := coachadvisor.Why(coachadvisor.Proposal{SourceSignal: "inconnu", ReasonParams: `{}`}, i18n.Locale("fr")); got != "" {
		t.Errorf("signal inconnu: %q", got)
	}
}

func TestMeasureFromParams_AllerRetour(t *testing.T) {
	out := generateFromProfile(t, weakAccuracy())
	m, ok := coachadvisor.MeasureFromParams(out[0].ReasonParams)
	if !ok || m.Key != playerdims.MeasureAccuracy || m.Reference == nil || *m.Reference != 0.47 || m.Kind != coachadvisor.MeasureKindLevel {
		t.Fatalf("relecture: %+v %v", m, ok)
	}
	if _, ok := coachadvisor.MeasureFromParams(`{"label":"x"}`); ok {
		t.Error("une proposition sans mesure ne doit pas en rendre")
	}
}
