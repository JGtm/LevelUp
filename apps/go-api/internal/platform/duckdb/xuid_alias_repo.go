package duckdb

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// XuidAliasRepo lit les alias xuid -> gamertag de la base partagée d'un titre (`xuid_aliases`, lecture seule,
// sur une connexion déjà ouverte). Aucun appel réseau : il ne connaît que les joueurs déjà croisés.
type XuidAliasRepo struct {
	shared *sql.DB
}

// NewXuidAliasRepo crée le dépôt sur la base partagée déjà ouverte du titre.
func NewXuidAliasRepo(shared *sql.DB) *XuidAliasRepo { return &XuidAliasRepo{shared: shared} }

// XUIDsByGamertags rend, pour chaque gamertag connu, son xuid, indexé par le gamertag en minuscules. La casse est
// ignorée ; si plusieurs xuid portent le même gamertag, le plus récemment vu l'emporte. Un gamertag vide ou
// inconnu est absent du résultat.
func (r *XuidAliasRepo) XUIDsByGamertags(ctx context.Context, gamertags []string) (map[string]string, error) {
	seen := make(map[string]bool, len(gamertags))
	args := make([]any, 0, len(gamertags))
	for _, g := range gamertags {
		k := strings.ToLower(strings.TrimSpace(g))
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		args = append(args, k)
	}
	out := make(map[string]string, len(args))
	if len(args) == 0 {
		return out, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	q := `SELECT lower(gamertag), xuid FROM xuid_aliases WHERE lower(gamertag) IN (?` +
		strings.Repeat(",?", len(args)-1) + `) ORDER BY last_seen DESC NULLS LAST`
	rows, err := r.shared.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("lecture xuid_aliases: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var gt, xuid string
		if err := rows.Scan(&gt, &xuid); err != nil {
			return nil, fmt.Errorf("lecture xuid_aliases: %w", err)
		}
		if _, ok := out[gt]; !ok && xuid != "" {
			out[gt] = xuid
		}
	}
	return out, rows.Err()
}
