package wire

import (
	"context"
	"errors"
	"testing"
	"time"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/progression/coach"
	"levelup/go-api/internal/progression/coachadvisor"
)

func ptr(v float64) *float64 { return &v }

func profileWithWeakAccuracy() *domain.AscensionProfile {
	return &domain.AscensionProfile{
		EnoughData: true,
		Dimensions: []domain.AscensionDimension{{
			Key: "shooting",
			Measures: []domain.AscensionMeasure{
				{Key: playerdims.MeasureAccuracy, Unit: "fraction", Position: ptr(18)},
				{Key: playerdims.MeasurePerfectKills, Unit: "count", Position: ptr(60)},
			},
		}},
		ToImprove: []domain.AscensionHighlight{
			{MeasureKey: playerdims.MeasureAccuracy, Value: 0.42, Reference: ptr(0.47), Kind: "level"},
			{MeasureKey: "inconnue", Value: 1, Kind: "level"},
		},
	}
}

func TestMeasuresToImprove_JointLaMesureAuPointATravailler(t *testing.T) {
	got := measuresToImprove(profileWithWeakAccuracy())
	if len(got) != 1 {
		t.Fatalf("mesures: got %d, want 1 (le point sans mesure est écarté)", len(got))
	}
	m := got[0]
	if m.Key != playerdims.MeasureAccuracy || m.Dimension != "shooting" || m.Unit != "fraction" ||
		m.Position != 18 || m.Value != 0.42 || m.Reference == nil || *m.Reference != 0.47 || m.Kind != "level" {
		t.Errorf("mesure: %+v", m)
	}
}

func TestMeasuresToImprove_ProfilEnConstructionOuVide(t *testing.T) {
	if got := measuresToImprove(nil); got != nil {
		t.Errorf("nil: %v", got)
	}
	if got := measuresToImprove(&domain.AscensionProfile{EnoughData: false}); got != nil {
		t.Errorf("en construction: %v", got)
	}
}

type fakeProfileReader struct {
	prof *domain.AscensionProfile
	err  error
	slug string
	win  string
}

func (f *fakeProfileReader) Profile(_ context.Context, slug, window string, _ time.Time) (*domain.AscensionProfile, error) {
	f.slug, f.win = slug, window
	return f.prof, f.err
}

func (f *fakeProfileReader) ProfileInScope(ctx context.Context, slug, window, _ string, now time.Time) (*domain.AscensionProfile, error) {
	return f.Profile(ctx, slug, window, now)
}

func TestToImproveSource_LitLeProfilDuJoueurSur90Jours(t *testing.T) {
	r := &fakeProfileReader{prof: profileWithWeakAccuracy()}
	got := newToImproveSource(r, "jgtm")(context.Background(), time.Now())
	if len(got.Measures) != 1 || r.slug != "jgtm" || r.win != "90d" {
		t.Fatalf("got %v, slug %q, window %q", got, r.slug, r.win)
	}
}

func TestToImproveSource_ErreurDeLecture(t *testing.T) {
	r := &fakeProfileReader{err: errors.New("base occupée")}
	if got := newToImproveSource(r, "jgtm")(context.Background(), time.Now()); len(got.Measures) != 0 || len(got.Levers) != 0 {
		t.Fatalf("une lecture en échec ne donne aucune mesure: %v", got)
	}
}

// fakeAdvisor note les signaux reçus.
type fakeAdvisor struct {
	coachadvisor.Service
	in coachadvisor.GenerateInput
}

func (f *fakeAdvisor) GenerateProposals(_ context.Context, in coachadvisor.GenerateInput) ([]coachadvisor.Proposal, error) {
	f.in = in
	return []coachadvisor.Proposal{{ID: "p1"}}, nil
}

func TestGenerateCoachAdvisorProposals_LeProfilChoisitLesPropositions(t *testing.T) {
	adv := &fakeAdvisor{}
	reader := &fakeProfileReader{prof: profileWithWeakAccuracy()}
	deps := ProgressionDeps{CoachAdvisor: adv, CoachProactiveMode: true, ToImprove: newToImproveSource(reader, "jgtm")}
	alerts := []coach.Alert{{Type: coach.AlertTypeRecordNearMiss, Params: map[string]any{"metric": "kda", "target": 10.0, "value": 9.8}}}
	n := generateCoachAdvisorProposals(context.Background(), deps, "xuid", "halo_infinite", time.Now(), alerts)
	if n != 1 {
		t.Fatalf("propositions: %d", n)
	}
	if len(adv.in.Signals) != 2 {
		t.Fatalf("signaux: got %d, want 2 (mesure du profil + alerte)", len(adv.in.Signals))
	}
	if adv.in.Signals[0].Kind != coachadvisor.SignalProfileToImprove || adv.in.Signals[0].Measure.Key != playerdims.MeasureAccuracy {
		t.Errorf("le profil passe en premier: %+v", adv.in.Signals[0])
	}
}

func TestGenerateCoachAdvisorProposals_SansAlerteLeProfilSuffit(t *testing.T) {
	adv := &fakeAdvisor{}
	deps := ProgressionDeps{CoachAdvisor: adv, CoachProactiveMode: true,
		ToImprove: newToImproveSource(&fakeProfileReader{prof: profileWithWeakAccuracy()}, "jgtm")}
	if n := generateCoachAdvisorProposals(context.Background(), deps, "xuid", "halo_infinite", time.Now(), nil); n != 1 {
		t.Fatalf("propositions: %d", n)
	}
}

func TestLeversOf_SuitLeProfil(t *testing.T) {
	prof := &domain.AscensionProfile{EnoughData: true, Levers: []domain.AscensionLever{
		{Key: "kills_vs_expected", Gain: 3}, {Key: "damage_efficiency", Gain: 1},
	}}
	got := leversOf(prof)
	if len(got) != 2 || got[0].Component != "kills_vs_expected" || got[0].Gain != 3 || got[1].Component != "damage_efficiency" {
		t.Fatalf("leviers = %+v", got)
	}
	prof.EnoughData = false
	if leversOf(prof) != nil || leversOf(nil) != nil {
		t.Error("un profil en construction n'a aucun levier")
	}
}

// Un profil sans mesure sous les seuils mais avec une note fiable : le levier de la note donne un signal au
// coach, avant les alertes.
func TestGenerateCoachAdvisorProposals_LeLevierDeLaNoteSuffit(t *testing.T) {
	adv := &fakeAdvisor{}
	prof := &domain.AscensionProfile{EnoughData: true, Levers: []domain.AscensionLever{
		{Key: "damage_efficiency", Gain: 4}, {Key: "kills_vs_expected", Gain: 3},
	}}
	deps := ProgressionDeps{CoachAdvisor: adv, CoachProactiveMode: true,
		ToImprove: newToImproveSource(&fakeProfileReader{prof: prof}, "jgtm")}
	if n := generateCoachAdvisorProposals(context.Background(), deps, "xuid", "halo_infinite", time.Now(), nil); n != 1 {
		t.Fatalf("propositions: %d", n)
	}
	sigs := adv.in.Signals
	if len(sigs) != 1 || sigs[0].Kind != coachadvisor.SignalNoteLever || sigs[0].LUSRComponent != "kills_vs_expected" {
		t.Fatalf("signaux = %+v, attendu le levier sans métrique directe écarté puis kills_vs_expected", sigs)
	}
}

// Les sous-leviers d'un levier passent au coach comme des mesures du profil : dimension et unité de la mesure,
// valeur, référence et position du sous-levier, dans l'ordre servi.
func TestLeversOf_PorteLesSousLeviers(t *testing.T) {
	ref := 0.47
	pos := 18.0
	prof := &domain.AscensionProfile{
		EnoughData: true,
		Dimensions: []domain.AscensionDimension{{Key: "shooting", Measures: []domain.AscensionMeasure{
			{Key: playerdims.MeasureAccuracy, Unit: "fraction", Position: &pos},
		}}},
		Levers: []domain.AscensionLever{
			{Key: "accuracy_delta", Gain: 2, SubLevers: []domain.AscensionSubLever{
				{Key: playerdims.MeasureAccuracy, Dimension: "shooting", Value: 0.42, Reference: &ref, Position: pos},
				{Key: "mesure_inconnue", Dimension: "shooting", Value: 1, Position: 5},
			}},
			{Key: "medal_exploit", Gain: 1, SubLevers: []domain.AscensionSubLever{}},
		},
	}
	got := leversOf(prof)
	if len(got) != 2 || len(got[0].Subs) != 1 || len(got[1].Subs) != 0 {
		t.Fatalf("leviers = %+v", got)
	}
	s := got[0].Subs[0]
	if s.Key != playerdims.MeasureAccuracy || s.Dimension != "shooting" || s.Unit != "fraction" || s.Value != 0.42 ||
		s.Reference == nil || *s.Reference != ref || s.Position != pos || s.Kind != coachadvisor.MeasureKindLevel {
		t.Errorf("sous-levier = %+v", s)
	}
}
