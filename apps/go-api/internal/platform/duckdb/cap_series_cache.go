package duckdb

import (
	"context"
	"slices"

	"levelup/go-api/internal/port"
)

// cap_series_cache.go — LA SÉRIE D'UN CAP, gardée par joueur suivi.
//
// L'onglet Progresser relit, à chaque ouverture, toutes les familles de mesures des matchs depuis le départ du
// cap (de 10 ms pour deux mois de tableau des scores à plus de 350 ms pour douze mois avec les familles de film
// ouvertes, mesuré par BenchmarkCapSeries dans profilerepo). Les règles sont celles des autres lectures du
// joueur (ADR 0036, I3) : TTL court en filet, retrait par [InvalidatePlayerReadCaches] en fin de
// synchronisation, jamais de valeur gardée sur une lecture en échec (la mesure du cap refuse une famille
// illisible, elle ne rend pas une série sur moins de mesures).

// capSeriesReadCache : une variante par cap, son état et la borne de sa lecture.
var capSeriesReadCache = newPlayerReadCache("cap_series_cache", slices.Clone[[]float64])

// CapSeriesCache implémente [port.CapSeriesCache] pour un joueur résolu.
type CapSeriesCache struct{ scope playerCacheScope }

var _ port.CapSeriesCache = (*CapSeriesCache)(nil)

// NewCapSeriesCache lie le cache au joueur `pdb`.
func NewCapSeriesCache(pdb *PlayerDB) *CapSeriesCache { return &CapSeriesCache{scope: scopeOf(pdb)} }

// Load rend une copie de la série gardée pour `variant`, ou la lit par `load`.
func (c *CapSeriesCache) Load(ctx context.Context, variant string, load func(context.Context) ([]float64, error)) ([]float64, error) {
	return capSeriesReadCache.load(ctx, c.scope, variant, load)
}
