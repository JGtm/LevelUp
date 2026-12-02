package wire

import (
	"levelup/go-api/internal/assets/static"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/platform/duckdb"
)

// mapThumbURLFor rend le résolveur d'URL de vignette de carte du titre du joueur, ou nil quand le
// titre ne déclare pas la capability `map.derived_images` (le champ `map_thumb_url` est alors omis).
// Source unique du câblage des trois services qui listent des cartes (historique, session, escouade).
func (r *ServiceRegistry) mapThumbURLFor(pdb *duckdb.PlayerDB) domain.MapThumbURLFunc {
	if !r.capabilitiesForPDB(pdb).Has(games.CapMapDerivedImages) {
		return nil
	}
	slug := pdb.TitleSlug
	return func(mapID string) string { return static.MapThumbURL(slug, mapID) }
}
