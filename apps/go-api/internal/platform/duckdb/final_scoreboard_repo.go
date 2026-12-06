package duckdb

// final_scoreboard_repo.go — LES TABLEAUX DES SCORES FINAUX D'UNE PAGE DE RÉSULTATS, en une lecture.
// Les colonnes sont celles de la page du match ([q12Colonnes], partagées avec Q12MatchScoreboard) :
// le titre de fin de match calculé sur ces lignes est donc celui du badge de la page du match.

import (
	"context"
	"fmt"
	"time"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/platform/duckdb/sqlfrag"
	"levelup/go-api/internal/port"
)

// q12Colonnes : les colonnes d'une ligne du tableau des scores, dans l'ordre que lit
// [scanScoreboardRowAfter]. Alias attendus : `p` (match_participants), `m` (frags parfaits).
var q12Colonnes = `    p.xuid,
    (` + sqlfrag.SQLIsBotCol("p.xuid") + `) AS is_bot,
    p.team_id,
    p.rank              AS rank_in_team,
    COALESCE(p.outcome, 0)         AS outcome,
    p.personal_score,
    COALESCE(p.kills, 0)           AS kills,
    COALESCE(p.deaths, 0)          AS deaths,
    COALESCE(p.assists, 0)         AS assists,
    p.kda,
    p.accuracy,
    p.time_played_seconds,
    ` + analysis.SQLKnownMMR("p.team_mmr") + ` AS team_mmr,
    ` + analysis.SQLKnownMMR("p.enemy_mmr") + ` AS enemy_mmr,
    p.shots_fired,
    p.shots_hit,
    p.damage_dealt,
    p.damage_taken,
    p.avg_life_seconds,
    p.headshot_kills,
    p.max_killing_spree,
    p.grenade_kills,
    p.melee_kills,
    p.power_weapon_kills,
    p.assassination_kills,
    p.ground_pound_kills,
    p.shoulder_bash_kills,
    COALESCE(m.perfect_kills, 0)   AS perfect_kills,
    NULL::UBIGINT AS top_weapon_id, -- renseigne en Go, cf. attachTopWeapons
    p.kills_expected,
    p.deaths_expected,
    p.kills_stddev,
    p.deaths_stddev,
    -- Participation (API PlayerParticipationInfo) : QUI a rejoint/quitté en cours de
    -- partie, et QUAND — la source PRÉCISE des lignes d'entrée/sortie du rejeu
    -- (2026-09-02). NULL sur les matchs d'avant la colonne : le lecteur dégrade.
    p.joined_in_progress,
    p.left_in_progress,
    p.first_joined_time,
    p.last_leave_time`

// qTableauxFinaux : Q12 sur une liste de matchs, plus la taille du lobby à la fin (présents à la fin,
// bots compris, fantômes compris comme dans LobbySizesAtCompletion). Trois arguments : la même liste,
// une fois par table lue.
var qTableauxFinaux = `
WITH me_perfect AS (
    SELECT match_id, xuid, COALESCE(SUM(count), 0) AS perfect_kills
    FROM medals_earned
    WHERE ` + sqlfrag.SQLDansListeParJointure("match_id") + ` AND /*__PERFECT_KILL_IN__*/
    GROUP BY match_id, xuid
),
lobby AS (
    SELECT match_id, COUNT(*) AS lobby_size
    FROM match_participants
    WHERE ` + sqlfrag.SQLDansListeParJointure("match_id") + ` AND present_at_completion
    GROUP BY match_id
)
SELECT
    p.match_id,
    COALESCE(l.lobby_size, 0) AS lobby_size,
` + q12Colonnes + `
FROM match_participants p
LEFT JOIN me_perfect m ON p.match_id = m.match_id AND p.xuid = m.xuid
LEFT JOIN lobby l ON l.match_id = p.match_id
WHERE ` + sqlfrag.SQLDansListeParJointure("p.match_id") + `
  AND NOT ` + sqlfrag.SQLParticipantFantome("p") + `
ORDER BY p.match_id, p.team_id ASC NULLS LAST, p.rank ASC NULLS LAST, p.xuid ASC`

// FinalScoreboardRepo implémente port.FinalScoreboardRepository sur la base partagée du joueur.
type FinalScoreboardRepo struct {
	pdb *PlayerDB
}

var _ port.FinalScoreboardRepository = (*FinalScoreboardRepo)(nil)

// NewFinalScoreboardRepo crée le dépôt.
func NewFinalScoreboardRepo(pdb *PlayerDB) *FinalScoreboardRepo {
	return &FinalScoreboardRepo{pdb: pdb}
}

// LoadFinalScoreboards lit les tableaux des scores finaux des matchs `matchIDs` en UNE requête, la
// liste liée en un paramètre par table (ADR 0036). Liste vide : carte vide, aucune requête.
func (r *FinalScoreboardRepo) LoadFinalScoreboards(ctx context.Context, matchIDs []string) (map[string]port.FinalScoreboard, error) {
	out := map[string]port.FinalScoreboard{}
	if len(matchIDs) == 0 {
		return out, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	db, release, err := r.pdb.SharedReadDB().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("tableaux finaux, lecteur partagé: %w", err)
	}
	defer release()

	liste := argListe(matchIDs)
	q := resolvePerfectKillClause(qTableauxFinaux, "medal_name_id", pdbTitleSlug(r.pdb))
	rows, err := db.QueryContext(ctx, q, liste, liste, liste)
	if err != nil {
		return nil, fmt.Errorf("tableaux finaux: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var matchID string
		var lobbySize int
		s, err := scanScoreboardRowAfter(rows, &matchID, &lobbySize)
		if err != nil {
			return nil, fmt.Errorf("tableaux finaux, scan: %w", err)
		}
		fs := out[matchID]
		fs.LobbySize = lobbySize
		fs.Rows = append(fs.Rows, s)
		out[matchID] = fs
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("tableaux finaux, lignes: %w", err)
	}
	return out, nil
}
