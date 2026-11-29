// Package duckdb — objective_stats_repo.go : agrégat (SUM) des stats objectifs
// par joueur sur un ensemble de matchs, servi aux KPI « Objectifs » des pages
// Synthèse et Escouade (PLAN_V72_OBJECTIVE_STATS.md, P4).
package duckdb

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"levelup/go-api/internal/analysis/narrative"
	"levelup/go-api/internal/domain"
)

// ObjectiveStatsRepo lit shared.match_objective_stats_latest (vue append-only) sur
// le SharedReader du joueur. Injecté best-effort et gated par la capability
// match.objective.stats (registry_pages_home) — nil ⇒ pas de KPI objectifs.
type ObjectiveStatsRepo struct {
	pdb *PlayerDB
}

// NewObjectiveStatsRepo construit le repo à partir de la player DB (SharedReader).
func NewObjectiveStatsRepo(pdb *PlayerDB) *ObjectiveStatsRepo {
	return &ObjectiveStatsRepo{pdb: pdb}
}

// LoadAggregatedByXUID retourne, par xuid, le cumul des stats objectifs sur les
// matchs donnés (SUM sur match_objective_stats_latest, filtré xuid IN + match_id IN).
// Best-effort : une erreur de requête (vue absente sur une DB non migrée, etc.)
// dégrade en map vide + warn — jamais d'échec dur d'une page. Seuls les xuids avec
// au moins une ligne objectif figurent dans le résultat.
func (r *ObjectiveStatsRepo) LoadAggregatedByXUID(
	ctx context.Context, matchIDs, xuids []string,
) (map[string]*domain.ObjectiveAggregate, error) {
	out := map[string]*domain.ObjectiveAggregate{}
	if len(matchIDs) == 0 || len(xuids) == 0 {
		return out, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	db, release, err := r.pdb.SharedReadDB().Get(ctx)
	if err != nil {
		return out, fmt.Errorf("ObjectiveStatsRepo: shared reader: %w", err)
	}
	defer release()

	args := make([]any, 0, len(xuids)+len(matchIDs))
	for _, x := range xuids {
		args = append(args, x)
	}
	for _, id := range matchIDs {
		args = append(args, id)
	}
	q := `SELECT xuid,
	             COALESCE(SUM(flag_captures), 0)::INTEGER,
	             COALESCE(SUM(flag_returns), 0)::INTEGER,
	             COALESCE(SUM(flag_steals), 0)::INTEGER,
	             COALESCE(SUM(time_as_flag_carrier_seconds), 0)::DOUBLE,
	             COALESCE(SUM(zone_captures), 0)::INTEGER,
	             COALESCE(SUM(zone_secures), 0)::INTEGER,
	             COALESCE(SUM(time_in_zones_seconds), 0)::DOUBLE,
	             COALESCE(SUM(skull_grabs), 0)::INTEGER,
	             COALESCE(SUM(time_as_skull_carrier_seconds), 0)::DOUBLE,
	             COALESCE(SUM(flag_carriers_killed), 0)::INTEGER,
	             COALESCE(SUM(flag_returners_killed), 0)::INTEGER,
	             COALESCE(SUM(zone_offensive_kills), 0)::INTEGER,
	             COALESCE(SUM(zone_defensive_kills), 0)::INTEGER,
	             COALESCE(SUM(skull_carriers_killed), 0)::INTEGER,
	             COALESCE(SUM(vip_assists), 0)::INTEGER
	      FROM match_objective_stats_latest
	      WHERE xuid IN (` + Placeholders(len(xuids)) + `)
	        AND match_id IN (` + Placeholders(len(matchIDs)) + `)
	      GROUP BY xuid`

	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		slog.WarnContext(ctx, "ObjectiveStatsRepo: query failed (best-effort)",
			"match_count", len(matchIDs), "xuid_count", len(xuids), "err", err)
		return out, nil
	}
	defer rows.Close()

	for rows.Next() {
		var xuid string
		var agg domain.ObjectiveAggregate
		if err := rows.Scan(
			&xuid,
			&agg.FlagCaptures, &agg.FlagReturns, &agg.FlagSteals, &agg.FlagCarrierSeconds,
			&agg.ZoneCaptures, &agg.ZoneSecures, &agg.ZoneSeconds,
			&agg.SkullGrabs, &agg.SkullCarrierSeconds,
			&agg.FlagCarriersKilled, &agg.FlagReturnersKilled, &agg.ZoneOffensiveKills,
			&agg.ZoneDefensiveKills, &agg.SkullCarriersKilled, &agg.VipAssists,
		); err != nil {
			slog.WarnContext(ctx, "ObjectiveStatsRepo: scan failed", "err", err)
			continue
		}
		if agg.IsEmpty() {
			continue
		}
		a := agg
		out[xuid] = &a
	}
	return out, rows.Err()
}

// objectiveKillsMeasuredSQL est la définition UNIQUE d'un « match mesuré » pour les éliminations liées à
// l'objectif : l'une au moins des cinq colonnes (narrative.ObjectiveKillColumns) est renseignée (non NULL) sur la
// ligne. Un match d'un mode sans ces compteurs a une ligne d'objectif sans aucune d'elles. Lue par les Séries
// temporelles (par match) et par la feuille d'objectif de Sessions et d'Escouade (par ligne) : jamais d'après
// une colonne passée par COALESCE, qui fait d'un NULL un zéro mesuré.
func objectiveKillsMeasuredSQL(alias string) string {
	cols := narrative.ObjectiveKillColumns()
	notNull := make([]string, len(cols))
	for i, c := range cols {
		notNull[i] = alias + c + " IS NOT NULL"
	}
	return "(" + strings.Join(notNull, " OR ") + ")"
}

// objectiveKillsSQL somme, par match, les cinq éliminations liées à l'objectif d'un joueur
// (narrative.ObjectiveKillColumns, source unique de la liste). `measured` : [objectiveKillsMeasuredSQL]. Les
// aides sur le VIP n'en font pas partie.
var objectiveKillsSQL = func() string {
	cols := narrative.ObjectiveKillColumns()
	sum := make([]string, len(cols))
	for i, c := range cols {
		sum[i] = "COALESCE(" + c + ", 0)"
	}
	return `SELECT match_id, ` + objectiveKillsMeasuredSQL("") + ` AS measured, ` + strings.Join(sum, " + ") + ` AS kills
FROM match_objective_stats_latest
WHERE xuid = ? AND match_id IN (`
}()

// LoadKillsByMatch rend, par match, les éliminations liées à l'objectif du joueur (vue `_latest`).
// Best-effort comme LoadAggregatedByXUID : une erreur de requête rend une map vide et un avertissement.
func (r *ObjectiveStatsRepo) LoadKillsByMatch(
	ctx context.Context, matchIDs []string, xuid string,
) (map[string]domain.ObjectiveMatchKills, error) {
	out := map[string]domain.ObjectiveMatchKills{}
	if len(matchIDs) == 0 || xuid == "" {
		return out, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	db, release, err := r.pdb.SharedReadDB().Get(ctx)
	if err != nil {
		return out, fmt.Errorf("ObjectiveStatsRepo: shared reader: %w", err)
	}
	defer release()

	args := make([]any, 0, len(matchIDs)+1)
	args = append(args, xuid)
	for _, id := range matchIDs {
		args = append(args, id)
	}
	rows, err := db.QueryContext(ctx, objectiveKillsSQL+Placeholders(len(matchIDs))+`)`, args...)
	if err != nil {
		slog.WarnContext(ctx, "ObjectiveStatsRepo: kills by match query failed (best-effort)",
			"match_count", len(matchIDs), "err", err)
		return out, nil
	}
	defer rows.Close()

	for rows.Next() {
		var matchID string
		var k domain.ObjectiveMatchKills
		if err := rows.Scan(&matchID, &k.Measured, &k.Kills); err != nil {
			slog.WarnContext(ctx, "ObjectiveStatsRepo: kills by match scan failed", "err", err)
			continue
		}
		out[matchID] = k
	}
	return out, rows.Err()
}
