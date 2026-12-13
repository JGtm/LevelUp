package duckdb

// final_scoreboard_repo.go — LES TABLEAUX RÉDUITS D'UNE PAGE DE RÉSULTATS, en une lecture.
// La page ne sert que la place, la taille du lobby et le titre de fin de match : la lecture ne porte
// donc que les colonnes que lit le badge ([analysis.ComputeMVPLVP], table mvpColumns, plus les frags
// de mécanique que retranche mvpKills) et le rang. Mêmes lignes, même ordre et mêmes filtres que Q12
// ([q12Colonnes], page du match) : le titre calculé sur ces lignes est celui du badge de la page du
// match, qui garde sa lecture complète. Les autres champs de la ligne restent à leur valeur nulle.

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/domain"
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

// qTableauxFinaux : les colonnes du badge sur une liste de matchs. Deux arguments : la même liste,
// une fois par table lue. L'ordre (équipe, rang, xuid) est celui de Q12 : le départage du badge en
// dépend.
var qTableauxFinaux = `
WITH me_perfect AS (
    SELECT match_id, xuid, COALESCE(SUM(count), 0) AS perfect_kills
    FROM medals_earned
    WHERE ` + sqlfrag.SQLDansListeParJointure("match_id") + ` AND /*__PERFECT_KILL_IN__*/
    GROUP BY match_id, xuid
)
SELECT
    p.match_id,
    p.xuid,
    p.rank,
    COALESCE(p.kills, 0),
    COALESCE(p.deaths, 0),
    COALESCE(p.assists, 0),
    p.kda,
    p.accuracy,
    p.personal_score,
    p.damage_dealt,
    p.damage_taken,
    p.headshot_kills,
    p.max_killing_spree,
    p.assassination_kills,
    p.ground_pound_kills,
    p.shoulder_bash_kills,
    COALESCE(m.perfect_kills, 0)
FROM match_participants p
LEFT JOIN me_perfect m ON p.match_id = m.match_id AND p.xuid = m.xuid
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

// LoadFinalScoreboards lit les tableaux réduits des scores finaux des matchs `matchIDs` en UNE requête, la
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
	rows, err := db.QueryContext(ctx, q, liste, liste)
	if err != nil {
		return nil, fmt.Errorf("tableaux finaux: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		matchID, s, err := scanLigneReduite(rows)
		if err != nil {
			return nil, fmt.Errorf("tableaux finaux, scan: %w", err)
		}
		fs := out[matchID]
		fs.Rows = append(fs.Rows, s)
		fs.LobbySize = len(fs.Rows)
		out[matchID] = fs
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("tableaux finaux, lignes: %w", err)
	}
	return out, nil
}

// scanLigneReduite scanne une ligne de [qTableauxFinaux] et sanitize les flottants comme Q12. Les
// colonnes nullables se lisent dans des sql.Null* : le scan d'un pointeur de pointeur passe par la
// réflexion de database/sql, et pèse sur des dizaines de milliers de lignes.
func scanLigneReduite(rows *sql.Rows) (string, domain.ScoreboardRaw, error) {
	var matchID string
	var s domain.ScoreboardRaw
	var rank, hk, ms, ak, gp, sb sql.NullInt64
	var kda, acc, ps, dd, dt sql.NullFloat64
	if err := rows.Scan(&matchID, &s.XUID, &rank, &s.Kills, &s.Deaths, &s.Assists,
		&kda, &acc, &ps, &dd, &dt, &hk, &ms, &ak, &gp, &sb, &s.PerfectKills); err != nil {
		return "", domain.ScoreboardRaw{}, err
	}
	s.RankInTeam = nullInt64ToIntPtr(rank)
	s.HeadshotKills, s.MaxKillingSpree = nullInt64ToIntPtr(hk), nullInt64ToIntPtr(ms)
	s.AssassinationKills, s.GroundPoundKills, s.ShoulderBashKills = nullInt64ToIntPtr(ak), nullInt64ToIntPtr(gp), nullInt64ToIntPtr(sb)
	s.KDA, s.Accuracy = sanitizeF64(nullFloatPtr(kda)), sanitizeF64(nullFloatPtr(acc))
	s.PersonalScore, s.DamageDealt, s.DamageTaken = sanitizeF64(nullFloatPtr(ps)), sanitizeF64(nullFloatPtr(dd)), sanitizeF64(nullFloatPtr(dt))
	return matchID, s, nil
}
