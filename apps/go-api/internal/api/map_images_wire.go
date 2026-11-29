package api

// map_images_wire.go — fermeture qui obtient les octets de l'image publiée d'une carte pour les
// kinds dérivés (grande image, vignette) du cache d'assets. Elle vit ici et non dans internal/assets
// (cycle assets -> haloadapter) ; server_apiv1.go ne fait que l'appeler.

import (
	"context"
	"fmt"

	"levelup/go-api/internal/assets"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
)

// mapImageSource lit l'image publiée d'une carte avec des jetons donnés (haloadapter.Provider).
type mapImageSource interface {
	FetchMapImage(ctx context.Context, mapID, versionID string, grande bool) ([]byte, error)
}

// mapImageBytesFetcher construit le fetcher d'octets d'image de carte. Un titre qui ne déclare pas
// la capability `map.derived_images` ne déclenche AUCUN appel : (nil, nil), donc ErrNotFound côté
// cache. Sinon les jetons viennent du pool (tokens) et sourceWith lit l'image avec eux.
func mapImageBytesFetcher(
	tokens assets.TokenProvider,
	sourceWith func(*domain.HaloTokens) mapImageSource,
	capsFor func(titleID string) games.CapabilityMap,
) assets.MapImageBytesFetcher {
	return func(ctx context.Context, titleID, mapID, versionID string, grande bool) ([]byte, error) {
		if !capsFor(titleID).Has(games.CapMapDerivedImages) {
			return nil, nil
		}
		t, err := tokens(ctx)
		if err != nil {
			return nil, fmt.Errorf("jetons Halo indisponibles pour l'image de carte : %w", err)
		}
		return sourceWith(t).FetchMapImage(ctx, mapID, versionID, grande)
	}
}
