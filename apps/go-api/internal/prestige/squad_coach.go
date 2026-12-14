package prestige

// squad_coach.go : biais des suggestions d'objectifs d'escouade vers la dimension à travailler de
// l'escouade (squad_dimensions.go). Le raccord dimension -> modèles vient du coach personnel
// (Deps.DimensionTargets) : une seule table pour les deux.

// templateServesDimension dit si un modèle fait progresser une dimension, d'après la table du coach : sa
// métrique est l'une de celles de la dimension, ou il cible l'une de ses composantes de note.
func templateServesDimension(t Template, metrics, components []string) bool {
	for _, m := range metrics {
		if t.Metric == m {
			return true
		}
	}
	for _, c := range components {
		for _, tc := range t.LUSRComponents {
			if tc == c {
				return true
			}
		}
	}
	return false
}

// BiasTemplatesByDimension place en tête les modèles qui font progresser la dimension à travailler, dans
// l'ordre d'origine, puis les autres dans l'ordre d'origine. Sans métrique ni composante (aucune dimension
// à travailler), la liste est rendue inchangée.
func BiasTemplatesByDimension(templates []Template, metrics, components []string) []Template {
	if len(metrics) == 0 && len(components) == 0 {
		return templates
	}
	matched := make([]Template, 0, len(templates))
	rest := make([]Template, 0, len(templates))
	for _, t := range templates {
		if templateServesDimension(t, metrics, components) {
			matched = append(matched, t)
		} else {
			rest = append(rest, t)
		}
	}
	return append(matched, rest...)
}
