package port

import (
	"context"

	"levelup/go-api/internal/domain"
)

// CoachTrackingReader sert le suivi des propositions du coach d'un titre sur une période
// (domain.CoachTrackingPeriod…) : l'entonnoir, le découpage par mesure et le filtre d'atteignabilité, sur
// tous les joueurs suivis du titre. Lecture seule ; les libellés sont résolus dans la langue du contexte.
//
// Implémenté par le registre de services (api/wire), qui lit chaque base joueur par
// platform/duckdb.CollectCoachTracking.
type CoachTrackingReader interface {
	CoachTracking(ctx context.Context, titleSlug, period string) (domain.CoachTracking, error)
}
