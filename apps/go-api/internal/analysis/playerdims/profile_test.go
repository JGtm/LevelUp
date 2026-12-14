package playerdims

import (
	"fmt"
	"testing"
	"time"
)

const me = "xuid(me)"

var t0 = time.Date(2026, 6, 1, 20, 0, 0, 0, time.UTC)

// seed produit n matchs (préfixe `prefix`), le joueur valant mine(i) et trois adversaires others(i).
type seed struct {
	prefix string
	key    string
	n      int
	mine   func(i int) float64
	others func(i int) []float64
}

func (s seed) build() ([]MatchRef, []Observation) {
	var refs []MatchRef
	var obs []Observation
	for i := 0; i < s.n; i++ {
		id := fmt.Sprintf("%s-%d", s.prefix, i)
		refs = append(refs, MatchRef{MatchID: id, StartedAt: t0.Add(time.Duration(i) * time.Hour)})
		obs = append(obs, Observation{MatchID: id, XUID: me, Key: s.key, Value: s.mine(i)})
		for j, v := range s.others(i) {
			obs = append(obs, Observation{MatchID: id, XUID: fmt.Sprintf("xuid(o%d)", j), Key: s.key, Value: v})
		}
	}
	return refs, obs
}

func constant(v float64) func(int) float64 { return func(int) float64 { return v } }
func constants(v ...float64) func(int) []float64 {
	return func(int) []float64 { return append([]float64(nil), v...) }
}

func def(key string, dim DimensionKey, higher bool) MeasureDef {
	return MeasureDef{Key: key, Dimension: dim, HigherIsBetter: higher, Unit: UnitCount, Source: SourceAll}
}

func buildOne(s seed, d MeasureDef) Profile {
	refs, obs := s.build()
	return Build(Input{XUID: me, Current: refs, Observations: obs, Defs: []MeasureDef{d}})
}

func onlyMeasure(t *testing.T, p Profile) Measure {
	t.Helper()
	if len(p.Dimensions) != 1 || len(p.Dimensions[0].Measures) != 1 {
		t.Fatalf("une dimension et une mesure attendues, reçu %+v", p.Dimensions)
	}
	return p.Dimensions[0].Measures[0]
}

func TestBuild_ValeurReferenceEtPosition(t *testing.T) {
	p := buildOne(seed{"a", "k", 25, constant(10), constants(5, 5, 5)}, def("k", DimShooting, true))
	m := onlyMeasure(t, p)
	if m.Value != 10 || !m.HasReference || m.Reference != 5 || m.Matches != 25 {
		t.Fatalf("valeur/référence/matchs = %v/%v/%d", m.Value, m.Reference, m.Matches)
	}
	if m.Position == nil || !near(*m.Position, 100) {
		t.Fatalf("position = %v, voulu 100", m.Position)
	}
}

func TestBuild_MoinsEstMieuxEstInversee(t *testing.T) {
	// 100 dégâts par frag contre 200 chez les autres : le joueur est le meilleur.
	p := buildOne(seed{"a", "k", 25, constant(100), constants(200, 200, 200)}, def("k", DimShooting, false))
	if m := onlyMeasure(t, p); m.Position == nil || !near(*m.Position, 100) {
		t.Fatalf("position = %v, voulu 100 pour une mesure où moins est mieux", m.Position)
	}
}

func TestBuild_ExAequoAuRangMoyen_ZeroEstUnResultat(t *testing.T) {
	// Un joueur à zéro prise parmi des joueurs à zéro est médian : 50, jamais 0.
	p := buildOne(seed{"a", "k", 25, constant(0), constants(0, 0, 0)}, def("k", DimObjective, true))
	m := onlyMeasure(t, p)
	if m.Value != 0 || m.Position == nil || !near(*m.Position, 50) {
		t.Fatalf("valeur %v position %v, voulu 0 et 50", m.Value, m.Position)
	}
	if len(p.Strengths) != 0 || len(p.ToImprove) != 0 {
		t.Fatalf("une position médiane ne fait ni point fort ni point faible : %+v %+v", p.Strengths, p.ToImprove)
	}
}

func TestBuild_MesureSous20MatchsIgnoree(t *testing.T) {
	d := def("k", DimShooting, true)
	few := buildOne(seed{"a", "k", MinMatchesPerMeasure - 1, constant(10), constants(1, 1, 1)}, d)
	m := onlyMeasure(t, few)
	if m.Position != nil || m.Matches != MinMatchesPerMeasure-1 {
		t.Fatalf("sous le minimum : position %v matchs %d, voulu nil et %d", m.Position, m.Matches, MinMatchesPerMeasure-1)
	}
	if few.Dimensions[0].Position != nil || len(few.Strengths) != 0 || few.HasTypeOrNot() {
		t.Fatalf("une mesure sous le minimum n'entre ni dans la dimension ni dans les points forts : %+v", few)
	}
	enough := buildOne(seed{"a", "k", MinMatchesPerMeasure, constant(10), constants(1, 1, 1)}, d)
	if m := onlyMeasure(t, enough); m.Position == nil {
		t.Fatal("au minimum exact, la mesure a une position")
	}
}

// HasTypeOrNot rend vrai quand un profil type est posé.
func (p Profile) HasTypeOrNot() bool { return p.HasType }

func TestBuild_DimensionSansMesureRetiree(t *testing.T) {
	refs, obs := seed{"a", "k", 25, constant(10), constants(1, 1, 1)}.build()
	p := Build(Input{XUID: me, Current: refs, Observations: obs, Defs: []MeasureDef{
		def("k", DimShooting, true),
		def("absente", DimSurvival, true), // aucune observation : la dimension disparaît
	}})
	if len(p.Dimensions) != 1 || p.Dimensions[0].Key != DimShooting {
		t.Fatalf("seule la dimension Tir attendue, reçu %+v", p.Dimensions)
	}
}

func TestBuild_PositionDeDimensionEstLaMoyenneDesMesures(t *testing.T) {
	refsA, obsA := seed{"a", "hi", 25, constant(10), constants(1, 1, 1)}.build() // 100
	_, obsB := seed{"a", "mid", 25, constant(2), constants(1, 3, 4)}.build()     // 2 sur 4 : rang 3 -> 33,3
	p := Build(Input{XUID: me, Current: refsA, Observations: append(obsA, obsB...), Defs: []MeasureDef{
		def("hi", DimDuels, true), def("mid", DimDuels, true),
	}})
	pos := p.Dimensions[0].Position
	want := (100 + 100.0/3) / 2
	if pos == nil || !near(*pos, want) {
		t.Fatalf("position de dimension = %v, voulu %v", pos, want)
	}
}

func TestBuild_MesureDeStyleAUnePositionHorsDimensionEtPointsForts(t *testing.T) {
	d := def("k", DimDuels, true)
	d.Style = true
	p := buildOne(seed{"a", "k", 25, constant(10), constants(1, 1, 1)}, d)
	m := onlyMeasure(t, p)
	if m.Position == nil || !near(*m.Position, 100) || m.Value != 10 {
		t.Fatalf("mesure de style : position %v, valeur %v, voulu 100 et 10", m.Position, m.Value)
	}
	if p.Dimensions[0].Position != nil || p.HasType {
		t.Fatal("une mesure de style ne donne pas sa position à la dimension")
	}
	if len(p.Strengths) != 0 || len(p.ToImprove) != 0 {
		t.Fatalf("une mesure de style n'est jamais un point fort ou à travailler : %v %v", p.Strengths, p.ToImprove)
	}
}

func TestBuild_BotsIgnores(t *testing.T) {
	refs, obs := seed{"a", "k", 25, constant(10), constants(20, 20, 20)}.build()
	// Un bot à 1000 sur chaque match ne doit rien changer : le joueur reste dernier des humains.
	for _, r := range refs {
		obs = append(obs, Observation{MatchID: r.MatchID, XUID: "bid(1.0)", Key: "k", Value: 1000})
	}
	p := Build(Input{XUID: me, Current: refs, Observations: obs, Defs: []MeasureDef{def("k", DimShooting, true)}})
	if m := onlyMeasure(t, p); m.Position == nil || !near(*m.Position, 0) || m.Reference != 20 {
		t.Fatalf("position %v référence %v, voulu 0 et 20 sans le bot", m.Position, m.Reference)
	}
}

func TestBuild_MatchSansComparaisonNeDonnePasDeRang(t *testing.T) {
	// Joueur seul sur la mesure : une valeur, une référence absente, pas de position.
	p := buildOne(seed{"a", "k", 25, constant(10), constants()}, def("k", DimShooting, true))
	m := onlyMeasure(t, p)
	if m.Value != 10 || m.HasReference || m.Position != nil {
		t.Fatalf("joueur seul : valeur %v référence %v position %v", m.Value, m.HasReference, m.Position)
	}
}

func TestBuild_TroisPointsFortsAuPlusLesPlusEloignes(t *testing.T) {
	var refs []MatchRef
	var obs []Observation
	var defs []MeasureDef
	// Cinq mesures dont le joueur est 1er sur 2 à 5 joueurs : positions toutes à 100 -> départage par clé.
	// Pour varier les positions : rang du joueur parmi 5 selon la mesure.
	for i, rank := range []int{1, 2, 1, 2, 3} { // positions 100, 75, 100, 75, 50
		key := fmt.Sprintf("m%d", i)
		defs = append(defs, def(key, DimShooting, true))
		others := []float64{1, 2, 3, 4}
		mine := 10.0
		switch rank {
		case 2:
			mine = 3.5
		case 3:
			mine = 2.5
		}
		r, o := seed{"a", key, 25, constant(mine), constants(others...)}.build()
		refs, obs = r, append(obs, o...)
	}
	p := Build(Input{XUID: me, Current: refs, Observations: obs, Defs: defs})
	if len(p.Strengths) != MaxHighlightsPerSide {
		t.Fatalf("%d points forts, voulu %d", len(p.Strengths), MaxHighlightsPerSide)
	}
	got := []string{p.Strengths[0].Measure.Def.Key, p.Strengths[1].Measure.Def.Key, p.Strengths[2].Measure.Def.Key}
	want := []string{"m0", "m2", "m1"} // 100, 100 (départage par clé), puis 75
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("points forts = %v, voulu %v", got, want)
		}
	}
	if len(p.ToImprove) != 0 {
		t.Fatalf("aucun point faible attendu, reçu %+v", p.ToImprove)
	}
}

func TestBuild_PointsAAmeliorerEtSeuils(t *testing.T) {
	// Dernier sur quatre : position 0, point à travailler. Seuils inclusifs : 35 compte, 36 non.
	p := buildOne(seed{"a", "k", 25, constant(0), constants(1, 2, 3)}, def("k", DimSurvival, true))
	if len(p.ToImprove) != 1 || p.ToImprove[0].Kind != HighlightLevel || len(p.Strengths) != 0 {
		t.Fatalf("un point à travailler de niveau attendu : %+v / %+v", p.ToImprove, p.Strengths)
	}
	m := func(pos float64) Measure { return Measure{Position: &pos} }
	if _, strong, ok := classify(m(StrengthThreshold)); !ok || !strong {
		t.Error("65 est un point fort")
	}
	if _, _, ok := classify(m(StrengthThreshold - 0.1)); ok {
		t.Error("64,9 n'est ni fort ni faible sans tendance")
	}
	if _, strong, ok := classify(m(WeaknessThreshold)); !ok || strong {
		t.Error("35 est à travailler")
	}
}

func TestBuild_TendanceProgressionEtBaisse(t *testing.T) {
	// Cinq joueurs : fenêtre courante en milieu de tableau (50) ; précédente à 25 (progression) puis à 75 (baisse).
	build := func(prevMine float64) Profile {
		cur, o1 := seed{"c", "k", 25, constant(2.5), constants(1, 2, 3, 4)}.build() // rang 3 sur 5 : 50
		prev, o2 := seed{"p", "k", 25, constant(prevMine), constants(1, 2, 3, 4)}.build()
		return Build(Input{XUID: me, Current: cur, Previous: prev, Observations: append(o1, o2...),
			Defs: []MeasureDef{def("k", DimTeamplay, true)}})
	}
	up := build(1.5) // précédente : rang 4 sur 5 : 25
	if len(up.Strengths) != 1 || up.Strengths[0].Kind != HighlightTrend || len(up.ToImprove) != 0 {
		t.Fatalf("progression attendue : %+v / %+v", up.Strengths, up.ToImprove)
	}
	down := build(3.5) // précédente : rang 2 sur 5 : 75
	if len(down.ToImprove) != 1 || down.ToImprove[0].Kind != HighlightTrend || len(down.Strengths) != 0 {
		t.Fatalf("baisse attendue : %+v / %+v", down.Strengths, down.ToImprove)
	}
	if up.Dimensions[0].PreviousPosition == nil {
		t.Fatal("la position précédente de la dimension manque")
	}
}

func TestBuild_ProfilTypeEtEgalite(t *testing.T) {
	refs, o1 := seed{"a", "a", 25, constant(10), constants(1, 1, 1)}.build() // 100
	_, o2 := seed{"a", "b", 25, constant(10), constants(1, 1, 1)}.build()    // 100
	_, o3 := seed{"a", "c", 25, constant(0), constants(1, 1, 1)}.build()     // 0
	obs := append(append(o1, o2...), o3...)
	p := Build(Input{XUID: me, Current: refs, Observations: obs, Defs: []MeasureDef{
		def("c", DimShooting, true), def("b", DimTeamplay, true), def("a", DimDuels, true),
	}})
	if !p.HasType || p.Type != DimDuels {
		t.Fatalf("profil type = %q (%v), voulu duels : Duels précède Jeu d'équipe à égalité", p.Type, p.HasType)
	}
}

func TestBuild_SansObservationAucuneDimension(t *testing.T) {
	p := Build(Input{XUID: me, Defs: Catalog()})
	if len(p.Dimensions) != 0 || p.HasType {
		t.Fatalf("aucune observation : rien à servir, reçu %+v", p)
	}
}

func TestCatalog_CleUniqueEtDimensionConnue(t *testing.T) {
	known := map[DimensionKey]bool{}
	for _, d := range AllDimensions() {
		known[d] = true
	}
	seen := map[string]bool{}
	for _, d := range Catalog() {
		if seen[d.Key] {
			t.Errorf("clé en double : %s", d.Key)
		}
		seen[d.Key] = true
		if !known[d.Dimension] {
			t.Errorf("%s : dimension inconnue %q", d.Key, d.Dimension)
		}
	}
}
