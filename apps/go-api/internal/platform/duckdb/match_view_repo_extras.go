// Package duckdb — match_view_repo_extras.go : sections secondaires de la
// vue Match (kill sources, kill assists, KV pairs, encounter stats, media,
// expected stats, history for avg, player assists model). Découpé de
// match_view_repo.go (god-file split, refactor 2026-05-27) ; events highlight et rencontres
// (lectures nommées) dans match_view_repo_noms.go depuis le lot A (2026-09-26).
package duckdb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/killscope"
	"levelup/go-api/internal/games/canonical"
	"levelup/go-api/internal/observability/timing"
)

// GetMatchKillSources retourne la source de dégât de chaque mort du match (Q21b).
// Exécutée sur SharedReader (ADR 0016, shared-only).
//
// Tranche vide = le match n'est pas passé par le décodeur de film (état normal : le kill
// feed s'affiche sans arme). Un reader indisponible ou une requête en échec (table absente
// d'une base non migrée comprise) est une PANNE et remonte : le service la dit
// (`section_unavailable`), il ne la laisse pas passer pour « pas de donnée ».
func (r *MatchViewRepo) GetMatchKillSources(ctx context.Context, matchID string) ([]domain.KillSourceRaw, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	sharedDB, release, err := r.sharedRead().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("MatchViewRepo.GetMatchKillSources: shared reader: %w", err)
	}
	defer release()
	rows, err := sharedDB.QueryContext(ctx, Q21bKillSources, matchID)
	if err != nil {
		return nil, fmt.Errorf("MatchViewRepo.GetMatchKillSources: Q21b: %w", err)
	}
	defer rows.Close()

	var results []domain.KillSourceRaw
	for rows.Next() {
		var (
			ks       domain.KillSourceRaw
			tag      uint32
			category sql.NullString
		)
		if err := rows.Scan(&ks.XUID, &ks.TimeMS, &tag, &category); err != nil {
			return nil, fmt.Errorf("MatchViewRepo.GetMatchKillSources scan: %w", err)
		}
		ks.SourceTag = tag
		// category.Valid : toujours vrai en pratique (source_category voyage AVEC source_tag,
		// que la requête filtre déjà NOT NULL) — la garde reste pour ne jamais faire dire à un
		// NULL "pas un headshot", cf. doctrine domain.KillSourceRaw.Headshot.
		if category.Valid {
			ks.Headshot = killscope.IsHeadshotCategory(category.String)
			ks.Splatter = killscope.IsCollisionCategory(category.String)
		}
		results = append(results, ks)
	}
	return results, rows.Err()
}

// GetMatchKillAssists retourne l'assistance de chaque mort du match (Q21c).
// Exécutée sur SharedReader (ADR 0016, shared-only).
//
// Même dégradation gracieuse que Q21b : reader indisponible ou table absente rendent une
// tranche vide, loggée — le feed affiche alors ses kills avec l'assistance « inconnue »,
// ce qui est son état d'avant ce lot.
func (r *MatchViewRepo) GetMatchKillAssists(ctx context.Context, matchID string) ([]domain.KillAssistRaw, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	sharedDB, release, err := r.sharedRead().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("MatchViewRepo.GetMatchKillAssists: shared reader: %w", err)
	}
	defer release()
	rows, err := sharedDB.QueryContext(ctx, Q21cKillAssists, matchID)
	if err != nil {
		return nil, fmt.Errorf("MatchViewRepo.GetMatchKillAssists: Q21c: %w", err)
	}
	defer rows.Close()

	var results []domain.KillAssistRaw
	for rows.Next() {
		var (
			ka     domain.KillAssistRaw
			gt, ax sql.NullString
			kPct   sql.NullInt64
			aPct   sql.NullInt64
		)
		if err := rows.Scan(&ka.XUID, &ka.TimeMS, &gt, &ax, &kPct, &aPct); err != nil {
			return nil, fmt.Errorf("MatchViewRepo.GetMatchKillAssists scan: %w", err)
		}
		if gt.Valid {
			s := gt.String
			ka.AssistGamertag = &s
		}
		if ax.Valid {
			s := ax.String
			ka.AssistXUID = &s
		}
		if kPct.Valid {
			v := int(kPct.Int64)
			ka.KillerDamagePct = &v
		}
		if aPct.Valid {
			v := int(aPct.Int64)
			ka.AssistDamagePct = &v
		}
		results = append(results, ka)
	}
	return results, rows.Err()
}

// GetMatchKVPairs retourne les paires killer→victim du match (Q20).
// Exécutée sur SharedReader (ADR 0016, shared-only).
func (r *MatchViewRepo) GetMatchKVPairs(ctx context.Context, matchID string) ([]domain.KVPairRaw, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	sharedDB, release, err := r.sharedRead().Get(ctx)
	if err != nil {
		// Un lecteur cassé est une PANNE, pas un match sans duels (régression du 2026-08-03,
		// restée invisible un mois derrière un log) : elle remonte, le service la dit.
		return nil, fmt.Errorf("MatchViewRepo.GetMatchKVPairs: shared reader: %w", err)
	}
	defer release()
	rows, err := sharedDB.QueryContext(ctx, Q20KVPairs, matchID)
	if err != nil {
		// Table canonique absente d'une DB non migrée comprise : panne, elle remonte.
		return nil, fmt.Errorf("MatchViewRepo.GetMatchKVPairs: Q20: %w", err)
	}
	defer rows.Close()

	var results []domain.KVPairRaw
	for rows.Next() {
		var kv domain.KVPairRaw
		// killer_xuid / victim_xuid sont NULL sur les lignes de BOT (doctrine Q20 : le NULL
		// est servi tel quel par le SQL, jamais COALESCE — garde-rail
		// TestPasDeXuidNormaliseEnChaineVide). Côté Go, NULL devient "" dans KVPairRaw ;
		// tout consommateur qui AGRÈGE par xuid doit écarter "" (bots jamais fusionnés en un
		// acteur fantôme) — cf. la doctrine du struct domain.KVPairRaw. Avant ce scan
		// (2026-09-02), une seule ligne de bot faisait échouer TOUT le chargement : la
		// section Duels était vide sur 245 matchs Infinite qui avaient la donnée.
		//
		// TROIS colonnes en NullString, pas deux : `feed_killer_gamertag` est NULLABLE au DDL
		// (steps_shared_kill_events.go — seuls `victim_gamertag` et `time_ms` sont NOT NULL),
		// donc un tueur inconnu la vide et casserait le scan exactement comme les xuid.
		var killerXUID, killerGT, victimXUID sql.NullString
		if err := rows.Scan(
			&killerXUID,
			&killerGT,
			&victimXUID,
			&kv.VictimGT,
			&kv.KillCount,
			&kv.TimeMS,
		); err != nil {
			return nil, fmt.Errorf("MatchViewRepo.GetMatchKVPairs scan: %w", err)
		}
		kv.KillerXUID = killerXUID.String
		kv.KillerGT = killerGT.String
		kv.VictimXUID = victimXUID.String
		results = append(results, kv)
	}
	return results, rows.Err()
}

// GetMatchEncounterStats retourne les stats riches par encounter (Q23b,
// chunk MV4.C'). Permet d'attribuer les badges narratifs ally_plus et
// tough_enemy.
//
// Tolérance : si killer_victim_pairs ou xuid_aliases sont absents, retourne
// les rows partielles. Si la table principale (match_participants) est
// absente, retourne nil + warning.
func (r *MatchViewRepo) GetMatchEncounterStats(ctx context.Context, matchID, myXUID string) ([]domain.EncounterStatsRaw, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	// Q23b lit match_participants + match_registry + le kill-feed canonique (shared-only) — via
	// SharedReader LIVE (historyRead). Aucun nom : lot A, 2026-09-26.
	sharedDB, release, err := r.historyRead().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("MatchViewRepo.GetMatchEncounterStats: shared reader: %w", err)
	}
	defer release()
	defer timing.FromContext(ctx).Section("match_encounter_stats")()

	// Borne du kill-feed sous sa fenêtre `_latest` (ADR 0036 I2, cf. Q23bMatchEncounterStats).
	mesMatchs, err := matchsOuJoue(ctx, sharedDB, myXUID, r.pdb.sansExclusSauf(ctx, matchID, "match_id"))
	if err != nil {
		return nil, fmt.Errorf("MatchViewRepo.GetMatchEncounterStats: %w", err)
	}
	lotKV, argKV := clauseListeMatchs("match_id", mesMatchs)

	// PMT-5 : exprs win/loss title-aware (fallback "eh.me_outcome = 2/3" byte-identique
	// Halo). Ordre des %s du template : win, loss, win, loss, puis le lot du kill-feed.
	winExpr := outcomeSQLEq(ctx, "eh.me_outcome", canonical.OutcomeWin, "eh.me_outcome = 2")
	lossExpr := outcomeSQLEq(ctx, "eh.me_outcome", canonical.OutcomeLoss, "eh.me_outcome = 3")
	// Masquage Campagne (Halo 5) : my_history agrège tout l'historique du joueur
	// → forme by-match-id (résolue AVANT Sprintf, sans placeholder). No-op Infinite.
	tpl := r.pdb.resoudreMasquageDeLaPageMatch(ctx, matchID, Q23bMatchEncounterStats, "match_id")
	encounterStatsSQL := fmt.Sprintf(tpl, winExpr, lossExpr, winExpr, lossExpr, lotKV)
	rows, err := sharedDB.QueryContext(ctx, encounterStatsSQL,
		matchID, myXUID, // this_match
		matchID, myXUID, // my_team
		myXUID,         // my_history
		myXUID, myXUID, // kv_stats CASE (kills_dealt, deaths_suffered)
		argKV,          // kv_stats : lot du kill-feed
		myXUID, myXUID, // kv_stats JOIN ON
	)
	if err != nil {
		return nil, fmt.Errorf("MatchViewRepo.GetMatchEncounterStats: %w", err)
	}
	defer rows.Close()

	var out []domain.EncounterStatsRaw
	for rows.Next() {
		var (
			s           domain.EncounterStatsRaw
			firstSeenAt sql.NullTime
			lastSeenAt  sql.NullTime
		)
		if err := rows.Scan(
			&s.XUID,
			&s.AllyCount,
			&s.EnemyCount,
			&s.WinsAsAlly,
			&s.LossesAsAlly,
			&s.WinsVsEnemy,
			&s.LossesVsEnemy,
			&s.KillsDealt,
			&s.DeathsSuffered,
			&firstSeenAt,
			&lastSeenAt,
		); err != nil {
			return nil, fmt.Errorf("MatchViewRepo.GetMatchEncounterStats scan: %w", err)
		}
		if firstSeenAt.Valid {
			s.FirstSeen = firstSeenAt.Time
		}
		if lastSeenAt.Valid {
			s.LastSeenAt = lastSeenAt.Time
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// GetMatchMedia retourne les médias associés au match (Q24).
// Utilise shared_social DB. Cross-joueur : tous les auteurs sont retournés.
// Le champ Liked est celui DU VIEWER (r.viewerSlug), pas un état global.
//
// Une base sociale NON CONFIGURÉE (`SharedSocial` nil) est une absence constatée : pas de média.
// Une requête en échec (table absente d'une base non migrée comprise) est une PANNE et remonte
// (incident 2026-05-07 : un bug d'index sur Q24 serait resté invisible derrière un vide).
func (r *MatchViewRepo) GetMatchMedia(ctx context.Context, matchID string) ([]domain.MediaAssocRaw, error) {
	if r.pdb.SharedSocial == nil {
		return nil, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	rows, err := r.pdb.SharedSocial.Query(ctx, Q24MatchMedia, r.viewer(), matchID)
	if err != nil {
		return nil, fmt.Errorf("MatchViewRepo.GetMatchMedia: Q24: %w", err)
	}
	defer rows.Close()

	var results []domain.MediaAssocRaw
	for rows.Next() {
		var m domain.MediaAssocRaw
		var captureStart, captureTime *time.Time
		var durationSeconds sql.NullFloat64
		var origin sql.NullString
		if err := rows.Scan(
			&m.FileID,
			&m.FileName,
			&m.FilePath,
			&m.Kind,
			&m.ThumbnailPath,
			&captureStart,
			&captureTime,
			&durationSeconds,
			&m.OwnerSlug,
			&m.Liked,
			&origin,
		); err != nil {
			return nil, fmt.Errorf("MatchViewRepo.GetMatchMedia scan: %w", err)
		}
		m.CaptureStartTime = rfc3339OrNil(captureStart)
		m.CaptureTime = rfc3339OrNil(captureTime)
		if origin.Valid && origin.String != "" {
			m.Origin = &origin.String
		}
		if durationSeconds.Valid {
			// La base stocke un DOUBLE ; le DTO expose des secondes entières —
			// l'arrondi coûte au pire une demi-seconde de placement sur la frise,
			// négligeable devant l'approximation du recalage lui-même.
			d := int(math.Round(durationSeconds.Float64))
			m.DurationSeconds = &d
		}
		results = append(results, m)
	}
	return results, rows.Err()
}

// rfc3339OrNil sérialise un horodatage optionnel au format attendu par les DTO
// médias. Nil en entrée = nil en sortie (colonne NULL en base).
func rfc3339OrNil(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(time.RFC3339)
	return &s
}

// GetMatchExpectedStats retourne les stats attendues pour ce match (Q26).
// Exécutée sur SharedReader (ADR 0016) — Q26 lit match_participants (shared-only).
//
// Un joueur sans ligne dans le match (`sql.ErrNoRows`) est une ABSENCE constatée : nil. Un lecteur
// indisponible, une colonne absente d'une base non migrée ou une lecture illisible sont des PANNES
// et remontent.
func (r *MatchViewRepo) GetMatchExpectedStats(ctx context.Context, matchID, xuid string) (*domain.ExpectedStatsRaw, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	sharedDB, release, err := r.sharedRead().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("MatchViewRepo.GetMatchExpectedStats: shared reader: %w", err)
	}
	defer release()

	var row domain.ExpectedStatsRaw
	err = sharedDB.QueryRowContext(ctx, Q26MatchExpectedStats, matchID, xuid).Scan(
		&row.KillsExpected,
		&row.DeathsExpected,
		&row.KillsStddev,
		&row.DeathsStddev,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("MatchViewRepo.GetMatchExpectedStats: Q26: %w", err)
	}
	return &row, nil
}

// GetHistoryForAvg retourne les 50 derniers matchs du joueur (Q29) pour le
// calcul des moyennes historiques K/D/A + spree/headshots/perfect.
// Exécutée sur le SharedReader LIVE (historyRead) — Q29 lit match_participants +
// match_registry + medals_earned (shared-only). Un lecteur indisponible ou une requête en
// échec est une PANNE et remonte : un historique vide se lirait « pas de moyenne locale ».
func (r *MatchViewRepo) GetHistoryForAvg(ctx context.Context, xuid string) ([]domain.MatchHistAvgRow, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	sharedDB, release, err := r.historyRead().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("GetHistoryForAvg: shared reader: %w", err)
	}
	defer release()

	// Set perfect-kill résolu pour le titre du joueur (HINF byte-identique).
	q := resolvePerfectKillClause(Q29HistoryForAvg, "m.medal_name_id", pdbTitleSlug(r.pdb))
	q = r.pdb.resoudreMasquagePour(ctx, xuid, q, "r")
	rows, err := sharedDB.QueryContext(ctx, q, xuid, xuid)
	if err != nil {
		return nil, fmt.Errorf("GetHistoryForAvg: query: %w", err)
	}
	defer rows.Close()

	var results []domain.MatchHistAvgRow
	for rows.Next() {
		var row domain.MatchHistAvgRow
		if err := rows.Scan(
			&row.Kills,
			&row.Deaths,
			&row.Assists,
			&row.HeadshotKills,
			&row.MaxKillingSpree,
			&row.PerfectKills,
			&row.PairName,
			&row.IsFirefight,
			&row.IsRanked,
			&row.DurationSeconds,
		); err != nil {
			return nil, fmt.Errorf("GetHistoryForAvg scan: %w", err)
		}
		results = append(results, row)
	}
	return results, rows.Err()
}

// GetHistoryForAvgBulk retourne l'historique Q29 (50 derniers matchs) pour PLUSIEURS
// xuids en une seule requête (J3). Remplace la boucle ~8× GetHistoryForAvg du builder
// Match View (moyennes K/D locales des amis du scoreboard). Résultat groupé par xuid ;
// sémantique par joueur identique à GetHistoryForAvg, y compris la panne : reader/requête en
// échec remonte (l'appelant la dit avant de dégrader sans expected K/D).
func (r *MatchViewRepo) GetHistoryForAvgBulk(ctx context.Context, xuids []string) (map[string][]domain.MatchHistAvgRow, error) {
	if len(xuids) == 0 {
		return map[string][]domain.MatchHistAvgRow{}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	sharedDB, release, err := r.historyRead().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("GetHistoryForAvgBulk: shared reader: %w", err)
	}
	defer release()

	ph := strings.TrimRight(strings.Repeat("?,", len(xuids)), ",")
	q := resolvePerfectKillClause(
		fmt.Sprintf(Q29HistoryForAvgBulkTpl, ph, ph), "m.medal_name_id", pdbTitleSlug(r.pdb))
	q = resolveCampaignExclusion(q, pdbTitleSlug(r.pdb), "r")
	// La liste xuid alimente les DEUX clauses IN (recent puis perfect), dans l'ordre.
	args := make([]any, 0, len(xuids)*2)
	for _, x := range xuids {
		args = append(args, x)
	}
	for _, x := range xuids {
		args = append(args, x)
	}
	rows, err := sharedDB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("GetHistoryForAvgBulk: query: %w", err)
	}
	defer rows.Close()

	out := make(map[string][]domain.MatchHistAvgRow, len(xuids))
	for rows.Next() {
		var xuid string
		var row domain.MatchHistAvgRow
		if err := rows.Scan(
			&xuid,
			&row.Kills,
			&row.Deaths,
			&row.Assists,
			&row.HeadshotKills,
			&row.MaxKillingSpree,
			&row.PerfectKills,
			&row.PairName,
			&row.IsFirefight,
			&row.IsRanked,
			&row.DurationSeconds,
		); err != nil {
			return nil, fmt.Errorf("GetHistoryForAvgBulk scan: %w", err)
		}
		out[xuid] = append(out[xuid], row)
	}
	return out, rows.Err()
}

// GetPlayerAssistsModel retourne les coefs OLS expected_assists pour un mode.
// Retourne nil, SANS erreur, quand le mode n'a pas de modèle (`sql.ErrNoRows` : pas assez de
// données pour l'ajuster) : c'est une absence constatée, l'appelant bascule sur le fallback
// populationnel. La table `player_assists_model` est posée par la migration de tout player DB (les
// deux titres) : son absence, un Reopen impossible ou une ligne illisible sont des PANNES et remontent.
func (r *MatchViewRepo) GetPlayerAssistsModel(ctx context.Context, gameVariantName string) (*domain.PlayerAssistsModel, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	const q = `
		SELECT game_variant_name,
		       coef_intercept, coef_kills, coef_deaths,
		       coef_damage_dealt, coef_damage_taken, coef_mmr_delta,
		       r2, n_samples
		FROM player_assists_model
		WHERE game_variant_name = ?
		LIMIT 1
	`
	var m domain.PlayerAssistsModel
	rows, err := r.pdb.ReadDB().QueryRowRecovered(ctx, q, gameVariantName)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("MatchViewRepo.GetPlayerAssistsModel: %w", err)
	}
	defer rows.Close()
	if err := rows.Scan(
		&m.GameVariantName,
		&m.Intercept, &m.CoefKills, &m.CoefDeaths,
		&m.CoefDamageDealt, &m.CoefDamageTaken, &m.CoefMMRDelta,
		&m.R2, &m.N,
	); err != nil {
		return nil, fmt.Errorf("MatchViewRepo.GetPlayerAssistsModel scan: %w", err)
	}
	return &m, nil
}
