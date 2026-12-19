package teammates

import "levelup/go-api/internal/domain"

// WithMapThumbURL injecte le résolveur d'URL de la vignette de carte de l'historique des synergies
// de l'escouade. Le câblage ne le fournit que si le titre déclare la capability `map.derived_images` ;
// sans injection, aucune ligne ne porte de vignette.
func (s *TeammatesService) WithMapThumbURL(fn domain.MapThumbURLFunc) *TeammatesService {
	s.mapThumb = fn
	return s
}

// attachSquadMapThumbs pose la vignette sur chaque ligne de l'historique de l'escouade. Les lignes de
// l'historique sont dédoublonnées par match : l'identifiant de carte se retrouve par MatchID dans les
// lignes sources. Sans résolveur : no-op.
func attachSquadMapThumbs(history []domain.SquadMatchHistoryRow, src []domain.SquadMatchRow, fn domain.MapThumbURLFunc) {
	if fn == nil || len(history) == 0 {
		return
	}
	mapByMatch := make(map[string]string, len(src))
	for _, m := range src {
		mapByMatch[m.MatchID] = m.MapID
	}
	for i := range history {
		history[i].MapThumbURL = fn.Ptr(mapByMatch[history[i].MatchID])
	}
}
