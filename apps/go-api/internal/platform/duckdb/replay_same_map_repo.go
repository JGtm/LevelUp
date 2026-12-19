package duckdb

// replay_same_map_repo.go — les lectures de la préparation 3D des autres matchs d'une carte déjà construite : la
// carte de chaque match d'une liste, et les matchs d'une carte joués par des joueurs suivis. Lecture seule, bornée à
// une carte et à une liste de joueurs (ADR 0036) : jamais de vue `_latest`, jamais de `v_gamertag_lookup`. Le
// repo n'ouvre ni ne ferme rien ; l'appelant tient les poignées.

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"levelup/go-api/internal/platform/duckdb/sqlfrag"
	"levelup/go-api/internal/port"
)

// ReplaySameMapRow est un match d'une carte, lu au registre.
type ReplaySameMapRow struct {
	MatchID string
	// XUID : le plus petit xuid, parmi les joueurs suivis demandés, qui figure aux participants du match.
	XUID string
	// EndedAt : la fin du match (UTC) ; zéro quand le registre n'en porte pas.
	EndedAt time.Time
}

// ReplaySameMapRepo lit match_registry et match_participants de la base partagée d'un titre.
type ReplaySameMapRepo struct {
	shared *sql.DB
}

// NewReplaySameMapRepo crée le repo sur une connexion DÉJÀ ouverte.
func NewReplaySameMapRepo(shared *sql.DB) *ReplaySameMapRepo {
	return &ReplaySameMapRepo{shared: shared}
}

// MapIDs rend l'identifiant de carte (sans espaces de bord) de chaque match de matchIDs que le registre connaît et
// dont il nomme la carte. Une liste vide ne lit rien.
func (r *ReplaySameMapRepo) MapIDs(ctx context.Context, matchIDs []string) (map[string]string, error) {
	out := make(map[string]string, len(matchIDs))
	if len(matchIDs) == 0 {
		return out, nil
	}
	cond, arg := clauseListeParJointure("match_id", matchIDs)
	rows, err := r.shared.QueryContext(ctx,
		`SELECT match_id, map_id FROM match_registry WHERE `+cond+` AND map_id IS NOT NULL`, arg)
	if err != nil {
		return nil, fmt.Errorf("cartes des matchs: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id, mapID string
		if err := rows.Scan(&id, &mapID); err != nil {
			return nil, fmt.Errorf("cartes des matchs, scan: %w", err)
		}
		if mapID = strings.TrimSpace(mapID); mapID != "" {
			out[id] = mapID
		}
	}
	return out, rows.Err()
}

// MatchesOnMap rend les matchs de la carte mapID où figure l'un des joueurs xuids, commencés dans la fenêtre
// [port.Replay3DSameMapWindow] qui précède now (début canonique : un match sans date n'y est pas), hors les modes que le
// rejeu ne fabrique pas (même prédicat que la cuisson), le plus récent d'abord, puis l'identifiant. Une carte vide ou une
// liste de joueurs vide ne retient rien ; la Campagne du titre n'y figure pas.
func (r *ReplaySameMapRepo) MatchesOnMap(ctx context.Context, titleSlug, mapID string, xuids []string, now time.Time) ([]ReplaySameMapRow, error) {
	mapID = strings.TrimSpace(mapID)
	if mapID == "" || len(xuids) == 0 {
		return nil, nil
	}
	cond, arg := clauseListeParJointure("p.xuid", xuids)
	rows, err := r.shared.QueryContext(ctx, resolveCampaignExclusion(
		`SELECT match_id, xuid, ended FROM (
		   SELECT r.match_id AS match_id, MIN(p.xuid) AS xuid, ANY_VALUE(r.end_time_utc) AS ended,
		          ANY_VALUE(`+sqlfrag.SQLStartTimeCanonical("r")+`) AS started
		   FROM match_registry r
		   JOIN match_participants p ON p.match_id = r.match_id AND `+cond+`
		   WHERE TRIM(r.map_id) = ? AND NOT `+sqlfrag.SQLModeNonGere("r")+`
		     AND `+sqlfrag.SQLStartTimeCanonical("r")+` >= ?`+campaignExclusionToken+`
		   GROUP BY r.match_id
		 ) ORDER BY started DESC NULLS LAST, match_id`, titleSlug, "r"), arg, mapID, now.Add(-port.Replay3DSameMapWindow).UTC())
	if err != nil {
		return nil, fmt.Errorf("matchs de la carte: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []ReplaySameMapRow
	for rows.Next() {
		var row ReplaySameMapRow
		var ended sql.NullTime
		if err := rows.Scan(&row.MatchID, &row.XUID, &ended); err != nil {
			return nil, fmt.Errorf("matchs de la carte, scan: %w", err)
		}
		if ended.Valid {
			row.EndedAt = ended.Time.UTC()
		}
		out = append(out, row)
	}
	return out, rows.Err()
}
