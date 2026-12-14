package prestige

import "context"

// service_direction.go — lectures du service qui dépendent du sens de la cible.

// targetPercentile rend la part de la population que la cible DÉPASSE en difficulté : pour une cible « au
// plus », la part des joueurs dont la moyenne est au-dessus de la cible (le fournisseur compte ceux qui sont
// en dessous). Le plafond du palier lit la même grandeur pour les deux sens.
func (s *service) targetPercentile(ctx context.Context, titleSlug, metric string, target float64) (float64, int, error) {
	pop, size, err := s.deps.BaselineProvider.PopulationPercentile(ctx, titleSlug, metric, target)
	if err == nil && size > 0 && MetricDirection(metric).AtMost() {
		pop = 1 - pop
	}
	return pop, size, err
}
