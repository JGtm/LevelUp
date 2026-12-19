package ascension

import (
	"context"
	"errors"
	"fmt"
	"math"
	"testing"
	"time"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/analysis/narrative"
	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/games/canonical"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/sync/skill"
)

const me = "xuid-me"

var testNow = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

// fakeDims : un joueur, `n` matchs d'un par jour, trois autres joueurs par match.
type fakeDims struct {
	port.PlayerDimsStore
	n         int
	step      int
	asked     []port.DimFamily
	mu        float64
	lusrN     int
	boundIDs  []string
	rankedIDs []string
	csr       *port.RankedCSR
	// comps remplace les composantes de la note servies ; nil : le jeu par défaut.
	comps []port.ProfileComponentAggregate
	// kind donne la nature du match d'indice i ; nil : aucune nature connue.
	kind func(i int) playerdims.MatchKind
	// times remplace les instants réguliers : le match d'indice i commence à times[i] (n = len(times)).
	times []time.Time
	// varied : la précision du joueur est la deuxième du match un match sur deux.
	varied bool
	// obsIDs garde les matchs de la dernière lecture du tableau des scores.
	obsIDs []string
	// weaponKills est rendu par PlayerWeaponKills ; weaponIDs garde les matchs de la dernière lecture.
	weaponKills []analysis.MeasuredKill
	// failFamily : la famille dont la lecture échoue ; killEventsErr : l'erreur de la lecture des événements.
	failFamily    port.DimFamily
	killEventsErr error
	weaponIDs     []string
}

func (f *fakeDims) PlayerWeaponKills(_ context.Context, read port.DimRead) ([]analysis.MeasuredKill, error) {
	f.weaponIDs = read.MatchIDs
	return f.weaponKills, nil
}

func (f *fakeDims) WeaponLabels(_ context.Context, keys []string) (map[string]port.WeaponLabel, error) {
	out := map[string]port.WeaponLabel{}
	for _, k := range keys {
		if k != "sans_nom" {
			out[k] = port.WeaponLabel{Name: i18n.Text{"fr": "Arme " + k, "en": "Weapon " + k}}
		}
	}
	return out, nil
}

func (f *fakeDims) TitleSlug() string { return "halo_infinite" }

func (f *fakeDims) PlayerMatches(_ context.Context, _ string, since, until time.Time) ([]playerdims.MatchRef, error) {
	var out []playerdims.MatchRef
	n := f.n
	if f.times != nil {
		n = len(f.times)
	}
	for i := 0; i < n; i++ {
		at := testNow.AddDate(0, 0, -(i*max(f.step, 1))-1)
		if f.times != nil {
			at = f.times[i]
		}
		if at.Before(since) || at.After(until) {
			continue
		}
		ref := playerdims.MatchRef{MatchID: fmt.Sprintf("m%03d", i), StartedAt: at}
		if f.kind != nil {
			ref.Kind = f.kind(i)
		}
		out = append(out, ref)
	}
	return out, nil
}

func (f *fakeDims) FilmMatchIDs(_ context.Context, ids []string) ([]string, error) {
	return ids[:len(ids)/2], nil
}

func (f *fakeDims) Observations(_ context.Context, fam port.DimFamily, read port.DimRead) ([]playerdims.Observation, error) {
	f.asked = append(f.asked, fam)
	if f.failFamily != "" && fam == f.failFamily {
		return nil, errors.New("famille illisible")
	}
	if fam != port.DimFamilyScoreboard {
		return nil, games.ErrCapabilityNotSupported
	}
	var obs []playerdims.Observation
	f.obsIDs = read.MatchIDs
	for _, id := range read.MatchIDs {
		var idx int
		_, _ = fmt.Sscanf(id, "m%d", &idx)
		// Le joueur a la meilleure précision, et le moins d'assistances, du match.
		for i, x := range []string{me, "a", "b", "c"} {
			acc := 0.6 - 0.1*float64(i)
			if f.varied && i == 0 && idx%2 == 1 {
				acc = 0.45 // deuxième du match
			}
			obs = append(obs,
				playerdims.Observation{MatchID: id, XUID: x, Key: playerdims.MeasureAccuracy, Value: acc},
				playerdims.Observation{MatchID: id, XUID: x, Key: playerdims.MeasureAssists, Value: float64(i)},
				playerdims.Observation{MatchID: id, XUID: x, Key: playerdims.MeasureDamageTakenPerDeath, Value: 100})
		}
	}
	return obs, nil
}

func (f *fakeDims) ObjectiveTeamRows(context.Context, []string) (map[string][]narrative.ObjectiveTeamRow, error) {
	return nil, nil
}

func (f *fakeDims) KillDeathEvents(context.Context, []string) ([]canonical.HighlightEvent, error) {
	return nil, f.killEventsErr
}

func (f *fakeDims) RankedPlaylistCSR(_ context.Context, ids []string) (*port.RankedCSR, error) {
	f.rankedIDs = ids
	return f.csr, nil
}

func (f *fakeDims) LatestLUSR(context.Context) (port.ProfileLUSR, error) {
	return port.ProfileLUSR{Mu: f.mu, MatchesCount: f.lusrN}, nil
}

func (f *fakeDims) LUSRComponentsForMatches(_ context.Context, ids []string) ([]port.ProfileComponentAggregate, error) {
	f.boundIDs = ids
	if f.comps != nil {
		return f.comps, nil
	}
	f64 := func(v float64) *float64 { return &v }
	return []port.ProfileComponentAggregate{
		{Name: "kills_vs_expected", Avg: f64(0.4), Top20: f64(0.8), N: 30},
		{Name: "win_factor", Avg: f64(0.5), Top20: f64(0.9), N: 30},
		{Name: "kpm", Avg: f64(0.1), Top20: f64(0.9), N: 30},            // composante hors de la note : ignorée
		{Name: "accuracy_delta", Avg: f64(0.7), Top20: f64(0.6), N: 30}, // déjà au-dessus : aucun gain
	}, nil
}

func newService(f *fakeDims, caps ...games.CapabilityKey) *Service {
	has := map[games.CapabilityKey]bool{}
	for _, c := range caps {
		has[c] = true
	}
	return New(func(_ context.Context, slug string) (Scope, error) {
		if slug != "joueur" {
			return Scope{}, errors.New("inconnu")
		}
		return Scope{XUID: me, Dims: f, Has: func(k games.CapabilityKey) bool { return has[k] }, DamageTaken: true}, nil
	})
}

func frCtx() context.Context { return ctxkeys.WithLocale(context.Background(), "fr") }

func TestProfile_PositionsLibellesEtType(t *testing.T) {
	f := &fakeDims{n: 40, mu: skill.SkillTiers[2].MinRating + 1, lusrN: 50}
	got, err := newService(f).Profile(frCtx(), "joueur", "", testNow)
	if err != nil {
		t.Fatal(err)
	}
	if !got.EnoughData || got.Window.Matches != 40 || got.Window.Widened {
		t.Fatalf("fenêtre = %+v", got.Window)
	}
	if got.Type == nil || got.Type.Key != "shooting" || got.Type.Label != "Tireur" {
		t.Fatalf("type = %+v, attendu le tireur", got.Type)
	}
	var shooting, teamplay bool
	for _, d := range got.Dimensions {
		switch d.Key {
		case "shooting":
			shooting = d.Label == "Tir" && d.Position != nil && *d.Position == 100
		case "teamplay":
			teamplay = d.Position != nil && *d.Position == 0
		}
	}
	if !shooting || !teamplay {
		t.Errorf("dimensions inattendues : %+v", got.Dimensions)
	}
	if len(got.Strengths) == 0 || got.Strengths[0].Kind != "level" || len(got.ToImprove) == 0 {
		t.Errorf("points forts = %+v, à travailler = %+v", got.Strengths, got.ToImprove)
	}
	en, _ := newService(f).Profile(ctxkeys.WithLocale(context.Background(), "en"), "joueur", "30d", testNow)
	if en.Type == nil || en.Type.Label != "Shooter" {
		t.Errorf("libellé anglais = %+v", en.Type)
	}
}

func TestProfile_PasAssezDeMatchs(t *testing.T) {
	f := &fakeDims{n: 12}
	got, err := newService(f).Profile(frCtx(), "joueur", "90d", testNow)
	if err != nil {
		t.Fatal(err)
	}
	if got.EnoughData || len(got.Dimensions) != 0 || got.NextTier != nil {
		t.Fatalf("profil = %+v, attendu vide", got)
	}
	if len(f.asked) != 0 {
		t.Errorf("aucune lecture de mesures attendue sous le seuil, reçu %v", f.asked)
	}
}

func TestProfile_FenetreElargieSousLeSeuil(t *testing.T) {
	f := &fakeDims{n: 60, step: 3}
	got, err := newService(f).Profile(frCtx(), "joueur", "30d", testNow)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Window.Widened || got.Window.Matches != playerdims.WidenedMatchCount || !got.EnoughData {
		t.Fatalf("fenêtre = %+v, attendu élargie aux %d derniers matchs", got.Window, playerdims.WidenedMatchCount)
	}
}

func TestProfile_CapacitesEtDegatsRecus(t *testing.T) {
	f := &fakeDims{n: 40}
	if _, err := newService(f).Profile(frCtx(), "joueur", "90d", testNow); err != nil {
		t.Fatal(err)
	}
	if len(f.asked) != 1 || f.asked[0] != port.DimFamilyScoreboard {
		t.Fatalf("familles lues = %v, attendu le tableau des scores seul", f.asked)
	}

	f = &fakeDims{n: 40}
	svc := newService(f, games.CapFilmWeaponAccuracy, games.CapFilmFlagGrabsNet)
	if _, err := svc.Profile(frCtx(), "joueur", "90d", testNow); err != nil {
		t.Fatal(err)
	}
	if len(f.asked) != 3 {
		t.Fatalf("familles lues = %v, attendu le tableau des scores et les deux familles de film déclarées", f.asked)
	}

	noDamage := New(func(context.Context, string) (Scope, error) {
		return Scope{XUID: me, Dims: &fakeDims{n: 40}, DamageTaken: false}, nil
	})
	got, err := noDamage.Profile(frCtx(), "joueur", "90d", testNow)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range got.Dimensions {
		for _, m := range d.Measures {
			if m.Key == playerdims.MeasureDamageTakenPerDeath {
				t.Fatal("titre sans dégâts reçus : la mesure ne doit pas être servie")
			}
		}
	}
}

func TestProfile_ProchainPalierBorneALaFenetre(t *testing.T) {
	f := &fakeDims{n: 40, mu: skill.SkillTiers[2].MinRating + 1, lusrN: 50}
	got, err := newService(f).Profile(frCtx(), "joueur", "90d", testNow)
	if err != nil {
		t.Fatal(err)
	}
	nt := got.NextTier
	if nt == nil || nt.Scale != "lusr" || nt.Gap <= 0 || nt.Next.Value <= nt.Current.Value {
		t.Fatalf("palier = %+v", nt)
	}
	if len(nt.Components) != 2 || nt.Components[0].Key != "win_factor" && nt.Components[0].Key != "kills_vs_expected" {
		t.Fatalf("composantes = %+v, attendu deux gains positifs de la note", nt.Components)
	}
	if nt.Components[0].Gain < nt.Components[1].Gain {
		t.Errorf("gains non triés : %+v", nt.Components)
	}
	if len(f.boundIDs) != 40 {
		t.Errorf("les composantes doivent être lues sur les 40 matchs de la fenêtre, reçu %d", len(f.boundIDs))
	}

	few := &fakeDims{n: 40, mu: skill.SkillTiers[2].MinRating + 1, lusrN: 3}
	g2, _ := newService(few).Profile(frCtx(), "joueur", "90d", testNow)
	if g2.NextTier != nil {
		t.Error("sous le minimum de matchs notés, aucun palier suivant")
	}
}

func TestProfile_FenetreInconnueEtJoueurInconnu(t *testing.T) {
	svc := newService(&fakeDims{n: 40})
	if _, err := svc.Profile(frCtx(), "joueur", "7d", testNow); !errors.Is(err, port.ErrAscensionWindow) {
		t.Errorf("fenêtre inconnue : err = %v", err)
	}
	_, err := svc.Profile(frCtx(), "absent", "90d", testNow)
	var pe *port.ProgressionError
	if !errors.As(err, &pe) || pe.Kind != port.ProgErrPlayerNotFound {
		t.Errorf("joueur inconnu : err = %v", err)
	}
}

func TestProfile_ProchainSousPalierDeCSRBorneALaFenetre(t *testing.T) {
	f := &fakeDims{n: 40, csr: &port.RankedCSR{PlaylistName: "Arène classée", Matches: 30, Value: 760, Tier: "Gold", SubTier: 4}}
	got, err := newService(f).Profile(frCtx(), "joueur", "90d", testNow)
	if err != nil {
		t.Fatal(err)
	}
	r := got.NextTierRanked
	if r == nil || r.PlaylistLabel != "Arène classée" || r.Gap != 40 || r.Next.Value != 800 || r.Current.Value != 760 {
		t.Fatalf("palier classé = %+v, attendu 40 points jusqu'à Or V (800)", r)
	}
	if r.Current.Label != "Or IV" || r.Next.Label != "Or V" {
		t.Errorf("libellés = %q / %q", r.Current.Label, r.Next.Label)
	}
	if len(f.rankedIDs) != 40 {
		t.Errorf("la lecture doit porter les 40 matchs de la fenêtre, reçu %d", len(f.rankedIDs))
	}
	if got.NextTier != nil && got.NextTier.Scale != "lusr" {
		t.Error("next_tier reste l'échelle LUSR")
	}

	f.csr = &port.RankedCSR{PlaylistName: "x", Value: 899, Tier: "Gold", SubTier: 6}
	got, _ = newService(f).Profile(frCtx(), "joueur", "90d", testNow)
	if r := got.NextTierRanked; r == nil || r.Next.Value != 900 || r.Next.Label != "Platine I" || r.Gap != 1 {
		t.Errorf("fin de palier : %+v, attendu Platine I à 900", r)
	}

	for _, csr := range []*port.RankedCSR{nil, {Value: 1700, Tier: "Onyx"}, {Value: 500, Tier: "Gold", SubTier: 4}} {
		f.csr = csr
		got, _ = newService(f).Profile(frCtx(), "joueur", "90d", testNow)
		if got.NextTierRanked != nil {
			t.Errorf("CSR %+v : aucun palier attendu, reçu %+v", csr, got.NextTierRanked)
		}
	}
}

// Le gain d'une composante se dit en points de note par match (même unité que l'écart au palier) : un
// écart de composante sur [0,1] pèse son poids dans le composite, que le calcul de note multiplie par KElo.
func TestProfile_GainDeComposanteEnPointsDeNote(t *testing.T) {
	f := &fakeDims{n: 40, mu: skill.SkillTiers[2].MinRating + 1, lusrN: 50}
	got, err := newService(f).Profile(frCtx(), "joueur", "90d", testNow)
	if err != nil {
		t.Fatal(err)
	}
	total := 0.0
	for _, w := range skill.CompositeWeights {
		total += w
	}
	want := skill.KElo * skill.CompositeWeights["kills_vs_expected"] / total * (0.8 - 0.4)
	for _, c := range got.NextTier.Components {
		if c.Key == "kills_vs_expected" {
			if math.Abs(c.Gain-want) > 1e-9 {
				t.Errorf("gain = %v, attendu %v points de note", c.Gain, want)
			}
			return
		}
	}
	t.Fatal("composante kills_vs_expected absente")
}

// Les huit composantes de la note sont candidates au levier : le palier n'en montre que trois, les leviers
// les classent toutes par gain décroissant.
func TestProfile_LesHuitComposantesSontCandidatesAuLevier(t *testing.T) {
	f64 := func(v float64) *float64 { return &v }
	var comps []port.ProfileComponentAggregate
	for name, w := range skill.CompositeWeights {
		comps = append(comps, port.ProfileComponentAggregate{Name: name, Avg: f64(0.4), Top20: f64(0.4 + w), N: 30})
	}
	f := &fakeDims{n: 40, mu: skill.SkillTiers[2].MinRating + 1, lusrN: 50, comps: comps}
	got, err := newService(f).Profile(frCtx(), "joueur", "90d", testNow)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.NextTier.Components) != maxTierComponents {
		t.Fatalf("le palier montre %d composantes, attendu %d", len(got.NextTier.Components), maxTierComponents)
	}
	if len(got.Levers) != len(skill.CompositeWeights) {
		t.Fatalf("leviers = %d, attendu les %d composantes de la note", len(got.Levers), len(skill.CompositeWeights))
	}
	if got.Levers[0].Key != skill.MetricKeyKillsVsExpected || got.Levers[1].Key != skill.MetricKeyDeathsVsExpected {
		t.Errorf("ordre = %s puis %s, attendu kills_vs_expected puis deaths_vs_expected (poids 0,27 et 0,24)",
			got.Levers[0].Key, got.Levers[1].Key)
	}
	for i := 1; i < len(got.Levers); i++ {
		if got.Levers[i].Gain > got.Levers[i-1].Gain {
			t.Fatalf("leviers non triés par gain : %+v", got.Levers)
		}
	}
	top := got.Levers[0]
	if top.Matches == nil || *top.Matches < 1 || float64(*top.Matches)*top.Gain < got.NextTier.Gap {
		t.Errorf("matchs = %v pour un écart de %v à %v par match : arrondi au supérieur attendu", top.Matches, got.NextTier.Gap, top.Gain)
	}
}

func TestProfile_SansNoteFiableAucunLevier(t *testing.T) {
	f := &fakeDims{n: 40, mu: skill.SkillTiers[2].MinRating + 1, lusrN: 3}
	got, err := newService(f).Profile(frCtx(), "joueur", "90d", testNow)
	if err != nil {
		t.Fatal(err)
	}
	if got.Levers == nil || len(got.Levers) != 0 {
		t.Fatalf("leviers = %#v, attendu une liste vide", got.Levers)
	}
}

func TestMatchesToGap(t *testing.T) {
	if n := matchesToGap(10, 3); n == nil || *n != 4 {
		t.Errorf("10 / 3 = %v, attendu 4 (arrondi au supérieur)", n)
	}
	if matchesToGap(10, 0) != nil || matchesToGap(0, 1) != nil {
		t.Error("sans gain positif ou sans écart, le nombre de matchs ne se calcule pas")
	}
}

// Le levier porte les mesures du profil qui le servent, positionnées sous le seuil de point fort : ici les
// assistances (position 0) servent le facteur de victoire ; la précision, point fort, ne sert aucun levier.
func TestProfile_LesLeviersPortentLeursSousLeviers(t *testing.T) {
	f := &fakeDims{n: 40, mu: skill.SkillTiers[2].MinRating + 1, lusrN: 50}
	got, err := newService(f).Profile(frCtx(), "joueur", "90d", testNow)
	if err != nil {
		t.Fatal(err)
	}
	var win, kills *domain.AscensionLever
	for i := range got.Levers {
		switch got.Levers[i].Key {
		case skill.MetricKeyWinFactor:
			win = &got.Levers[i]
		case skill.MetricKeyKillsVsExpected:
			kills = &got.Levers[i]
		}
	}
	if win == nil || kills == nil {
		t.Fatalf("leviers = %+v", got.Levers)
	}
	if len(win.SubLevers) != 1 {
		t.Fatalf("sous-leviers du facteur de victoire = %+v, attendu les assistances seules", win.SubLevers)
	}
	s := win.SubLevers[0]
	if s.Key != playerdims.MeasureAssists || s.Label == "" || s.Dimension != "teamplay" || s.Position != 0 || s.Reference == nil {
		t.Errorf("sous-levier = %+v", s)
	}
	if kills.SubLevers == nil || len(kills.SubLevers) != 0 {
		t.Errorf("levier sans mesure positionnée : liste vide attendue, reçu %#v", kills.SubLevers)
	}
}

func TestSubLeversOf_TriParPositionCroissanteEtPlafond(t *testing.T) {
	pos := func(v float64) *float64 { return &v }
	meas := func(key string, p *float64) playerdims.Measure {
		return playerdims.Measure{Def: playerdims.MeasureDef{Key: key}, Position: p}
	}
	prof := playerdims.Profile{Dimensions: []playerdims.Dimension{{Key: playerdims.DimDuels, Measures: []playerdims.Measure{
		meas(playerdims.MeasureFirstBloodBalance, pos(40)),
		meas(playerdims.MeasureShieldlessKills, pos(10)),
		meas(playerdims.MeasureRevengeKills, pos(playerdims.StrengthThreshold)), // point fort : pas de marge
		meas(playerdims.MeasurePreparedKillShare, pos(30)),
		meas(playerdims.MeasurePowerWeaponsTaken, pos(20)),
		meas(playerdims.MeasureBonusTaken, nil),  // sans position
		meas(playerdims.MeasureAccuracy, pos(1)), // sert un autre levier
	}}}}
	got := subLeversOf(skill.MetricKeyKillsVsExpected, prof, "fr")
	want := []string{playerdims.MeasureShieldlessKills, playerdims.MeasurePowerWeaponsTaken, playerdims.MeasurePreparedKillShare}
	if len(got) != len(want) {
		t.Fatalf("sous-leviers = %+v, attendu %v", got, want)
	}
	for i, k := range want {
		if got[i].Key != k {
			t.Errorf("rang %d = %s, attendu %s", i, got[i].Key, k)
		}
	}
	if none := subLeversOf(skill.MetricKeyMedalExploit, prof, "fr"); none == nil || len(none) != 0 {
		t.Errorf("levier sans sous-levier : liste vide non nulle attendue, reçu %#v", none)
	}
}

// Une mesure que les seuils classent « à travailler » passe avant une non classée, même mieux positionnée, et
// porte son genre.
func TestSubLeversOf_LaMesureClasseParLesSeuilsPasseAvant(t *testing.T) {
	pos := func(v float64) *float64 { return &v }
	meas := func(key string, p float64) playerdims.Measure {
		return playerdims.Measure{Def: playerdims.MeasureDef{Key: key}, Position: pos(p)}
	}
	flagged := meas(playerdims.MeasureRevengeKills, 30)
	prof := playerdims.Profile{
		Dimensions: []playerdims.Dimension{{Key: playerdims.DimDuels, Measures: []playerdims.Measure{
			meas(playerdims.MeasureShieldlessKills, 10), flagged, meas(playerdims.MeasureFirstBloodBalance, 20),
		}}},
		ToImprove: []playerdims.Highlight{{Measure: flagged, Kind: playerdims.HighlightTrend}},
	}
	got := subLeversOf(skill.MetricKeyKillsVsExpected, prof, "fr")
	if len(got) != 3 || got[0].Key != playerdims.MeasureRevengeKills || got[0].ToImproveKind != "trend" ||
		got[1].Key != playerdims.MeasureShieldlessKills || got[1].ToImproveKind != "" {
		t.Fatalf("sous-leviers = %+v, attendu la mesure classée d'abord", got)
	}
}
