package profilerepo

// ranked.go — le CSR courant dans la playlist classée la plus jouée d'une fenêtre.

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/duckdb/sqlfrag"
	"levelup/go-api/internal/port"
)

// RankedPlaylistCSR trouve, parmi les matchs donnés, ceux qui portent une ligne de CSR (les matchs
// classés), prend la playlist qui en compte le plus, et rend le dernier CSR mesuré du joueur dans cette
// playlist. Les égalités se départagent par l'identifiant de playlist. nil sans match classé, sans
// instantané de CSR, ou pour un joueur encore en placement (aucun palier).
func (r *Repo) RankedPlaylistCSR(ctx context.Context, matchIDs []string) (*port.RankedCSR, error) {
	if len(matchIDs) == 0 {
		return nil, nil
	}
	ranked, err := r.rankedMatchIDs(ctx, matchIDs)
	if err != nil || len(ranked) == 0 {
		return nil, err
	}
	playlistID, n, err := r.mostPlayedPlaylist(ctx, ranked)
	if err != nil || playlistID == "" {
		return nil, err
	}
	var (
		value         sql.NullFloat64
		tier, apiName sql.NullString
		sub           sql.NullInt64
	)
	rows, err := r.pdb.Player.QueryRecovered(ctx, `SELECT current_value, current_tier, current_sub_tier, playlist_name
FROM player_csr_snapshots_latest WHERE playlist_id = ? AND current_value IS NOT NULL
ORDER BY written_at DESC, season_id DESC LIMIT 1`, playlistID)
	if err != nil {
		if tableMissing(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("profile: instantané de CSR: %w", err)
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, rows.Err()
	}
	if err := rows.Scan(&value, &tier, &sub, &apiName); err != nil {
		return nil, fmt.Errorf("profile: instantané de CSR, scan: %w", err)
	}
	if !value.Valid || strings.TrimSpace(tier.String) == "" {
		return nil, nil
	}
	return &port.RankedCSR{
		PlaylistName: r.playlistName(ctx, playlistID, apiName.String), Matches: n,
		Value: value.Float64, Tier: strings.TrimSpace(tier.String), SubTier: int(sub.Int64),
	}, nil
}

// rankedMatchIDs rend, parmi les matchs donnés, ceux qui portent une ligne de CSR.
func (r *Repo) rankedMatchIDs(ctx context.Context, matchIDs []string) ([]string, error) {
	rows, err := r.pdb.Player.QueryRecovered(ctx, `SELECT match_id FROM match_skill_rank_latest
WHERE rating_type = 'CSR' AND `+sqlfrag.SQLDansListe("match_id"), matchIDs)
	if err != nil {
		if tableMissing(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("profile: matchs classés: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("profile: matchs classés, scan: %w", err)
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// mostPlayedPlaylist rend la playlist qui compte le plus de matchs parmi ceux donnés, et ce compte.
func (r *Repo) mostPlayedPlaylist(ctx context.Context, matchIDs []string) (string, int, error) {
	rows, err := r.queryShared(ctx, `SELECT playlist_id, COUNT(*) AS n FROM match_registry
WHERE `+sqlfrag.SQLDansListeParJointure("match_id")+` AND playlist_id IS NOT NULL AND playlist_id <> ''
GROUP BY playlist_id ORDER BY n DESC, playlist_id LIMIT 1`, matchIDs)
	if err != nil {
		return "", 0, fmt.Errorf("profile: playlist la plus jouée: %w", err)
	}
	defer rows.Close()
	if !rows.Next() {
		return "", 0, rows.Err()
	}
	var (
		id string
		n  int
	)
	if err := rows.Scan(&id, &n); err != nil {
		return "", 0, fmt.Errorf("profile: playlist la plus jouée, scan: %w", err)
	}
	return id, n, nil
}

// playlistName rend le nom de la playlist dans la langue du contexte (référentiel du titre), à défaut le
// nom de l'API.
func (r *Repo) playlistName(ctx context.Context, playlistID, apiName string) string {
	if r.pdb.Metadata != nil {
		langs := duckdb.PreferredLangsForLocale(ctxkeys.Locale(ctx))
		names, err := duckdb.NewMetadataRepoFromDB(r.pdb.Metadata).ResolveAssetNamesBulk(ctx, "playlist", []string{playlistID}, langs)
		if err == nil && strings.TrimSpace(names[playlistID]) != "" {
			return strings.TrimSpace(names[playlistID])
		}
	}
	return strings.TrimSpace(apiName)
}
