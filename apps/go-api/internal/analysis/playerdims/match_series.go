package playerdims

import "sort"

// IsDimension dit si `key` est la clé d'une des six dimensions.
func IsDimension(key string) bool {
	for _, d := range AllDimensions() {
		if string(d) == key {
			return true
		}
	}
	return false
}

// DimensionMatchValues rend, pour chaque match de in.Current où la dimension a une position, la moyenne des
// positions du joueur sur les mesures de la dimension (hors mesures de style), du plus ancien au plus récent
// (à égalité d'instant, par identifiant de match). La position d'une mesure dans un match est celle de
// summarize : rang parmi les humains qui ont la mesure, 100 pour le meilleur. Un match sans comparaison
// (moins de MinPopulation joueurs ayant la mesure) ou sans mesure de la dimension n'a pas de valeur : il
// n'apparaît pas, jamais comme un zéro. Aucun minimum de matchs : la série sert un suivi dans le temps, pas
// un niveau publié.
func DimensionMatchValues(in Input, dim DimensionKey) []float64 {
	cur := index(in.Observations, matchSet(in.Current))
	refs := append([]MatchRef(nil), in.Current...)
	sort.SliceStable(refs, func(i, j int) bool {
		if !refs[i].StartedAt.Equal(refs[j].StartedAt) {
			return refs[i].StartedAt.Before(refs[j].StartedAt)
		}
		return refs[i].MatchID < refs[j].MatchID
	})
	var out []float64
	for _, ref := range refs {
		var positions []float64
		for _, def := range in.Defs {
			if def.Dimension != dim || def.Style {
				continue
			}
			mine, others, ok := split(cur[def.Key][ref.MatchID], in.XUID)
			if !ok {
				continue
			}
			if p, ok := RankPosition(mine, append([]float64{mine}, others...), def.HigherIsBetter); ok {
				positions = append(positions, p)
			}
		}
		if len(positions) > 0 {
			out = append(out, mean(positions))
		}
	}
	return out
}
