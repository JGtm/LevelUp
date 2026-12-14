package playerdims

import (
	"math"
	"sort"
)

// Dimension regroupe les mesures présentes d'une dimension.
type Dimension struct {
	Key DimensionKey
	// Position est la moyenne des positions des mesures positionnées ; nil quand aucune ne l'est.
	Position *float64
	// PreviousPosition est la moyenne des positions, sur la fenêtre précédente, des mesures qui en ont une
	// (nil quand aucune n'en a).
	PreviousPosition *float64
	Measures         []Measure
}

// HighlightKind dit pourquoi une mesure est retenue : son niveau, ou son évolution.
type HighlightKind string

// Raisons d'un point fort ou d'un point à travailler.
const (
	HighlightLevel HighlightKind = "level"
	HighlightTrend HighlightKind = "trend"
)

// Highlight est une mesure retenue comme point fort ou à travailler.
type Highlight struct {
	Measure Measure
	Kind    HighlightKind
}

// Profile est le profil du joueur par dimensions.
type Profile struct {
	// Dimensions ne contient que les dimensions qui ont au moins une mesure présente, dans l'ordre de
	// AllDimensions.
	Dimensions []Dimension
	// Strengths et ToImprove portent au plus MaxHighlightsPerSide mesures chacun, les plus éloignées de
	// MedianPosition d'abord ; une liste vide est un résultat valide.
	Strengths []Highlight
	ToImprove []Highlight
	// Type est la dimension la plus haute ; HasType est faux quand aucune dimension n'est positionnée.
	Type    DimensionKey
	HasType bool
}

// Input réunit ce que Build consomme.
type Input struct {
	// XUID est le joueur décrit.
	XUID string
	// Current et Previous sont les matchs du joueur sur la fenêtre et sur la fenêtre précédente de même
	// durée (vide : pas de tendance).
	Current  []MatchRef
	Previous []MatchRef
	// Observations porte les valeurs du joueur et des autres joueurs des matchs de Current et de Previous.
	Observations []Observation
	// Defs sont les mesures que le titre sait produire.
	Defs []MeasureDef
}

// Build calcule le profil du joueur : mesures, dimensions, points forts et à travailler, profil type.
func Build(in Input) Profile {
	cur := index(in.Observations, matchSet(in.Current))
	prev := index(in.Observations, matchSet(in.Previous))
	byDim := map[DimensionKey][]Measure{}
	for _, def := range in.Defs {
		if m, ok := buildMeasure(def, cur[def.Key], prev[def.Key], in.XUID); ok {
			byDim[def.Dimension] = append(byDim[def.Dimension], m)
		}
	}
	var p Profile
	for _, key := range AllDimensions() {
		if ms := byDim[key]; len(ms) > 0 {
			p.Dimensions = append(p.Dimensions, buildDimension(key, ms))
		}
	}
	p.Strengths, p.ToImprove = highlights(p.Dimensions)
	p.Type, p.HasType = profileType(p.Dimensions)
	return p
}

func matchSet(refs []MatchRef) map[string]bool {
	out := make(map[string]bool, len(refs))
	for _, r := range refs {
		out[r.MatchID] = true
	}
	return out
}

func buildDimension(key DimensionKey, ms []Measure) Dimension {
	d := Dimension{Key: key, Measures: ms}
	var cur, prev []float64
	for _, m := range ms {
		if m.Position == nil || m.Def.Style {
			continue
		}
		cur = append(cur, *m.Position)
		if m.PreviousPosition != nil {
			prev = append(prev, *m.PreviousPosition)
		}
	}
	if len(cur) > 0 {
		v := mean(cur)
		d.Position = &v
	}
	if len(prev) > 0 {
		v := mean(prev)
		d.PreviousPosition = &v
	}
	return d
}

// profileType rend la dimension la plus haute ; à égalité, la première dans l'ordre de AllDimensions.
func profileType(dims []Dimension) (DimensionKey, bool) {
	var (
		best  DimensionKey
		bestV = math.Inf(-1)
		found bool
	)
	for _, d := range dims {
		if d.Position != nil && *d.Position > bestV {
			best, bestV, found = d.Key, *d.Position, true
		}
	}
	return best, found
}

// highlights range les mesures positionnées en points forts et à travailler. Chaque mesure figure au plus
// une fois : son niveau l'emporte sur son évolution.
func highlights(dims []Dimension) (strengths, toImprove []Highlight) {
	for _, d := range dims {
		for _, m := range d.Measures {
			if m.Position == nil || m.Def.Style {
				continue
			}
			switch kind, strong, ok := classify(m); {
			case !ok:
			case strong:
				strengths = append(strengths, Highlight{Measure: m, Kind: kind})
			default:
				toImprove = append(toImprove, Highlight{Measure: m, Kind: kind})
			}
		}
	}
	return topHighlights(strengths), topHighlights(toImprove)
}

// classify dit si une mesure positionnée est un point fort (strong) ou à travailler, et pourquoi.
func classify(m Measure) (kind HighlightKind, strong, ok bool) {
	pos := *m.Position
	switch {
	case pos >= StrengthThreshold:
		return HighlightLevel, true, true
	case pos <= WeaknessThreshold:
		return HighlightLevel, false, true
	}
	if m.PreviousPosition == nil {
		return "", false, false
	}
	delta := pos - *m.PreviousPosition
	switch {
	case delta >= TrendThreshold:
		return HighlightTrend, true, true
	case delta <= -TrendThreshold:
		return HighlightTrend, false, true
	}
	return "", false, false
}

// topHighlights garde les MaxHighlightsPerSide mesures les plus éloignées de MedianPosition ; à distance
// égale, l'ordre des clés rend le résultat stable.
func topHighlights(hs []Highlight) []Highlight {
	sort.SliceStable(hs, func(i, j int) bool {
		di, dj := math.Abs(*hs[i].Measure.Position-MedianPosition), math.Abs(*hs[j].Measure.Position-MedianPosition)
		if di != dj {
			return di > dj
		}
		return hs[i].Measure.Def.Key < hs[j].Measure.Def.Key
	})
	if len(hs) > MaxHighlightsPerSide {
		hs = hs[:MaxHighlightsPerSide]
	}
	return hs
}
