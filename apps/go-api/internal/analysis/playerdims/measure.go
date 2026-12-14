package playerdims

import (
	"sort"

	"levelup/go-api/internal/analysis"
)

// Measure est le résultat d'une mesure pour le joueur sur la fenêtre.
type Measure struct {
	Def MeasureDef
	// Value est la moyenne, sur les matchs mesurés du joueur, de sa valeur par match.
	Value float64
	// Reference est la moyenne, sur ces mêmes matchs, de la valeur moyenne des autres joueurs humains.
	Reference    float64
	HasReference bool
	// Position est la position moyenne parmi les humains des mêmes matchs ; nil sous MinMatchesPerMeasure
	// matchs mesurés, ou sans match comparable.
	Position *float64
	// PreviousPosition est la position sur la fenêtre précédente, nil quand elle manque ou qu'elle compte
	// moins de MinMatchesPerMeasure matchs mesurés.
	PreviousPosition *float64
	// Matches est le nombre de matchs de la fenêtre où le joueur a la mesure.
	Matches int
}

// matchValues range les observations d'une mesure : match -> valeurs des humains (le joueur compris).
type matchValues map[string][]playerValue

type playerValue struct {
	xuid  string
	value float64
}

// index range les observations des humains par mesure puis par match, en ne gardant que les matchs de
// `keep`. Un bot n'entre jamais dans une population.
func index(obs []Observation, keep map[string]bool) map[string]matchValues {
	out := map[string]matchValues{}
	for _, o := range obs {
		if analysis.IsBot(o.XUID) || !keep[o.MatchID] {
			continue
		}
		mv := out[o.Key]
		if mv == nil {
			mv = matchValues{}
			out[o.Key] = mv
		}
		mv[o.MatchID] = append(mv[o.MatchID], playerValue{xuid: o.XUID, value: o.Value})
	}
	return out
}

// stats est le résumé d'une mesure sur un ensemble de matchs.
type stats struct {
	value, reference float64
	hasReference     bool
	position         *float64
	matches          int
}

// summarize calcule valeur, référence et position de `xuid` sur les matchs de `mv`.
func summarize(def MeasureDef, mv matchValues, xuid string) stats {
	var (
		s                     stats
		valueSum, refSum, pos float64
		refMatches, posMatch  int
	)
	// Ordre des matchs fixe : une somme de flottants dépend de l'ordre des termes.
	ids := make([]string, 0, len(mv))
	for id := range mv {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		mine, others, ok := split(mv[id], xuid)
		if !ok {
			continue
		}
		s.matches++
		valueSum += mine
		if len(others) > 0 {
			refSum += mean(others)
			refMatches++
		}
		population := append([]float64{mine}, others...)
		if p, ok := RankPosition(mine, population, def.HigherIsBetter); ok {
			pos += p
			posMatch++
		}
	}
	if s.matches == 0 {
		return s
	}
	s.value = valueSum / float64(s.matches)
	if refMatches > 0 {
		s.reference, s.hasReference = refSum/float64(refMatches), true
	}
	if posMatch > 0 {
		p := pos / float64(posMatch)
		s.position = &p
	}
	return s
}

// split sépare la valeur du joueur de celles des autres ; ok est faux quand le joueur n'a pas la mesure.
func split(vals []playerValue, xuid string) (mine float64, others []float64, ok bool) {
	for _, v := range vals {
		if v.xuid == xuid {
			mine, ok = v.value, true
			continue
		}
		others = append(others, v.value)
	}
	return mine, others, ok
}

func mean(vals []float64) float64 {
	sum := 0.0
	for _, v := range vals {
		sum += v
	}
	return sum / float64(len(vals))
}

// buildMeasure assemble la mesure du joueur : fenêtre courante et, pour la tendance, fenêtre précédente.
func buildMeasure(def MeasureDef, cur, prev matchValues, xuid string) (Measure, bool) {
	c := summarize(def, cur, xuid)
	if c.matches == 0 {
		return Measure{}, false
	}
	m := Measure{Def: def, Value: c.value, Reference: c.reference, HasReference: c.hasReference, Matches: c.matches}
	if c.matches >= MinMatchesPerMeasure {
		m.Position = c.position
		if p := summarize(def, prev, xuid); p.matches >= MinMatchesPerMeasure {
			m.PreviousPosition = p.position
		}
	}
	return m, true
}
