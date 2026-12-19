package port

import (
	"context"

	"levelup/go-api/internal/analysis/roletimeline"
)

// RoleTimelineRepository — les RÔLES MVP ET LVP DANS LE TEMPS, lus de la vue
// `match_role_timeline_latest` seulement (ADR 0026), bornés par la liste des matchs (ADR 0036).
//
// Implémenté par internal/platform/duckdb.RoleTimelineRepo, câblé sous `film.role_timeline`. Table
// absente : games.ErrCapabilityNotSupported.
type RoleTimelineRepository interface {
	// LoadRoleTime rend le temps par rôle des joueurs `xuids` (tous quand la liste est vide) sur un
	// lot de matchs. Un match absent du résultat n'est pas mesuré : il ne se lit jamais comme zéro.
	LoadRoleTime(ctx context.Context, matchIDs []string, xuids []string) (map[string]map[string]roletimeline.PlayerTime, error)
	// LoadRolePasses rend, pour chaque match de `matchIDs` qui a une passe retenue, si cette passe est mesurée.
	// Un match absent du résultat n'a aucune passe (pas de film, ou film pas encore lu).
	LoadRolePasses(ctx context.Context, matchIDs []string) (map[string]bool, error)
	// LoadMatchRoles rend la passe retenue d'UN match (tranches et temps par joueur), mesurée ou non.
	// ErrNotFound : aucune passe (match sans film, ou pas encore projeté).
	LoadMatchRoles(ctx context.Context, matchID string) (roletimeline.MatchRoles, error)
}
