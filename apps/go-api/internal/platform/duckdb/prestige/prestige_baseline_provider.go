// Package duckdb — BaselineProvider pour le titre Halo Infinite.
//
// Implémente prestige.BaselineProvider en lisant les match_participants
// existants depuis shared_matches_v2.duckdb et la métrique demandée. La mesure de chaque
// métrique (expression SQL et genre) vient de la table de prestige_metric_expr.go.

package prestige

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/duckdb/sqlfrag"
	"levelup/go-api/internal/prestige"
)

// Nom de colonne match_participants partagé par la table des métriques (lint goconst).
const metricColAccuracy = "accuracy"

// defaultRecentWindow : nombre de matchs lus quand l'appelant ne donne pas de fenêtre.
const defaultRecentWindow = 20

// HaloBaselineProvider lit les matchs d'UN joueur Halo Infinite pour fournir baseline,
// percentile et mesures au module Prestige.
//
// Il reçoit un duckdb.SharedReader (pas un *duckdb.DB) pour coordonner avec le
// SharedDBProvider (cycle RO↔RW).
//
// ─── IDENTITÉ LIÉE À LA CONSTRUCTION ───
//
// Le provider est LIÉ à un joueur : son xuid est figé au moment où le composition
// root le construit, à partir de PlayerDB.XUID (déjà résolu par
// config.ResolvePlayer depuis db_profiles.json / DemoRoster). Aucune méthode ne
// prend d'identité en paramètre : un player_slug applicatif ("JGtm") ne ramène jamais une
// ligne de `WHERE mp.xuid = ?` (identité Xbox), et deux identités dans un même type `string`
// s'intervertissent sans erreur. Supprimer le paramètre supprime le transport, donc
// l'inversion.
//
// Garde-rail : xuid_identity_ratchet_test.go (une requête sur `xuid` dans une
// fonction qui prend un paramètre d'identité applicative = échec CI). Le prédicat joueur
// `WHERE mp.xuid = ?` reste donc écrit DANS chacune des fonctions de lecture publiques, et le
// constructeur de requête (measureBase) le reçoit en argument.
type HaloBaselineProvider struct {
	reader duckdb.SharedReader
	// xuid — identité XBOX du joueur servi par ce provider. C'est la SEULE
	// identité que `match_participants.xuid` accepte. Jamais un player_slug.
	xuid     string
	resolver metricResolver
	// withoutExcluded : clause des matchs que le joueur a exclus de ses statistiques ; nil = aucun.
	withoutExcluded func(ctx context.Context, matchIDCol string) string
}

// NewHaloBaselineProvider construit le provider pour UN joueur, depuis un
// duckdb.SharedReader et le xuid DÉJÀ RÉSOLU de ce joueur.
//
// Côté caller : passer pdb.SharedReadDB() (Provider B-swap, fallback transparent
// vers LegacySharedReader(pdb.Shared) si Provider absent) et pdb.XUID — les deux
// proviennent du MÊME PlayerDB, ce qui interdit de croiser le shared d'un joueur
// avec l'identité d'un autre. Ne PAS introduire ici une résolution slug→xuid
// maison : la résolution canonique est celle de config.ResolvePlayer (règle des
// ≤ 2 copies, CLAUDE.md n°6).
func NewHaloBaselineProvider(reader duckdb.SharedReader, playerXUID string) *HaloBaselineProvider {
	return &HaloBaselineProvider{reader: reader, xuid: playerXUID}
}

// WithMedalIDResolver injecte la résolution des noms de médailles (`medal:Overkill`) vers leur
// identifiant, lue dans le référentiel metadata. Sans elle, une métrique de médaille n'est pas
// mesurable (aucun match servi, trace d'avertissement). Chaînable.
func (p *HaloBaselineProvider) WithMedalIDResolver(fn MedalIDResolver) *HaloBaselineProvider {
	p.resolver = metricResolver{medalIDs: fn}
	return p
}

// WithoutExcluded injecte la clause des matchs que le joueur a exclus de ses statistiques
// (PlayerDB.SQLWithoutExcluded) : ils ne comptent ni dans la référence ni dans la progression. Chaînable.
func (p *HaloBaselineProvider) WithoutExcluded(clause func(ctx context.Context, matchIDCol string) string) *HaloBaselineProvider {
	p.withoutExcluded = clause
	return p
}

// playerWhere : le prédicat des matchs du joueur (un paramètre, son xuid), matchs exclus retirés.
func (p *HaloBaselineProvider) playerWhere(ctx context.Context) string {
	where := " WHERE mp.xuid = ?"
	if p.withoutExcluded != nil {
		where += p.withoutExcluded(ctx, "mp.match_id")
	}
	return where
}

// Compile-time assertion.
var _ prestige.BaselineProvider = (*HaloBaselineProvider)(nil)

// missingXUID trace et signale l'absence de xuid : sans xuid aucun match n'est attribuable,
// dégradation VISIBLE avant de rendre « rien » (CLAUDE.md n°3).
func (p *HaloBaselineProvider) missingXUID(ctx context.Context, metric, impact string) bool {
	if p.xuid != "" {
		return false
	}
	slog.ErrorContext(ctx, "prestige_baseline_provider_missing_xuid",
		"metric", metric, "impact", impact,
		"fix", "vérifier le xuid du joueur dans db_profiles.json (PlayerDB.XUID vide)")
	return true
}

// RecentMatches retourne les N derniers matchs PvP du joueur LIÉ à ce provider,
// avec la valeur de la métrique demandée (une ligne par match mesuré, du plus récent au plus
// ancien). Aucun paramètre d'identité (cf. doc du type) : le premier paramètre string est le
// titleSlug : la base partagée est déjà isolée PAR CHEMIN pour le titre (ADR 0008), le slug
// ne sert qu'à exclure la Campagne et à résoudre les constantes du titre.
//
// Une métrique hors de la table de prestige_metric_expr.go rend 0 match, sans erreur. Un match
// où la valeur n'existe pas (attendus inconnus, aucune mort) n'est pas mesuré : il ne compte ni
// dans la fenêtre ni dans la moyenne. Pour un agrégat (cartes, modes distincts), la valeur d'un
// match est 1 à la première apparition de la clé dans la fenêtre lue.
func (p *HaloBaselineProvider) RecentMatches(ctx context.Context, titleSlug, metric string, window int) ([]prestige.MatchData, error) {
	if p.missingXUID(ctx, metric, "baseline vide, jauge à 0 et objectif figé pour ce joueur") {
		return nil, nil
	}
	spec, ok := p.resolver.resolve(ctx, titleSlug, metric)
	if !ok {
		return nil, nil
	}
	if window <= 0 {
		window = defaultRecentWindow
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Timestamp : fragment canonique partagé (CLAUDE.md n°8), jamais `start_time` brut.
	value := spec.valueSQL()
	if spec.aggregate() {
		value = spec.firstSeenSQL("b.st", "")
	}
	playerWhere := p.playerWhere(ctx)
	q := "WITH " + spec.filmCTE() + measureBase(spec, titleSlug, playerWhere, measureBounds{limit: true}) +
		" SELECT b.match_id, b.st, " + value + measureFrom(spec) + " ORDER BY b.st DESC"

	db, release, err := p.reader.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("HaloBaselineProvider.RecentMatches: shared reader: %w", err)
	}
	defer release()

	scope, err := filmScope(ctx, db, spec, playerScope{xuid: p.xuid, where: playerWhere, titleSlug: titleSlug}, time.Time{}, filmCandidateCap)
	if err != nil {
		return nil, fmt.Errorf("HaloBaselineProvider.RecentMatches: %w", err)
	}
	rows, err := db.QueryContext(ctx, q, append(spec.filmArgs(scope), p.xuid, window)...)
	if err != nil {
		return nil, fmt.Errorf("HaloBaselineProvider.RecentMatches: %w", err)
	}
	defer rows.Close()

	out, err := scanRecentMatches(rows)
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		// Légitime pour un joueur neuf, suspect sinon : tracer le couple
		// (xuid, métrique) rend un futur défaut d'attribution diagnosticable
		// sans instrumentation ad hoc.
		slog.DebugContext(ctx, "prestige_baseline_provider_no_matches",
			"xuid", p.xuid, "metric", metric)
	}
	return out, nil
}

// CumulativeSince retourne le CUMUL de `metric` sur les matchs du joueur LIÉ à ce
// provider dont le début est >= since, et le nombre de matchs mesurés : la somme des valeurs
// par match, ou le nombre de valeurs distinctes pour un agrégat (cartes, modes).
//
// Aucun plafond de fenêtre — c'est la raison d'être de la méthode. Un objectif
// cumulatif (« 220 tirs à la tête ») porte sur un total dont la profondeur n'a pas de raison
// de tenir dans les 20 matchs de la fenêtre baseline ; passer par RecentMatches tronquerait
// la somme sans le dire. La seule borne est `since` (created_at du défi) : elle interdit
// qu'un défi se complète rétroactivement avec l'historique antérieur à sa création.
//
// Aucun paramètre d'identité (cf. doc du type) ; le premier string est le titleSlug : base
// partagée isolée par chemin (ADR 0008), le slug ne sert qu'à exclure la Campagne et à
// résoudre les constantes du titre.
func (p *HaloBaselineProvider) CumulativeSince(ctx context.Context, titleSlug, metric string, since time.Time) (float64, int, error) {
	if p.missingXUID(ctx, metric, "cumul à 0, jauge figée pour ce joueur") {
		return 0, 0, nil
	}
	spec, ok := p.resolver.resolve(ctx, titleSlug, metric)
	if !ok {
		slog.DebugContext(ctx, "prestige_cumulative_metric_unmapped", "metric", metric)
		return 0, 0, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	bounds := measureBounds{since: !since.IsZero()}
	sel := "COALESCE(SUM(" + spec.valueSQL() + "), 0), COUNT(*)"
	if spec.aggregate() {
		sel = "COUNT(DISTINCT " + spec.distinct + "), COUNT(*)"
	}
	playerWhere := p.playerWhere(ctx)
	q := "WITH " + spec.filmCTE() + measureBase(spec, titleSlug, playerWhere, bounds) +
		" SELECT " + sel + measureFrom(spec)

	db, release, err := p.reader.Get(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("HaloBaselineProvider.CumulativeSince: shared reader: %w", err)
	}
	defer release()

	scope, err := filmScope(ctx, db, spec, playerScope{xuid: p.xuid, where: playerWhere, titleSlug: titleSlug}, since, 0)
	if err != nil {
		return 0, 0, fmt.Errorf("HaloBaselineProvider.CumulativeSince: %w", err)
	}
	args := append(spec.filmArgs(scope), p.xuid)
	if bounds.since {
		args = append(args, since.UTC())
	}

	var (
		total float64
		n     int
	)
	if err := db.QueryRowContext(ctx, q, args...).Scan(&total, &n); err != nil {
		return 0, 0, fmt.Errorf("HaloBaselineProvider.CumulativeSince: %w", err)
	}
	return total, n, nil
}

// SliceValues découpe les `slices` dernières périodes de `sliceDays` jours (la plus récente
// d'abord, la dernière finissant à `now`) et rend la valeur de `metric` sur chacune : le cumul
// (somme, ou valeurs distinctes d'un agrégat) quand cumulative est vrai, la moyenne des
// matchs mesurés sinon. Une période sans match mesuré vaut 0. Sert la preuve d'atteignabilité
// du coach (« cette cible a déjà été atteinte »), qui compte des périodes de même durée.
//
// Aucun paramètre d'identité (cf. doc du type).
func (p *HaloBaselineProvider) SliceValues(ctx context.Context, titleSlug, metric string, cumulative bool, sliceDays, slices int, now time.Time) ([]float64, error) {
	if sliceDays <= 0 || slices <= 0 {
		return nil, nil
	}
	if p.missingXUID(ctx, metric, "preuve d'atteignabilité vide pour ce joueur") {
		return nil, nil
	}
	spec, ok := p.resolver.resolve(ctx, titleSlug, metric)
	if !ok {
		return nil, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	sliceSeconds := float64(sliceDays) * 24 * 3600
	oldest := now.Add(-time.Duration(slices) * time.Duration(sliceDays) * 24 * time.Hour)
	agg := sliceAggregateSQL(spec, cumulative)
	playerWhere := p.playerWhere(ctx)
	q := "WITH " + spec.filmCTE() + measureBase(spec, titleSlug, playerWhere, measureBounds{since: true}) +
		" SELECT CAST(FLOOR((? - epoch(b.st)) / ?) AS INTEGER) AS k, " + agg +
		measureFrom(spec) + " GROUP BY k"

	db, release, err := p.reader.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("HaloBaselineProvider.SliceValues: shared reader: %w", err)
	}
	defer release()

	scope, err := filmScope(ctx, db, spec, playerScope{xuid: p.xuid, where: playerWhere, titleSlug: titleSlug}, oldest, 0)
	if err != nil {
		return nil, fmt.Errorf("HaloBaselineProvider.SliceValues: %w", err)
	}
	rows, err := db.QueryContext(ctx, q, append(spec.filmArgs(scope), p.xuid, oldest.UTC(), float64(now.Unix()), sliceSeconds)...)
	if err != nil {
		return nil, fmt.Errorf("HaloBaselineProvider.SliceValues: %w", err)
	}
	defer rows.Close()

	return scanSliceValues(rows, slices)
}

// sliceAggregateSQL rend l agrégat d une période : valeurs distinctes pour un agrégat, somme pour un cumul,
// moyenne des matchs mesurés sinon.
func sliceAggregateSQL(spec metricSpec, cumulative bool) string {
	switch {
	case spec.aggregate():
		return "COUNT(DISTINCT " + spec.distinct + ")"
	case cumulative:
		return "SUM(" + spec.valueSQL() + ")"
	}
	return "AVG(" + spec.valueSQL() + ")"
}

// scanSliceValues range les valeurs (indice de période, valeur) ; un indice hors des périodes est ignoré.
func scanSliceValues(rows *sql.Rows, slices int) ([]float64, error) {
	out := make([]float64, slices)
	for rows.Next() {
		var (
			k int
			v sql.NullFloat64
		)
		if err := rows.Scan(&k, &v); err != nil {
			return nil, fmt.Errorf("HaloBaselineProvider.SliceValues: scan: %w", err)
		}
		if k >= 0 && k < slices && v.Valid {
			out[k] = v.Float64
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("HaloBaselineProvider.SliceValues: rows: %w", err)
	}
	return out, nil
}

// measureBounds : bornes optionnelles du jeu de matchs mesuré (since = `AND début >= ?`,
// limit = `ORDER BY début DESC LIMIT ?`), dans l'ordre des paramètres de la requête.
type measureBounds struct {
	since bool
	limit bool
}

// measureBase construit le CTE `base` : les matchs mesurés du joueur désigné par playerWhere
// (le prédicat `WHERE mp.xuid = ?` du caller, premier paramètre), sans la Campagne du titre,
// où la valeur existe (garde de la métrique), éventuellement bornés. Il porte l'identifiant du
// match, le joueur et le début canonique `st`. Paramètres dans l'ordre : joueur, since, limit.
func measureBase(spec metricSpec, titleSlug, playerWhere string, bounds measureBounds) string {
	st := duckdb.StartTimeCanonicalSQL("mr")
	where := playerWhere + sqlfrag.SQLExcludeCampaignVariants(titleSlug, "mr")
	if spec.guard != "" {
		where += " AND (" + spec.guard + ")"
	}
	if bounds.since {
		where += " AND " + st + " >= ?"
	}
	q := "base AS (SELECT mp.match_id AS match_id, mp.xuid AS xuid, " + st + " AS st" +
		" FROM match_participants mp JOIN match_registry mr ON mr.match_id = mp.match_id" +
		spec.filmJoinSQL("mp.match_id", "mp.xuid") + where
	if bounds.limit {
		q += " ORDER BY st DESC LIMIT ?"
	}
	return q + ")"
}

// measureFrom : la suite des requêtes de mesure — les lignes de `base` retrouvées dans
// match_participants (valeur du match) et match_registry (carte, mode, classé), avec les
// totaux de médailles quand la mesure en compte.
func measureFrom(spec metricSpec) string {
	return " FROM base b" +
		" JOIN match_participants mp ON mp.match_id = b.match_id AND mp.xuid = b.xuid" +
		" JOIN match_registry mr ON mr.match_id = b.match_id" +
		spec.filmJoinSQL("b.match_id", "b.xuid") +
		spec.medalJoinSQL("SELECT match_id FROM base", "b.match_id", "b.xuid")
}

// scanRecentMatches matérialise les lignes de RecentMatches.
//
// StartedAt passe par un sql.NullTime : un match dont les DEUX colonnes de date
// sont NULL (registre incomplet) ne doit pas faire échouer la lecture ENTIÈRE —
// ce qui reviendrait à figer de nouveau tous les objectifs du joueur, cette
// fois pour une ligne isolée.
func scanRecentMatches(rows *sql.Rows) ([]prestige.MatchData, error) {
	var out []prestige.MatchData
	for rows.Next() {
		var (
			m       prestige.MatchData
			started sql.NullTime
		)
		if err := rows.Scan(&m.MatchID, &started, &m.MetricValue); err != nil {
			return nil, fmt.Errorf("HaloBaselineProvider.RecentMatches: scan: %w", err)
		}
		m.StartedAt = started.Time
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("HaloBaselineProvider.RecentMatches: rows: %w", err)
	}
	return out, nil
}

// PopulationPercentile renvoie la position approximative de la cible
// dans la population active sur la métrique.
//
// Approximation : la part des joueurs (au moins 5 matchs mesurés sur 30 jours) dont la moyenne
// de la métrique est sous la cible. Une métrique d'agrégat ou de médailles n'a pas de moyenne par
// match : valeurs neutres (0.5, 0), le plafond de population est alors désactivé côté palier.
func (p *HaloBaselineProvider) PopulationPercentile(ctx context.Context, titleSlug, metric string, target float64) (float64, int, error) {
	spec, ok := p.resolver.resolve(ctx, titleSlug, metric)
	if !ok || !spec.populationReadable() {
		return 0.5, 0, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	guard := ""
	if spec.guard != "" {
		guard = " AND (" + spec.guard + ")"
	}
	q := fmt.Sprintf(`
		WITH player_avgs AS (
			SELECT mp.xuid, AVG(%s) AS avg_metric, COUNT(*) AS n
			FROM match_participants mp
			JOIN match_registry mr ON mr.match_id = mp.match_id
			WHERE mr.start_time > NOW() - INTERVAL 30 DAY%s
			GROUP BY mp.xuid
			HAVING COUNT(*) >= 5
		)
		SELECT
			COALESCE(SUM(CASE WHEN avg_metric < ? THEN 1 ELSE 0 END), 0) AS below,
			COUNT(*) AS total
		FROM player_avgs
	`, spec.valueSQL(), guard)

	db, release, err := p.reader.Get(ctx)
	if err != nil {
		// Erreur non bloquante : retourner valeurs neutres (cap désactivé).
		slog.WarnContext(ctx, "prestige_population_percentile_unavailable", "err", err, "metric", metric)
		return 0.5, 0, nil
	}
	defer release()

	var below, total int
	if err := db.QueryRowContext(ctx, q, target).Scan(&below, &total); err != nil {
		slog.WarnContext(ctx, "prestige_population_percentile_unavailable", "err", err, "metric", metric)
		return 0.5, 0, nil
	}
	if total == 0 {
		return 0.5, 0, nil
	}
	return float64(below) / float64(total), total, nil
}
