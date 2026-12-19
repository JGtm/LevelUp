package port

import (
	"context"
	"errors"
	"time"

	"levelup/go-api/internal/domain"
)

// PlayerAscensionService assemble le profil par dimensions d'un joueur (page Ascension).
type PlayerAscensionService interface {
	// Profile rend le profil du joueur `playerSlug` sur la fenêtre `window` ("30d", "90d", "season", "12m" ;
	// vide = "90d"). Une fenêtre inconnue rend ErrAscensionWindow. Les libellés suivent la langue du contexte.
	Profile(ctx context.Context, playerSlug, window string, now time.Time) (*domain.AscensionProfile, error)
	// ProfileInScope rend le même profil calculé sur les seuls matchs du périmètre `scope` ("all", "ranked",
	// "social" ; vide = "all"). Un périmètre inconnu rend ErrAscensionScope. Profile lit toujours "all".
	ProfileInScope(ctx context.Context, playerSlug, window, scope string, now time.Time) (*domain.AscensionProfile, error)
}

// ErrAscensionWindow : la fenêtre demandée n'est pas l'une de "30d", "90d", "season", "12m".
var ErrAscensionWindow = errors.New("ascension: fenêtre inconnue")

// ErrAscensionScope : le périmètre demandé n'est pas l'un de "all", "ranked", "social".
var ErrAscensionScope = errors.New("ascension: perimetre inconnu")
