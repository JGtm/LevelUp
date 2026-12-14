// Package service — sync_jobs_profile.go : recherche du profil d'un joueur pour un job de sync.
package service

import (
	"context"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// findPlayerProfile cherche, parmi les profils suivis, le premier dont le slug est playerSlug ; titles
// restreint la recherche aux profils de ces titres (aucun = tous). Un profil trouvé sans gamertag
// compte comme absent. Une base de profils illisible est rendue en port.SyncErrProfilesLoad, cause
// jointe (la couche HTTP la journalise).
func (s *SyncJobService) findPlayerProfile(playerSlug string, titles ...string) (domain.PlayerSummary, bool, error) {
	players, err := s.profiles.LoadPlayers(titles...)
	if err != nil {
		return domain.PlayerSummary{}, false, &port.SyncJobError{Kind: port.SyncErrProfilesLoad, Err: err}
	}
	for _, p := range players {
		if p.PlayerSlug == playerSlug {
			return p, p.Gamertag != "", nil
		}
	}
	return domain.PlayerSummary{}, false, nil
}

// syncTitle rend le titre d'une sync : celui de la requête quand le contexte en porte un, sinon celui du
// profil synchronisé (appel hors requête, le contexte ne porte alors aucun titre).
func syncTitle(ctx context.Context, p domain.PlayerSummary) string {
	if slug, ok := ctxkeys.TitleSlugIfSet(ctx); ok {
		return slug
	}
	if p.TitleSlug != "" {
		return p.TitleSlug
	}
	return ctxkeys.TitleSlug(ctx)
}
