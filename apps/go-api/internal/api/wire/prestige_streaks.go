package wire

import (
	"context"
	"errors"

	"levelup/go-api/internal/ctxkeys"
	platform_duckdb "levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/prestige"
	"levelup/go-api/internal/progression/streaks"
)

// streakLister lit les séries d'un joueur (slug) sur un titre.
type streakLister func(ctx context.Context, playerSlug, titleSlug string) ([]streaks.Streak, error)

// streakMultiplierSource implémente prestige.StreakMultiplierSource : le multiplicateur est celui que le
// parcours affiche (streaks.BestMultiplier), lu sur la base du joueur crédité, pas sur celle du service.
type streakMultiplierSource struct {
	list streakLister
}

var _ prestige.StreakMultiplierSource = streakMultiplierSource{}

// newStreakMultiplierSource lit les séries dans le PlayerDB que `resolve` donne pour le joueur.
func newStreakMultiplierSource(resolve PlayerResolver) streakMultiplierSource {
	return streakMultiplierSource{list: func(ctx context.Context, playerSlug, titleSlug string) ([]streaks.Streak, error) {
		// resolve choisit le PlayerDB du titre de la requête : le titre du crédit s'y substitue.
		pdb, err := resolve(ctxkeys.WithTitleSlug(ctx, titleSlug), playerSlug)
		if err != nil {
			return nil, err
		}
		if pdb == nil || pdb.Player == nil || pdb.XUID == "" {
			return nil, errors.New("player db or xuid unavailable")
		}
		return platform_duckdb.NewPlayerProgressionStore(pdb).ListStreaks(ctx, titleSlug)
	}}
}

// StreakMultiplier rend 1 avec l'erreur quand les séries ne se lisent pas.
func (s streakMultiplierSource) StreakMultiplier(ctx context.Context, userID, titleSlug string) (float64, error) {
	list, err := s.list(ctx, userID, titleSlug)
	if err != nil {
		return 1, err
	}
	return streaks.BestMultiplier(list), nil
}
