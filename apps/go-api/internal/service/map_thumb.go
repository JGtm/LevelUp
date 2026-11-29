package service

import (
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/legacymatch"
)

// WithMapThumbURL injecte le résolveur d'URL de la vignette de carte des lignes d'historique
// (Explorateur, Carrière, recherche par joueur). Le câblage ne le fournit que si le titre déclare la
// capability `map.derived_images` ; sans injection, aucune ligne ne porte de vignette.
func (s *MatchHistoryService) WithMapThumbURL(fn domain.MapThumbURLFunc) *MatchHistoryService {
	s.mapThumb = fn
	return s
}

// WithMapThumbURL injecte le résolveur d'URL de la vignette de carte des matchs de la session
// (et de la session comparée). Sans injection, aucune ligne ne porte de vignette.
func (s *SessionPageService) WithMapThumbURL(fn domain.MapThumbURLFunc) *SessionPageService {
	s.mapThumb = fn
	return s
}

// attachSessionMapThumbs pose la vignette sur chaque ligne de session. `rows` est la projection 1:1,
// dans le même ordre, de `src` (buildSessionDetailRows n'écarte aucune ligne). Sans résolveur : no-op.
func attachSessionMapThumbs(rows []domain.SessionDetailMatchRow, src []legacymatch.StatsMatchRow, fn domain.MapThumbURLFunc) {
	if fn == nil || len(rows) != len(src) {
		return
	}
	for i := range rows {
		rows[i].MapThumbURL = fn.Ptr(src[i].MapID)
	}
}
