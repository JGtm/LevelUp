// Package duckdb — role_timeline_repo.go : les RÔLES MVP ET LVP DANS LE TEMPS d'un match, lus de la
// passe retenue de chaque match (ADR 0026 : la vue `match_role_timeline_latest` seulement ; ADR 0036 :
// une lecture bornée par la liste des matchs).
//
//	LoadMatchRoles   UN match : sa passe entière, mesurée ou non (tranches et temps par joueur)
//	LoadRolePasses   un lot de matchs : quels matchs ont une passe, et si elle est mesurée
//	LoadRoleTime     un lot de matchs : le temps par rôle des joueurs demandés, passes mesurées seules
//
// Jamais `v_gamertag_lookup` : aucun nom n'est lu ici. Table absente :
// games.ErrCapabilityNotSupported.
package duckdb

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"levelup/go-api/internal/analysis/roletimeline"
	"levelup/go-api/internal/games"
)

// RoleTimelineRepo lit les rôles dans le temps sur le SharedReader du joueur.
type RoleTimelineRepo struct {
	pdb *PlayerDB
}

// NewRoleTimelineRepo construit le repo.
func NewRoleTimelineRepo(pdb *PlayerDB) *RoleTimelineRepo {
	return &RoleTimelineRepo{pdb: pdb}
}

const roleTimelineQueryTimeout = 15 * time.Second

// Les valeurs de `row_kind` (persist.RoleTimelineRowKind*).
const (
	roleTimelineKindPlayer = "player"
	roleTimelineKindSlice  = "slice"
)

// qRoleTimelineMatch : la passe entière d'UN match.
const qRoleTimelineMatch = `
SELECT r.row_kind, r.measured, r.unmeasured_reason, r.calc_rev, r.slice_ms, r.measured_ms, r.estimated,
       r.xuid, r.mvp_ms, r.lvp_ms, r.ranked_ms, r.joined_ms,
       r.slice_index, r.start_ms, r.end_ms, r.mvp_xuid, r.lvp_xuid
FROM match_role_timeline_latest r
WHERE r.match_id = ?
ORDER BY r.row_kind, r.slice_index, r.xuid`

// qRoleTimeByMatch : les lignes de joueur des passes MESURÉES ; le prédicat de liste est posé par
// LoadRoleTime (%s).
const qRoleTimeByMatch = `
SELECT r.match_id, r.xuid, r.mvp_ms, r.lvp_ms, r.ranked_ms, r.joined_ms
FROM match_role_timeline_latest r
WHERE %s AND r.measured AND r.row_kind = 'player'`

// qRolePassesByMatch : une ligne par match qui a une passe retenue ; le prédicat de liste est posé par
// LoadRolePasses (%s). `measured` est le même sur toutes les lignes d'une passe.
const qRolePassesByMatch = `
SELECT r.match_id, bool_or(r.measured)
FROM match_role_timeline_latest r
WHERE %s
GROUP BY r.match_id`

// LoadRolePasses rend, pour chaque match de `matchIDs` qui a une passe retenue, si elle est mesurée.
func (r *RoleTimelineRepo) LoadRolePasses(ctx context.Context, matchIDs []string) (map[string]bool, error) {
	out := map[string]bool{}
	if len(matchIDs) == 0 {
		return out, nil
	}
	ctx, cancel := context.WithTimeout(ctx, roleTimelineQueryTimeout)
	defer cancel()
	db, release, err := r.pdb.SharedReadDB().Get(ctx)
	if err != nil {
		return out, fmt.Errorf("RoleTimelineRepo: shared reader: %w", err)
	}
	defer release()
	par, arg := clauseListeMatchs("r.match_id", matchIDs)
	rows, err := db.QueryContext(ctx, fmt.Sprintf(qRolePassesByMatch, par), arg)
	if err != nil {
		return out, roleTimelineQueryErr(ctx, err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var measured bool
		if err := rows.Scan(&id, &measured); err != nil {
			return out, fmt.Errorf("RoleTimelineRepo: scan: %w", err)
		}
		out[id] = measured
	}
	return out, rows.Err()
}

// LoadMatchRoles rend la passe retenue d'UN match. port.ErrNotFound (par [NotFound]) : aucune passe.
func (r *RoleTimelineRepo) LoadMatchRoles(ctx context.Context, matchID string) (roletimeline.MatchRoles, error) {
	ctx, cancel := context.WithTimeout(ctx, roleTimelineQueryTimeout)
	defer cancel()
	db, release, err := r.pdb.SharedReadDB().Get(ctx)
	if err != nil {
		return roletimeline.MatchRoles{}, fmt.Errorf("RoleTimelineRepo: shared reader: %w", err)
	}
	defer release()
	rows, err := db.QueryContext(ctx, qRoleTimelineMatch, matchID)
	if err != nil {
		return roletimeline.MatchRoles{}, roleTimelineQueryErr(ctx, err)
	}
	defer rows.Close()
	out, lues, err := scanMatchRoles(rows)
	if err != nil {
		return roletimeline.MatchRoles{}, err
	}
	if lues == 0 {
		return roletimeline.MatchRoles{}, NotFound(sql.ErrNoRows)
	}
	return out, nil
}

// scanMatchRoles range les lignes d'une passe. Rend le nombre de lignes lues.
func scanMatchRoles(rows *sql.Rows) (roletimeline.MatchRoles, int, error) {
	var out roletimeline.MatchRoles
	n := 0
	for rows.Next() {
		var kind, reason string
		var sliceMS int64
		var xuid, mvpX, lvpX sql.NullString
		var mvp, lvp, ranked, joined, start, end sql.NullInt64
		var index sql.NullInt32
		if err := rows.Scan(&kind, &out.Measured, &reason, &out.CalcRev, &sliceMS, &out.MeasuredMS, &out.Estimated,
			&xuid, &mvp, &lvp, &ranked, &joined, &index, &start, &end, &mvpX, &lvpX); err != nil {
			return out, n, fmt.Errorf("RoleTimelineRepo: scan: %w", err)
		}
		n++
		out.Reason, out.SliceMS = roletimeline.Reason(reason), sliceMS
		switch kind {
		case roleTimelineKindPlayer:
			out.Players = append(out.Players, roletimeline.PlayerTime{XUID: xuid.String,
				MVPMS: mvp.Int64, LVPMS: lvp.Int64, RankedMS: ranked.Int64, JoinedMS: joined.Int64})
		case roleTimelineKindSlice:
			out.Slices = append(out.Slices, roletimeline.Slice{Index: int(index.Int32), StartMS: start.Int64,
				EndMS: end.Int64, MVPXUID: mvpX.String, LVPXUID: lvpX.String})
		}
	}
	return out, n, rows.Err()
}

// LoadRoleTime rend, pour chaque match MESURÉ de `matchIDs`, le temps par rôle des joueurs de
// `xuids` (tous les joueurs classés quand la liste est vide). Un match absent du résultat n'est pas
// mesuré ; un joueur absent d'un match n'y était pas classé.
func (r *RoleTimelineRepo) LoadRoleTime(
	ctx context.Context, matchIDs []string, xuids []string,
) (map[string]map[string]roletimeline.PlayerTime, error) {
	out := map[string]map[string]roletimeline.PlayerTime{}
	if len(matchIDs) == 0 {
		return out, nil
	}
	ctx, cancel := context.WithTimeout(ctx, roleTimelineQueryTimeout)
	defer cancel()
	db, release, err := r.pdb.SharedReadDB().Get(ctx)
	if err != nil {
		return out, fmt.Errorf("RoleTimelineRepo: shared reader: %w", err)
	}
	defer release()
	par, arg := clauseListeMatchs("r.match_id", matchIDs)
	rows, err := db.QueryContext(ctx, fmt.Sprintf(qRoleTimeByMatch, par), arg)
	if err != nil {
		return out, roleTimelineQueryErr(ctx, err)
	}
	defer rows.Close()
	wanted := make(map[string]bool, len(xuids))
	for _, x := range xuids {
		wanted[x] = true
	}
	for rows.Next() {
		var id string
		var p roletimeline.PlayerTime
		if err := rows.Scan(&id, &p.XUID, &p.MVPMS, &p.LVPMS, &p.RankedMS, &p.JoinedMS); err != nil {
			return out, fmt.Errorf("RoleTimelineRepo: scan: %w", err)
		}
		if len(wanted) > 0 && !wanted[p.XUID] {
			continue
		}
		if out[id] == nil {
			out[id] = map[string]roletimeline.PlayerTime{}
		}
		out[id][p.XUID] = p
	}
	return out, rows.Err()
}

// roleTimelineQueryErr classe une panne de requête : table absente = capability non supportée.
func roleTimelineQueryErr(ctx context.Context, err error) error {
	if isTableNotFoundErr(err) {
		slog.DebugContext(ctx, "RoleTimelineRepo: table des rôles absente",
			"table", "match_role_timeline_latest", "err", err)
		return games.ErrCapabilityNotSupported
	}
	return fmt.Errorf("RoleTimelineRepo: query: %w", err)
}
