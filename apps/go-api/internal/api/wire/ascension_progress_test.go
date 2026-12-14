package wire

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"levelup/go-api/internal/campaign"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/prestige"
	"levelup/go-api/internal/progression/coachadvisor"
)

type fakePrestige struct {
	prestige.Service
	challenges []prestige.Challenge
	arcs       []prestige.Arc
}

func (f fakePrestige) ListChallenges(context.Context, string, string, []prestige.ChallengeStatus) ([]prestige.Challenge, error) {
	return f.challenges, nil
}
func (f fakePrestige) ListArcs(context.Context, string, string) ([]prestige.Arc, error) {
	return f.arcs, nil
}

var tNow = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

func TestProgressObjectives_ActifsEtArcEnCours(t *testing.T) {
	done := tNow
	svc := fakePrestige{
		challenges: []prestige.Challenge{
			{ID: "a", Status: prestige.StatusActive, Source: "coach", Tier: prestige.TierHeroic, PPReward: 150, CurrentValue: 1, Target: 2, Label: "A"},
			{ID: "b", Status: prestige.StatusActive, Label: "B", ArcID: "arc1", Position: 2, CurrentValue: 3, Target: 6},
			{ID: "c", Status: prestige.StatusCompleted, Label: "C", ArcID: "arc1", Position: 1},
			{ID: "d", Status: prestige.StatusActive, Label: "Libre"},
			{ID: "e", Status: prestige.StatusCompleted, Label: "Ancien", ArcID: "arc0"},
		},
		arcs: []prestige.Arc{
			{ID: "arc0", Title: "Fini", CompletedAt: &done},
			{ID: "arc1", Title: "Survivant", CreatedAt: tNow},
		},
	}
	got, err := progressObjectivesSource{svc: func(context.Context, string) (prestige.Service, error) { return svc, nil }}.
		Objectives(context.Background(), "jgtm", "halo_infinite")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Active) != 3 || got.Active[0].Source != "coach" || got.Active[1].Source != "arc" || got.Active[2].Source != "user" || got.Active[0].Points != 150 {
		t.Fatalf("actifs: %+v", got.Active)
	}
	if got.Arc == nil || got.Arc.Label != "Survivant" || len(got.Arc.Steps) != 2 ||
		got.Arc.Steps[0].Label != "C" || got.Arc.Steps[1].Status != "active" || got.Arc.Steps[1].Value != 3 ||
		got.Arc.Steps[0].Position != 1 || got.Arc.Steps[1].Position != 2 {
		t.Fatalf("arc: %+v", got.Arc)
	}
}

func TestProgressObjectives_SansArcEnCours(t *testing.T) {
	done := tNow
	svc := fakePrestige{
		challenges: []prestige.Challenge{
			{ID: "x", Status: prestige.StatusAbandoned, Label: "Lâchée", ArcID: "arc2"},
		},
		arcs: []prestige.Arc{
			{ID: "arc0", Title: "Fini", CompletedAt: &done},
			{ID: "arc2", Title: "Étapes toutes terminées", CreatedAt: tNow},
		},
	}
	got, _ := progressObjectivesSource{svc: func(context.Context, string) (prestige.Service, error) { return svc, nil }}.
		Objectives(context.Background(), "jgtm", "halo_infinite")
	if got.Arc != nil || len(got.Active) != 0 {
		t.Fatalf("attendu vide: %+v", got)
	}
}

// Un arc libre fraîchement créé n'a aucune étape : il est l'arc en cours, avec son identifiant (pour
// l'abandonner), et une étape ouverte plus récente lui est préférée.
func TestProgressObjectives_ArcLibreSansEtape(t *testing.T) {
	svc := fakePrestige{arcs: []prestige.Arc{{ID: "arc1", Title: "Libre", CreatedAt: tNow}}}
	src := progressObjectivesSource{svc: func(context.Context, string) (prestige.Service, error) { return svc, nil }}
	got, _ := src.Objectives(context.Background(), "jgtm", "halo_infinite")
	if got.Arc == nil || got.Arc.ID != "arc1" || got.Arc.Label != "Libre" || len(got.Arc.Steps) != 0 {
		t.Fatalf("arc libre attendu: %+v", got.Arc)
	}

	svc = fakePrestige{
		challenges: []prestige.Challenge{{ID: "s", Status: prestige.StatusActive, ArcID: "arc2", Label: "S"}},
		arcs: []prestige.Arc{
			{ID: "arc1", Title: "Libre", CreatedAt: tNow},
			{ID: "arc2", Title: "Avec étape", CreatedAt: tNow.Add(-time.Hour)},
		},
	}
	src = progressObjectivesSource{svc: func(context.Context, string) (prestige.Service, error) { return svc, nil }}
	got, _ = src.Objectives(context.Background(), "jgtm", "halo_infinite")
	if got.Arc == nil || got.Arc.ID != "arc2" {
		t.Fatalf("l'arc avec une étape ouverte doit passer avant un arc libre: %+v", got.Arc)
	}
}

// Un objectif gardé à l'abandon de son arc (arc supprimé, objectif détaché) réapparaît dans les objectifs en
// cours comme objectif libre, sans arc en cours.
func TestProgressObjectives_ObjectifGardeApresAbandonDeLArc(t *testing.T) {
	svc := fakePrestige{challenges: []prestige.Challenge{{ID: "k", Status: prestige.StatusActive, Label: "Gardé"}}}
	got, _ := progressObjectivesSource{svc: func(context.Context, string) (prestige.Service, error) { return svc, nil }}.
		Objectives(context.Background(), "jgtm", "halo_infinite")
	if got.Arc != nil || len(got.Active) != 1 || got.Active[0].ID != "k" || got.Active[0].Source != "user" {
		t.Fatalf("attendu un objectif libre actif: %+v", got)
	}
}

type fakeCoach struct {
	coachadvisor.Service
	props    []coachadvisor.Proposal
	accepted []coachadvisor.Proposal
	err      error
}

func (f fakeCoach) ListProposals(_ context.Context, _, _ string, st coachadvisor.ProposalStatus) ([]coachadvisor.Proposal, error) {
	switch st {
	case coachadvisor.ProposalPending:
		return f.props, nil
	case coachadvisor.ProposalAccepted:
		return f.accepted, f.err
	}
	return nil, nil
}

func objectivesWithCoach(svc prestige.Service, coach coachadvisor.Service, coachErr error) progressObjectivesSource {
	return progressObjectivesSource{
		svc: func(context.Context, string) (prestige.Service, error) { return svc, nil },
		coach: func(context.Context, string) (coachadvisor.Service, string, error) {
			if coachErr != nil {
				return nil, "", coachErr
			}
			return coach, "xuid", nil
		},
	}
}

// Un objectif né d'une suggestion du coach acceptée sur une dimension du profil porte cette dimension ; les
// autres (objectif libre, suggestion sans dimension du profil, suggestion non acceptée) n'en portent pas.
func TestProgressObjectives_DimensionDeLaSuggestionAcceptee(t *testing.T) {
	svc := fakePrestige{challenges: []prestige.Challenge{
		{ID: "ch-tir", Status: prestige.StatusActive, Source: "coach", Label: "Precision"},
		{ID: "ch-radar", Status: prestige.StatusActive, Source: "coach", Label: "Ancien signal"},
		{ID: "ch-axe-seul", Status: prestige.StatusActive, Source: "coach"},
		{ID: "ch-inconnue", Status: prestige.StatusActive, Source: "coach"},
		{ID: "ch-libre", Status: prestige.StatusActive, Label: "Libre"},
	}}
	measure := func(key string) string { return `{"measure_key":"` + key + `"}` }
	coach := fakeCoach{accepted: []coachadvisor.Proposal{
		// Un objectif de précision (ancien axe "combat") appartient à la dimension Tir, par sa mesure.
		{ID: "p1", Kind: coachadvisor.ProposalKindChallenge, ResolvedRef: "ch-tir", RadarAxis: "combat", ReasonParams: measure("accuracy")},
		// Un axe "survival" d'ancien signal, sans mesure du catalogue : homonyme de la dimension, pas une cible.
		{ID: "p2", Kind: coachadvisor.ProposalKindChallenge, ResolvedRef: "ch-radar", RadarAxis: "survival"},
		// Une dimension posée à la main sur l'axe, sans mesure : pas de dimension.
		{ID: "p4", Kind: coachadvisor.ProposalKindChallenge, ResolvedRef: "ch-axe-seul", RadarAxis: "duels"},
		// Une mesure hors catalogue : pas de dimension.
		{ID: "p5", Kind: coachadvisor.ProposalKindChallenge, ResolvedRef: "ch-inconnue", RadarAxis: "shooting", ReasonParams: measure("kills_vs_expected")},
		{ID: "p3", Kind: coachadvisor.ProposalKindArc, ResolvedRef: "arc-1", RadarAxis: "survival", ReasonParams: measure("accuracy")},
	}}
	got, err := objectivesWithCoach(svc, coach, nil).Objectives(context.Background(), "jgtm", "halo_infinite")
	if err != nil {
		t.Fatal(err)
	}
	dims := map[string]string{}
	for _, o := range got.Active {
		dims[o.ID] = o.Dimension
	}
	if dims["ch-tir"] != "shooting" || dims["ch-radar"] != "" || dims["ch-axe-seul"] != "" || dims["ch-inconnue"] != "" || dims["ch-libre"] != "" {
		t.Errorf("dimensions = %v, attendu shooting pour ch-tir seul", dims)
	}
}

// Sans coach, ou quand la lecture des suggestions acceptées échoue, les objectifs se servent sans dimension : le
// cap n'a alors pas de cible, rien d'autre ne casse.
func TestProgressObjectives_DimensionAbsenteSiLeCoachManque(t *testing.T) {
	svc := fakePrestige{challenges: []prestige.Challenge{{ID: "ch", Status: prestige.StatusActive, Source: "coach"}}}
	for name, src := range map[string]progressObjectivesSource{
		"coach en échec":    objectivesWithCoach(svc, fakeCoach{err: errors.New("boom")}, nil),
		"coach introuvable": objectivesWithCoach(svc, nil, errors.New("boom")),
		"coach non câblé":   {svc: func(context.Context, string) (prestige.Service, error) { return svc, nil }},
	} {
		got, err := src.Objectives(context.Background(), "jgtm", "halo_infinite")
		if err != nil || len(got.Active) != 1 || got.Active[0].Dimension != "" {
			t.Errorf("%s : %+v, %v", name, got.Active, err)
		}
	}
}

func TestProgressProposals_MotifMesureEtPortee(t *testing.T) {
	params := `{"label_fr":"Précision 50 %","label_en":"Accuracy 50%","reach_hits":6,"reach_of":20,` +
		`"measure_key":"accuracy","measure_unit":"fraction","measure_value":0.42,"measure_reference":0.47,"measure_position":18,"measure_kind":"level"}`
	arcSpec := `[{"suggested_tier":"normal"},{"suggested_tier":"heroic"}]`
	svc := fakeCoach{props: []coachadvisor.Proposal{
		{ID: "p1", Kind: coachadvisor.ProposalKindChallenge, SuggestedTier: prestige.TierHeroic, SourceSignal: coachadvisor.SignalProfileToImprove, ReasonParams: params},
		{ID: "p2", Kind: coachadvisor.ProposalKindArc, SuggestedTier: prestige.TierHeroic, ChallengesSpec: arcSpec,
			ReasonParams: `{"title_fr":"Reprise solide","title_en":"Resilient Comeback","description_fr":"Un arc","description_en":"An arc"}`},
	}}
	src := progressProposalsSource{
		resolve: func(context.Context, string) (coachadvisor.Service, string, error) { return svc, "xuid", nil },
		tuning:  prestige.DefaultTuning(),
	}
	ctx := i18n.WithContext(context.Background(), i18n.Locale("fr"))
	got, err := src.Proposals(ctx, "jgtm", "halo_infinite")
	if err != nil || len(got) != 2 {
		t.Fatalf("got %+v err %v", got, err)
	}
	p := got[0]
	if p.Label != "Précision 50 %" || p.Measure == nil || p.Measure.Label != "Précision" || p.Reach == nil || p.Reach.Hits != 6 ||
		!strings.Contains(p.Why, "42 %") || !strings.Contains(p.Why, "47 %") || p.Points <= 0 || p.Tier != "heroic" {
		t.Errorf("proposition mesure: %+v", p)
	}
	a := got[1]
	if a.Label != "Reprise solide" || a.Why != "Un arc" || a.Measure != nil || a.Reach != nil || a.Points <= got[0].Points-1 {
		t.Errorf("proposition arc: %+v", a)
	}
}

func TestProgressProposals_SansCoach(t *testing.T) {
	src := progressProposalsSource{resolve: func(context.Context, string) (coachadvisor.Service, string, error) { return nil, "", nil }}
	if got, err := src.Proposals(context.Background(), "jgtm", "halo_infinite"); err != nil || got != nil {
		t.Fatalf("got %v %v", got, err)
	}
}

type fakeCampaignRepo struct {
	campaign.Repo
	c      campaign.ImprovementCampaign
	absent bool
	open   []campaign.ImprovementCampaign // campagnes ouvertes (en pause) quand aucune n est active
}

func (f fakeCampaignRepo) ListOpen(context.Context, string, string) ([]campaign.ImprovementCampaign, error) {
	return f.open, nil
}

func (f fakeCampaignRepo) GetActive(context.Context, string, string) (campaign.ImprovementCampaign, error) {
	if f.absent {
		return campaign.ImprovementCampaign{}, campaign.ErrNotFound
	}
	return f.c, nil
}

type fakeSamples struct{ v []float64 }

func (f fakeSamples) LoadAxisSamples(context.Context, string, string, string, string, time.Time, time.Time) ([]float64, error) {
	return f.v, nil
}

func TestProgressFocus_CampagneActive(t *testing.T) {
	cur := 1.1
	repo := fakeCampaignRepo{c: campaign.ImprovementCampaign{
		ID: "k1", Status: campaign.StatusActive, Axis: "duels", AxisKind: campaign.AxisKindDimension, StartedAt: tNow.AddDate(0, 0, -9),
		SnapshotValue: 0.6, SnapshotSample: 40, CurrentValueRaw: &cur,
	}}
	src := progressFocusSource{scope: func(context.Context, string) (port.CampaignScope, error) {
		return port.CampaignScope{XUID: "x", Repo: repo, Samples: fakeSamples{v: []float64{0.5, 0.7, 0.9, 1.0, 1.2}}}, nil
	}}
	f, err := src.Focus(context.Background(), "jgtm", "halo_infinite", tNow)
	if err != nil || f == nil {
		t.Fatalf("got %v %v", f, err)
	}
	if f.ID != "k1" || f.Status != "active" || f.Axis != "duels" || f.Start == nil || *f.Start != 0.6 ||
		f.Current == nil || *f.Current != 1.1 || len(f.Series) != 5 {
		t.Errorf("cap: %+v", f)
	}
}

// Un cap en pause est servi avec son identifiant et son statut ; sa valeur courante reste celle de la
// dernière évaluation et la série s arrête à cette évaluation (pas de lecture jusqu a maintenant).
func TestProgressFocus_CapEnPause(t *testing.T) {
	cur := 1.1
	evaluated := tNow.AddDate(0, 0, -3)
	paused := campaign.ImprovementCampaign{
		ID: "k2", Status: campaign.StatusPaused, Axis: "duels", AxisKind: campaign.AxisKindDimension,
		StartedAt: tNow.AddDate(0, 0, -9), SnapshotValue: 0.6, SnapshotSample: 40, CurrentValueRaw: &cur, LastEvaluatedAt: &evaluated,
	}
	samples := &recordingSamples{v: []float64{0.5, 0.7, 0.9}}
	src := progressFocusSource{scope: func(context.Context, string) (port.CampaignScope, error) {
		return port.CampaignScope{XUID: "x", Repo: fakeCampaignRepo{absent: true, open: []campaign.ImprovementCampaign{paused}}, Samples: samples}, nil
	}}
	f, err := src.Focus(context.Background(), "jgtm", "halo_infinite", tNow)
	if err != nil || f == nil {
		t.Fatalf("got %v %v", f, err)
	}
	if f.ID != "k2" || f.Status != "paused" || f.Current == nil || *f.Current != 1.1 {
		t.Errorf("cap en pause: %+v", f)
	}
	if !samples.to.Equal(evaluated) {
		t.Errorf("série lue jusqu a %v, attendu la dernière évaluation %v", samples.to, evaluated)
	}
}

type recordingSamples struct {
	v  []float64
	to time.Time
}

func (r *recordingSamples) LoadAxisSamples(_ context.Context, _, _, _, _ string, _, to time.Time) ([]float64, error) {
	r.to = to
	return r.v, nil
}

func TestProgressFocus_SansCampagne(t *testing.T) {
	src := progressFocusSource{scope: func(context.Context, string) (port.CampaignScope, error) {
		return port.CampaignScope{Repo: fakeCampaignRepo{absent: true}, Samples: fakeSamples{}}, nil
	}}
	if f, err := src.Focus(context.Background(), "jgtm", "halo_infinite", tNow); f != nil || err != nil {
		t.Fatalf("got %v %v", f, err)
	}
}

func TestSmoothedSeries_SousTroisValeurs(t *testing.T) {
	if smoothedSeries([]float64{1, 2}) != nil {
		t.Error("série vide attendue")
	}
}

// memoSeries : un cache de séries qui garde la première valeur de chaque variante.
type memoSeries struct {
	kept     map[string][]float64
	variants []string
}

func (m *memoSeries) Load(ctx context.Context, variant string, load func(context.Context) ([]float64, error)) ([]float64, error) {
	m.variants = append(m.variants, variant)
	if v, ok := m.kept[variant]; ok {
		return v, nil
	}
	v, err := load(ctx)
	if err == nil {
		m.kept[variant] = v
	}
	return v, err
}

type countingSamples struct {
	v     []float64
	err   error
	calls int
}

func (c *countingSamples) LoadAxisSamples(context.Context, string, string, string, string, time.Time, time.Time) ([]float64, error) {
	c.calls++
	return c.v, c.err
}

// La série d'un cap passe par le cache de séries du joueur : deux ouvertures de l'onglet = une lecture ; un cap en
// pause a sa propre variante (borne de lecture fixe) ; une lecture en échec sert le cap sans série.
func TestProgressFocus_SerieParLeCacheDuJoueur(t *testing.T) {
	cap := campaign.ImprovementCampaign{
		ID: "k1", Status: campaign.StatusActive, Axis: "duels", AxisKind: campaign.AxisKindDimension,
		StartedAt: tNow.AddDate(0, 0, -9), SnapshotValue: 0.6, SnapshotSample: 40,
	}
	samples := &countingSamples{v: []float64{0.5, 0.7, 0.9, 1.0, 1.2}}
	cache := &memoSeries{kept: map[string][]float64{}}
	src := progressFocusSource{scope: func(context.Context, string) (port.CampaignScope, error) {
		return port.CampaignScope{XUID: "x", Repo: fakeCampaignRepo{c: cap}, Samples: samples, Series: cache}, nil
	}}
	for i := 0; i < 2; i++ {
		f, err := src.Focus(context.Background(), "jgtm", "halo_infinite", tNow.Add(time.Duration(i)*time.Second))
		if err != nil || f == nil || len(f.Series) != 5 {
			t.Fatalf("ouverture %d : %+v, %v", i, f, err)
		}
	}
	if samples.calls != 1 {
		t.Errorf("%d lectures de la série pour 2 ouvertures, attendu 1", samples.calls)
	}
	if cache.variants[0] != cache.variants[1] {
		t.Errorf("la variante change d'une ouverture à l'autre : %v", cache.variants)
	}

	failing := &countingSamples{err: errors.New("famille illisible")}
	src.scope = func(context.Context, string) (port.CampaignScope, error) {
		return port.CampaignScope{XUID: "x", Repo: fakeCampaignRepo{c: cap}, Samples: failing, Series: &memoSeries{kept: map[string][]float64{}}}, nil
	}
	f, err := src.Focus(context.Background(), "jgtm", "halo_infinite", tNow)
	if err != nil || f == nil || f.Series != nil || f.Start == nil {
		t.Errorf("lecture en échec : %+v, %v ; attendu le cap servi sans série", f, err)
	}
}

// Un cap créé aujourd'hui n'est pas encore évalué : sa valeur du jour est celle de son départ (même mesure,
// aucun match évalué depuis). Un cap plus ancien jamais évalué, ou au départ non mesuré, n'en tire aucune.
func TestProgressFocus_CapDuJourAfficheSonDepart(t *testing.T) {
	cases := []struct {
		name      string
		startedAt time.Time
		sample    int
		wantNow   bool
	}{
		{"créé aujourd'hui, départ mesuré", tNow.Add(-2 * time.Hour), 40, true},
		{"créé il y a trois jours, jamais évalué", tNow.AddDate(0, 0, -3), 40, false},
		{"créé aujourd'hui, départ non mesuré", tNow.Add(-2 * time.Hour), 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := fakeCampaignRepo{c: campaign.ImprovementCampaign{
				ID: "k1", Status: campaign.StatusActive, Axis: "duels", AxisKind: campaign.AxisKindDimension,
				StartedAt: tc.startedAt, SnapshotValue: 53.5, SnapshotSample: tc.sample,
			}}
			src := progressFocusSource{scope: func(context.Context, string) (port.CampaignScope, error) {
				return port.CampaignScope{XUID: "x", Repo: repo, Samples: fakeSamples{}}, nil
			}}
			f, err := src.Focus(context.Background(), "jgtm", "halo_infinite", tNow)
			if err != nil || f == nil {
				t.Fatalf("got %v %v", f, err)
			}
			if tc.wantNow && (f.Current == nil || *f.Current != 53.5) {
				t.Errorf("valeur du jour %v, attendu le départ 53,5", f.Current)
			}
			if !tc.wantNow && f.Current != nil {
				t.Errorf("valeur du jour %v, attendu aucune", *f.Current)
			}
		})
	}
}
