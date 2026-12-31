package duckdb

// patterns_repo.go — accès données du Pattern Engine v3.
//
// Déplacé depuis internal/api/handlers/patterns.go (refactor découplage Axe 1) :
// le handler ne fait plus d'accès DB ni de SQL ; il dépend de
// port.PatternsRepository, implémenté ici.
//
// Split cross-DB (ADR 0016) :
//   - Phase 1 (SharedReader) : match_participants + match_registry → stats brutes
//   - Phase 2 (Player) : player_match_enrichment + match_skill_rank → enrichissements
//   - Merge en Go + calcul des deltas LUSR/CSR

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/analysis/patterns"
	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/i18n"
)

// patternsLoadTimeout borne le chargement des données de patterns (3 queries
// cross-DB + merge). Valeur historique conservée du handler.
const patternsLoadTimeout = 30 * time.Second

// PatternsRepo charge les MatchRow analysées pour un joueur depuis DuckDB.
// Implémente port.PatternsRepository. Construit par joueur (porte un PlayerDB).
type PatternsRepo struct {
	pdb *PlayerDB
	// mapGroupRules : ce qui réunit plusieurs identifiants de carte (variantes de map_variants.toml,
	// republications d'une carte intégrée). Valeur zéro : les cartes restent seules.
	mapGroupRules analysis.MapGroupRules
}

// NewPatternsRepo construit le repo pour un joueur donné.
func NewPatternsRepo(pdb *PlayerDB) *PatternsRepo {
	return &PatternsRepo{pdb: pdb}
}

// WithMapGroupRules injecte les règles de regroupement des cartes du titre. Retourne le repo.
func (r *PatternsRepo) WithMapGroupRules(rules analysis.MapGroupRules) *PatternsRepo {
	r.mapGroupRules = rules
	return r
}

// LoadRows charge les données nécessaires à l'analyse de patterns.
//
//	Phase 1 (SharedReader) : stats brutes
//	Phase 2 (Player)       : enrichissements + ratings
//	Merge en Go + calcul des deltas LUSR/CSR
func (r *PatternsRepo) LoadRows(ctx context.Context, limit int) ([]patterns.MatchRow, error) {
	return r.loadRows(ctx, limit, nil, nil)
}

// LoadRowsBetween charge les matchs du joueur dont le début canonique tombe dans [since, until], sans
// plafond de nombre : la fenêtre seule borne la lecture.
func (r *PatternsRepo) LoadRowsBetween(ctx context.Context, since, until time.Time) ([]patterns.MatchRow, error) {
	return r.loadRows(ctx, 0, &since, &until)
}

// loadRows : limit > 0 plafonne les matchs les plus récents ; since et until (tous deux ou aucun) bornent
// par le début canonique.
func (r *PatternsRepo) loadRows(ctx context.Context, limit int, since, until *time.Time) ([]patterns.MatchRow, error) {
	ctx, cancel := context.WithTimeout(ctx, patternsLoadTimeout)
	defer cancel()

	shared, err := r.loadShared(ctx, limit, since, until)
	if err != nil {
		return nil, fmt.Errorf("loadPatternRows shared: %w", err)
	}
	if len(shared) == 0 {
		return nil, nil
	}

	matchIDs := make([]string, len(shared))
	for i, row := range shared {
		matchIDs[i] = row.MatchID
	}

	enrichMap, err := r.loadEnrichments(ctx, matchIDs)
	if err != nil {
		return nil, fmt.Errorf("loadPatternRows enrichments: %w", err)
	}

	skillMap, err := r.loadSkillRanks(ctx, matchIDs)
	if err != nil {
		return nil, fmt.Errorf("loadPatternRows skill_ranks: %w", err)
	}

	rows := mergePatternRows(shared, enrichMap, skillMap, games.EffectiveHpToKill(r.pdb.TitleSlug))
	computePatternSkillDeltas(rows)
	r.regrouperLesCartes(ctx, rows)
	return rows, nil
}

// ResolveMapLabels résout les noms de cartes (map_id -> nom) via le référentiel
// metadata du titre, dans la langue du contexte. Réutilise la primitive unifiée
// MetadataRepo.ResolveAssetNamesBulk (même chemin que match-view / career /
// filtres). Les map_id sans traduction sont absents du résultat (repli côté
// handler). Best-effort : si metadata n'est pas attaché, renvoie nil.
func (r *PatternsRepo) ResolveMapLabels(ctx context.Context, mapIDs []string) (map[string]string, error) {
	if len(mapIDs) == 0 || r.pdb == nil || r.pdb.Metadata == nil {
		return nil, nil
	}
	langs := PreferredLangsForLocale(ctxkeys.Locale(ctx))
	return NewMetadataRepoFromDB(r.pdb.Metadata).ResolveAssetNamesBulk(ctx, "map", mapIDs, langs)
}

// ResolveMapFilterKeys résout les noms de cartes avec une préférence de langue
// FIXE, celle de la langue par défaut (PreferredLangsForLocale(i18n.Default)), INDÉPENDANTE de la
// locale de la requête — la clé de filtrage stable des liens pattern→Solo (F7). Reproduit la
// convention du pipeline de filtres (mapUI = nom de la langue par défaut d'abord) : dans cette
// langue la résolution localisée et celle-ci coïncident ; dans une autre elles diffèrent (le lien
// doit matcher la clé, pas le libellé traduit). Best-effort : nil si metadata non attaché.
func (r *PatternsRepo) ResolveMapFilterKeys(ctx context.Context, mapIDs []string) (map[string]string, error) {
	if len(mapIDs) == 0 || r.pdb == nil || r.pdb.Metadata == nil {
		return nil, nil
	}
	langs := PreferredLangsForLocale(string(i18n.Default))
	return NewMetadataRepoFromDB(r.pdb.Metadata).ResolveAssetNamesBulk(ctx, "map", mapIDs, langs)
}

// patternSharedRow est le résultat intermédiaire de la phase 1.
type patternSharedRow struct {
	MatchID       string
	PlayedAt      time.Time
	Mode          string
	MapID         string
	Outcome       int
	DurationSec   int
	Kills         int
	Deaths        int
	Assists       int
	Accuracy      float64
	DamageDlt     float64
	DamageTkn     float64
	HeadshotKills int
	IsRanked      bool
	KDA           *float64 // kda natif (FDA net), nil si NULL (Halo 5) : dérivé au merge
}

// patternEnrichmentRow est le résultat intermédiaire de la phase 2 (player_match_enrichment).
type patternEnrichmentRow struct {
	PerfScore     *float64
	SessionID     string
	IsWithFriends bool
	EngageScore   *float64
	ResidualBrut  *float64
}

// patternSkillRankRow est le résultat intermédiaire de la phase 2 (match_skill_rank).
type patternSkillRankRow struct {
	RatingValue *float64
	RatingType  string
}

// loadShared exécute la phase 1 (SharedReader).
func (r *PatternsRepo) loadShared(ctx context.Context, limit int, since, until *time.Time) ([]patternSharedRow, error) {
	db, release, err := r.pdb.SharedReadDB().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("shared reader: %w", err)
	}
	defer release()

	q, args := r.sharedMatchesQuery(ctx, limit, since, until)
	sqlRows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer sqlRows.Close()

	var out []patternSharedRow
	var modeSrcs []patternModeSource
	for sqlRows.Next() {
		row, src, err := scanPatternSharedRow(sqlRows)
		if err != nil {
			return nil, err
		}
		out = append(out, row)
		modeSrcs = append(modeSrcs, src)
	}
	if err := sqlRows.Err(); err != nil {
		return nil, err
	}
	r.applyPatternModes(ctx, out, modeSrcs)
	return out, nil
}

// sharedMatchesQuery compose la requête des matchs du joueur et ses arguments (fenêtre et limite facultatives).
func (r *PatternsRepo) sharedMatchesQuery(ctx context.Context, limit int, since, until *time.Time) (string, []any) {
	// played_at : pattern timezone canonique du projet — start_time_utc est
	// TIMESTAMPTZ UTC garanti, fallback sur start_time AT TIME ZONE 'UTC' pour
	// les matchs sans start_time_utc (cf. media_repo, ADR add_start_time_utc).
	// Sources de MODE brutes (pair + game_variant) : le mode UI est dérivé après
	// coup via la convention centralisée analysis.ResolveModeUIWithVariant (pair,
	// sinon game_variant) — cf. applyPatternModes. On charge donc les 4 sources
	// séparément (les titres sans pair type Halo 5 n'ont que game_variant_id).
	args := []any{r.pdb.XUID}
	windowClause, limitClause := "", ""
	if since != nil && until != nil {
		windowClause = " AND " + StartTimeCanonicalSQL("r") + " >= ? AND " + StartTimeCanonicalSQL("r") + " <= ?"
		args = append(args, *since, *until)
	}
	if limit > 0 {
		limitClause = "\nLIMIT ?"
		args = append(args, limit)
	}
	q := `
SELECT
    r.match_id,
    ` + StartTimeCanonicalSQL("r") + ` AS played_at,
    r.pair_name, r.pair_name_fr,
    r.game_variant_id, r.game_variant_name,
    r.map_id,
    p.outcome,
    r.duration_seconds,
    p.kills, p.deaths, p.assists, p.kda, p.accuracy,
    p.damage_dealt, p.damage_taken, p.headshot_kills,
    ` + analysis.SQLKnownMMR("p.team_mmr") + ` IS NOT NULL AS is_ranked
FROM match_participants p
JOIN match_registry r USING (match_id)
WHERE p.xuid = ?` + r.pdb.masquage(ctx, "r") + windowClause + `
ORDER BY ` + StartTimeCanonicalSQL("r") + ` DESC` + limitClause
	return q, args
}

// scanPatternSharedRow lit une ligne de la requête de sharedMatchesQuery.
func scanPatternSharedRow(rows *sql.Rows) (patternSharedRow, patternModeSource, error) {
	var row patternSharedRow
	var playedAt sql.NullTime
	var src patternModeSource
	var pairEN, pairFR sql.NullString
	var accuracy, damageDlt, damageTkn sql.NullFloat64
	var isRanked sql.NullBool
	err := rows.Scan(
		&row.MatchID, &playedAt,
		&pairEN, &pairFR,
		&src.variantID, &src.variantName,
		&row.MapID,
		&row.Outcome, &row.DurationSec,
		&row.Kills, &row.Deaths, &row.Assists,
		&row.KDA, &accuracy, &damageDlt, &damageTkn, &row.HeadshotKills,
		&isRanked,
	)
	if err != nil {
		return row, src, err
	}
	src.pairName = i18n.FromColumns(pairEN.String, pairFR.String)
	if playedAt.Valid {
		row.PlayedAt = playedAt.Time
	}
	if accuracy.Valid {
		row.Accuracy = accuracy.Float64
	}
	if damageDlt.Valid {
		row.DamageDlt = damageDlt.Float64
	}
	if damageTkn.Valid {
		row.DamageTkn = damageTkn.Float64
	}
	if isRanked.Valid {
		row.IsRanked = isRanked.Bool
	}
	return row, src, nil
}

// patternModeSource porte les sources brutes du MODE d'un match (pair + variant),
// le temps de résoudre les noms de game_variant read-side (titres sans pair type
// Halo 5) avant de dériver le libellé de mode UI.
type patternModeSource struct {
	pairName    i18n.Text
	variantID   sql.NullString
	variantName sql.NullString
}

// applyPatternModes dérive out[i].Mode via la convention centralisée
// analysis.ResolveModeUIWithVariant (mode = pair, sinon game_variant). C'est LA
// MÊME source que le chokepoint modeUI du pipeline de filtres → le grouping
// by_mode des patterns ET le filter_key des liens pattern→Solo coïncident sur
// TOUS les titres (garantie F7 étendue à Halo 5, G2). Les titres sans pair
// n'écrivent que game_variant_id au registry (nom NULL) : le nom du variant est
// résolu FR-first read-side depuis asset_translations — préférence de langue FIXE
// fr→en, INDÉPENDANTE de la locale (= GameVariantNameFR du pipeline de filtres,
// même convention que ResolveMapFilterKeys). Sur Infinite (pair présent) aucun id
// n'est collecté → ZÉRO requête metadata (no-op strict, iso-comportement garanti).
func (r *PatternsRepo) applyPatternModes(ctx context.Context, out []patternSharedRow, srcs []patternModeSource) {
	variantNames := r.resolveVariantModeNames(ctx, collectVariantIDsNeedingName(srcs))
	for i := range out {
		s := srcs[i]
		variantFR := derefString(variantModePreferred(s, variantNames))
		mode := analysis.ResolveModeUIWithVariant(
			s.pairName,
			i18n.FromColumns(s.variantName.String, variantFR),
		)
		if mode != nil {
			out[i].Mode = *mode
		}
	}
}

// collectVariantIDsNeedingName retourne les game_variant_id distincts à résoudre :
// pair ABSENT (sinon le mode vient du pair, résolution inutile) ET nom de variant
// absent du registry ET id présent. Déclencheur = la DONNÉE (présence du pair),
// jamais le slug → title-agnostic.
func collectVariantIDsNeedingName(srcs []patternModeSource) []string {
	seen := make(map[string]struct{}, len(srcs))
	var ids []string
	for _, s := range srcs {
		if strings.TrimSpace(s.pairName[i18n.Fallback]) != "" || strings.TrimSpace(s.pairName[i18n.Default]) != "" {
			continue // pair présent → mode dérivé du pair, pas du variant
		}
		if strings.TrimSpace(s.variantName.String) != "" {
			continue // nom déjà porté par le registry
		}
		id := strings.TrimSpace(s.variantID.String)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids
}

// resolveVariantModeNames résout les noms de game_variant depuis asset_translations, langue par
// défaut d'abord (préférence FIXE, locale-indépendante — clé de mode
// stable, cf. ResolveMapFilterKeys). Best-effort : nil si metadata non attaché ou
// aucun id ; une erreur est loggée (WarnContext) puis dégrade sans casser (le mode
// by_mode retombe alors sur la valeur brute — règle logging n°3, pas d'avalage).
func (r *PatternsRepo) resolveVariantModeNames(ctx context.Context, variantIDs []string) map[string]string {
	if len(variantIDs) == 0 || r.pdb == nil || r.pdb.Metadata == nil {
		return nil
	}
	langs := PreferredLangsForLocale(string(i18n.Default))
	names, err := NewMetadataRepoFromDB(r.pdb.Metadata).ResolveAssetNamesBulk(ctx, "game_variant", variantIDs, langs)
	if err != nil {
		slog.WarnContext(ctx, "patterns: résolution des noms de game_variant échouée — mode by_mode dégradé", "err", err)
		return nil
	}
	return names
}

// variantModePreferred retourne le nom de game_variant FR-first pour la dérivation
// du mode : le nom du registry s'il est présent, sinon le nom résolu read-side
// (asset_translations). nil si aucun.
func variantModePreferred(s patternModeSource, resolved map[string]string) *string {
	if v := nullStringPtr(s.variantName); v != nil {
		return v
	}
	id := strings.TrimSpace(s.variantID.String)
	if id == "" {
		return nil
	}
	if name := strings.TrimSpace(resolved[id]); name != "" {
		return &name
	}
	return nil
}

// loadEnrichments charge les enrichissements depuis la DB joueur.
func (r *PatternsRepo) loadEnrichments(ctx context.Context, matchIDs []string) (map[string]patternEnrichmentRow, error) {
	if len(matchIDs) == 0 {
		return nil, nil
	}
	ph := Placeholders(len(matchIDs))
	q := fmt.Sprintf(`
SELECT match_id, performance_score, session_id, is_with_friends,
       engagement_score, engagement_score_brut AS residual_brut
FROM player_match_enrichment_latest
WHERE match_id IN (%s)`, ph)

	sqlRows, err := r.pdb.Player.QueryRecovered(ctx, q, ToAnySlice(matchIDs)...)
	if err != nil {
		return nil, err
	}
	defer sqlRows.Close()

	out := make(map[string]patternEnrichmentRow, len(matchIDs))
	for sqlRows.Next() {
		var matchID string
		var row patternEnrichmentRow
		var perfScore, engageScore, residualBrut sql.NullFloat64
		var sessionID sql.NullString
		var isWithFriends sql.NullBool
		if err := sqlRows.Scan(
			&matchID, &perfScore, &sessionID, &isWithFriends,
			&engageScore, &residualBrut,
		); err != nil {
			return nil, err
		}
		if perfScore.Valid {
			v := perfScore.Float64
			row.PerfScore = &v
		}
		if sessionID.Valid {
			row.SessionID = sessionID.String
		}
		if isWithFriends.Valid {
			row.IsWithFriends = isWithFriends.Bool
		}
		if engageScore.Valid {
			v := engageScore.Float64
			row.EngageScore = &v
		}
		if residualBrut.Valid {
			v := residualBrut.Float64
			row.ResidualBrut = &v
		}
		out[matchID] = row
	}
	return out, sqlRows.Err()
}

// loadSkillRanks charge les ratings depuis la DB joueur.
func (r *PatternsRepo) loadSkillRanks(ctx context.Context, matchIDs []string) (map[string]patternSkillRankRow, error) {
	if len(matchIDs) == 0 {
		return nil, nil
	}
	ph := Placeholders(len(matchIDs))
	q := fmt.Sprintf(`
SELECT match_id, rating_value, rating_type
FROM match_skill_rank_latest
WHERE match_id IN (%s)`, ph)

	sqlRows, err := r.pdb.Player.QueryRecovered(ctx, q, ToAnySlice(matchIDs)...)
	if err != nil {
		return nil, err
	}
	defer sqlRows.Close()

	out := make(map[string]patternSkillRankRow, len(matchIDs))
	for sqlRows.Next() {
		var matchID string
		var row patternSkillRankRow
		var ratingValue sql.NullFloat64
		if err := sqlRows.Scan(&matchID, &ratingValue, &row.RatingType); err != nil {
			return nil, err
		}
		if ratingValue.Valid {
			v := ratingValue.Float64
			row.RatingValue = &v
		}
		out[matchID] = row
	}
	return out, sqlRows.Err()
}

// mergePatternRows assemble les résultats des 3 phases en []patterns.MatchRow.
func mergePatternRows(shared []patternSharedRow, enrichMap map[string]patternEnrichmentRow, skillMap map[string]patternSkillRankRow, effectiveHpToKill float64) []patterns.MatchRow {
	out := make([]patterns.MatchRow, 0, len(shared))
	for _, s := range shared {
		cy := analysis.ComputeCombatYield(s.Kills, s.Assists, s.DamageDlt, s.DamageTkn, s.Deaths, effectiveHpToKill)
		hsRate := 0.0
		if s.Kills > 0 {
			hsRate = float64(s.HeadshotKills) / float64(s.Kills)
		}
		row := patterns.MatchRow{
			MatchID:  s.MatchID,
			PlayedAt: s.PlayedAt,
			// Mode déjà dérivé + normalisé par applyPatternModes (convention
			// centralisée pair-sinon-variant, FR-first) — ne PAS re-normaliser.
			Mode:        s.Mode,
			MapID:       s.MapID,
			Outcome:     s.Outcome,
			IsRanked:    s.IsRanked,
			DurationSec: s.DurationSec,
			Kills:       s.Kills,
			Deaths:      s.Deaths,
			Assists:     s.Assists,
			Accuracy:    s.Accuracy,
			OC:          cy.OffensiveConversion,
			DR:          cy.DefensiveResistance,
			HSRate:      hsRate,
		}
		// FDA net du match (ADR 0006) : valeur native, sinon dérivée des compteurs au même net.
		row.KDA = analysis.AggregateKDA(s.Kills, s.Assists, s.Deaths, 1)
		if s.KDA != nil {
			row.KDA = *s.KDA
		}

		if enr, ok := enrichMap[s.MatchID]; ok {
			row.PerfScore = enr.PerfScore
			row.SessionID = enr.SessionID
			row.IsWithFriends = enr.IsWithFriends
			row.EngageScore = enr.EngageScore
			row.ResidualBrut = enr.ResidualBrut
		}
		if sk, ok := skillMap[s.MatchID]; ok {
			if sk.RatingValue != nil {
				v := *sk.RatingValue
				switch sk.RatingType {
				case "LUSR":
					row.DeltaLUSR = &v
				case "CSR":
					row.CSRValue = &v
				}
			}
		}
		out = append(out, row)
	}
	return out
}

// computePatternSkillDeltas calcule les deltas LUSR/CSR entre matchs consécutifs.
// Les rows arrivent DESC (plus récent en premier) ; on trie ASC pour calculer
// les deltas puis on remet DESC.
func computePatternSkillDeltas(rows []patterns.MatchRow) {
	if len(rows) < 2 {
		return
	}
	// Trier ASC par PlayedAt
	sort.SliceStable(rows, func(i, j int) bool {
		return rows[i].PlayedAt.Before(rows[j].PlayedAt)
	})
	// Calculer les deltas LUSR
	for i := 1; i < len(rows); i++ {
		if rows[i].DeltaLUSR != nil && rows[i-1].DeltaLUSR != nil {
			delta := *rows[i].DeltaLUSR - *rows[i-1].DeltaLUSR
			rows[i].DeltaLUSR = &delta
		}
	}
	if len(rows) > 0 {
		rows[0].DeltaLUSR = nil // pas de delta pour le premier match
	}
	// Calculer les deltas CSR
	for i := 1; i < len(rows); i++ {
		if rows[i].CSRValue != nil && rows[i-1].CSRValue != nil {
			delta := *rows[i].CSRValue - *rows[i-1].CSRValue
			rows[i].DeltaCSR = &delta
		}
	}
	if len(rows) > 0 {
		rows[0].DeltaCSR = nil
	}
	// Remettre DESC
	sort.SliceStable(rows, func(i, j int) bool {
		return rows[i].PlayedAt.After(rows[j].PlayedAt)
	})
}

// regrouperLesCartes remplace l'identifiant de carte de chaque ligne par celui de la carte de BASE de son
// groupe : les motifs « par carte » (patterns.analyzeByMap) comptent une variante sous sa carte de base, et
// les libellés (ResolveMapLabels) se résolvent sur l'identifiant de base. Une lecture des groupes en échec
// est journalisée puis dégradée : les variantes restent seules.
func (r *PatternsRepo) regrouperLesCartes(ctx context.Context, rows []patterns.MatchRow) {
	groupes, err := lireGroupesDeCartes(ctx, r.pdb, r.mapGroupRules)
	if err != nil {
		slog.WarnContext(ctx, "patterns: groupes de cartes illisibles, variantes laissées seules", "err", err)
		return
	}
	for i := range rows {
		rows[i].MapID = groupes.Groups.Groupe(rows[i].MapID)
	}
}
