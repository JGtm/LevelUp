package duckdb

// role_timeline_revs.go — les deux lectures du RATTRAPAGE des rôles dans le temps
// (`levelup backfill-role-timeline`) et de leur projection post-sync, sur une base partagée déjà
// ouverte par l'appelant.

import (
	"context"
	"database/sql"
	"fmt"

	"levelup/go-api/internal/domain"
)

// LireTableauFinal lit le tableau des scores FINAL d'un match (Q12, lignes sans nom), celui que lit
// le badge de fin de match : la projection des rôles le joint au film pour que sa dernière tranche
// égale le badge. Le jeu de médailles d'élimination parfaite est celui du titre.
func LireTableauFinal(ctx context.Context, db *sql.DB, titleSlug, matchID string) ([]domain.ScoreboardRaw, error) {
	q := resolvePerfectKillClause(Q12MatchScoreboard, "medal_name_id", titleSlug)
	rows, err := db.QueryContext(ctx, q, matchID, matchID, matchID, matchID)
	if err != nil {
		return nil, fmt.Errorf("tableau final %s: %w", matchID, err)
	}
	defer rows.Close()
	var out []domain.ScoreboardRaw
	for rows.Next() {
		s, err := scanScoreboardRow(rows)
		if err != nil {
			return nil, fmt.Errorf("tableau final %s, scan: %w", matchID, err)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// qRoleTimelineRevs : la révision du calcul de la passe retenue de chaque match.
const qRoleTimelineRevs = `
SELECT r.match_id, r.calc_rev
FROM match_role_timeline_latest r
WHERE r.row_kind = 'match'`

// ReadRoleTimelineRevs rend, pour chaque match qui a une passe, la révision du calcul qui l'a écrite :
// la clé de reprise du rattrapage. Table absente (base pas encore migrée, lue en --dry-run) : carte
// vide, chaque match est à projeter.
func ReadRoleTimelineRevs(ctx context.Context, db *sql.DB) (map[string]int, error) {
	out := map[string]int{}
	rows, err := db.QueryContext(ctx, qRoleTimelineRevs)
	if err != nil {
		if isTableNotFoundErr(err) {
			return out, nil
		}
		return nil, fmt.Errorf("révisions des rôles: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var rev int
		if err := rows.Scan(&id, &rev); err != nil {
			return nil, fmt.Errorf("révisions des rôles, scan: %w", err)
		}
		out[id] = rev
	}
	return out, rows.Err()
}
