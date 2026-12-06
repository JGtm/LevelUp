// services_stats.go : interfaces des services des statistiques, des coéquipiers, des séries temporelles et
// des tendances.

package port

import (
	"context"

	"levelup/go-api/internal/domain"
)

// StatsService construit la page Stats/Séries.
type StatsService interface {
	GetPage(ctx context.Context, req domain.StatsQueryRequest) (domain.StatsPageResponse, error)
}

// TeammatesService construit la page Coéquipiers.
type TeammatesService interface {
	GetPage(ctx context.Context, playerXUID string, req domain.TeammatesQueryRequest) (domain.TeammatesPageResponse, error)
	// CompositionSessions rend les sessions de la composition (joueur principal +
	// coéquipiers désignés) et la plus récente : les MÊMES valeurs que
	// composition_sessions et latest_composition_session de GetPage pour la même
	// composition et la même option composition exacte, sans calculer la page (lot
	// perf L4b, 2026-09-23). Sans coéquipier : les sessions escouade du joueur
	// principal, et une dernière session vide — comme GetPage.
	CompositionSessions(ctx context.Context, playerXUID string, teammates []string, exact bool) ([]domain.CompositionSessionEntry, string, error)
}

// TimeseriesService construit la page Séries temporelles.
type TimeseriesService interface {
	GetPage(ctx context.Context, req domain.TimeseriesQueryRequest) (domain.TimeseriesPageResponse, error)
}

// TrendsService construit la page Tendances.
type TrendsService interface {
	GetPage(ctx context.Context, req domain.TrendsQueryRequest) (domain.TrendsPageResponse, error)
}

// SquadTrendsService construit la vue Escouade de la page Tendances pour la composition
// demandée (xuid du joueur principal fourni par la fabrique).
type SquadTrendsService interface {
	GetSquadTrends(ctx context.Context, playerXUID string, req domain.TrendsQueryRequest) (domain.TrendsPageResponse, error)
}
