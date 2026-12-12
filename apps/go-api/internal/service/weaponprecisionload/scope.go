package weaponprecisionload

import (
	"context"

	"levelup/go-api/internal/analysis/weaponprecision"
	"levelup/go-api/internal/games/canonical"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/legacymatch"
)

// ScopeFromCanonical range, dans l'ordre reçu, les matchs d'un périmètre de lignes canoniques : identifiant,
// début et nom de la carte dans la langue de la requête.
func ScopeFromCanonical(ctx context.Context, rows []canonical.PlayerMatchRow) []weaponprecision.ScopeMatch {
	loc := i18n.FromContext(ctx)
	out := make([]weaponprecision.ScopeMatch, 0, len(rows))
	for i := range rows {
		s := &rows[i].Summary
		out = append(out, weaponprecision.ScopeMatch{
			ID:       s.MatchID,
			MapLabel: s.Map.Text().Pick(loc),
			Start:    s.StartedAtUTC,
		})
	}
	return out
}

// ScopeFromStats range, dans l'ordre reçu, les matchs d'un périmètre de lignes de statistiques.
func ScopeFromStats(ctx context.Context, rows []legacymatch.StatsMatchRow) []weaponprecision.ScopeMatch {
	loc := i18n.FromContext(ctx)
	out := make([]weaponprecision.ScopeMatch, 0, len(rows))
	for i := range rows {
		out = append(out, weaponprecision.ScopeMatch{
			ID:       rows[i].MatchID,
			MapLabel: rows[i].MapName.Pick(loc),
			Start:    rows[i].StartTime,
		})
	}
	return out
}

// MatchIDs retourne les identifiants des matchs d'un périmètre, dans son ordre.
func MatchIDs(scope []weaponprecision.ScopeMatch) []string {
	ids := make([]string, len(scope))
	for i := range scope {
		ids[i] = scope[i].ID
	}
	return ids
}
