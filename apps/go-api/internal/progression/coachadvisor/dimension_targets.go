package coachadvisor

import (
	"sort"

	"levelup/go-api/internal/analysis/playerdims"
)

// DimensionTargets rend les métriques et les composantes de note des modèles qui font progresser une
// dimension du profil : celles des mesures de la dimension dans la table des objectifs du coach
// (measureTargets). L'orientation et les suggestions d'escouade s'appuient sur cette table, pas sur une
// seconde. Listes triées, sans doublon ; vides pour une dimension inconnue ou sans mesure proposable.
func DimensionTargets(dimension string) (metrics, components []string) {
	mSeen, cSeen := map[string]bool{}, map[string]bool{}
	for _, def := range playerdims.Catalog() {
		if string(def.Dimension) != dimension {
			continue
		}
		tgt, ok := measureTargets[def.Key]
		if !ok {
			continue
		}
		metric := tgt.metric
		if metric == "" {
			metric = def.Key
		}
		if !mSeen[metric] {
			mSeen[metric] = true
			metrics = append(metrics, metric)
		}
		if tgt.component != "" && !cSeen[tgt.component] {
			cSeen[tgt.component] = true
			components = append(components, tgt.component)
		}
	}
	sort.Strings(metrics)
	sort.Strings(components)
	return metrics, components
}
