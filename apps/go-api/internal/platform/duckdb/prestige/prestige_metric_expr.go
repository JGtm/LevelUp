package prestige

// prestige_metric_expr.go — la table « métrique -> expression SQL + genre » qui dit COMMENT le
// serveur mesure chaque métrique d'un objectif (catalogue de modèles, grammaire du coach, défis
// d'escouade). Source unique : RecentMatches, CumulativeSince, SliceValues (joueur) et
// SquadMatchMetrics (escouade) lisent tous cette table ; aucune ne recopie une expression.
//
// Deux genres :
//   - par match : l'expression donne la valeur d'UN match ; une fenêtre se lit match par match,
//     un cumul est la somme, une tranche de temps est la somme (cumul) ou la moyenne (seuil) ;
//   - par match du film : un cas du genre « par match » dont la valeur vient d'une vue du film
//     (prestige_metric_film.go) ; un match sans elle n'est pas mesuré ;
//   - agrégat : la valeur n'existe que sur un ensemble de matchs (cartes ou modes distincts) ;
//     un cumul est le nombre de valeurs distinctes de la clé, et une lecture match par match
//     rend 1 pour la première apparition de la clé dans l'ensemble lu, 0 ensuite.
//
// Une métrique absente de la table n'est pas mesurable : le catalogue ou la grammaire qui la
// porte est refusé par TestCatalogueEtGrammaireSontMesurables.

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
)

// Préfixe d'une métrique qui compte une médaille par son nom anglais (`medal:Overkill`).
const medalMetricPrefix = "medal:"

// Échelle du taux de victoire d'un match : 100 pour une victoire, 0 sinon. La moyenne d'une
// fenêtre est donc un pourcentage, l'échelle des cibles du catalogue et de l'évaluateur.
const winRateMatchScale = 100.0

// Noms canoniques des métriques de la table (les alias FieldXxx et les noms de la grammaire s'y
// ramènent par metricAliases). Centralisés : goconst et lisibilité.
const (
	metricKDA              = "kda"
	metricKDR              = "kd"
	metricKills            = "kills"
	metricDeaths           = "deaths"
	metricHeadshotKills    = "headshot_kills"
	metricDamageDealt      = "damage_dealt"
	metricWinRate          = "win_rate"
	metricKillsVsExpected  = "kills_vs_expected"
	metricKillsTotal       = "kills_total"
	metricModesPlayed      = "modes_played_distinct"
	metricDeathsVsExpected = "deaths_vs_expected"
)

// metricAliases ramène chaque orthographe acceptée à la clé canonique de la table.
var metricAliases = map[string]string{
	"FieldKDA":              metricKDA,
	"FieldKDR":              metricKDR,
	"FieldAccuracy":         metricColAccuracy,
	"FieldKills":            metricKills,
	"FieldDeaths":           metricDeaths,
	"FieldAssists":          "assists",
	"FieldHeadshotKills":    metricHeadshotKills,
	"FieldMeleeKills":       "melee_kills",
	"FieldGrenadeKills":     "grenade_kills",
	"FieldPowerWeaponKills": "power_weapon_kills",
	"FieldDamageDealt":      metricDamageDealt,
	"FieldPersonalScore":    "personal_score",
	"FieldMaxKillingSpree":  "max_killing_spree",
	"FieldWinRate":          metricWinRate,
	// Noms de la grammaire du coach : le cumul de frags ou de têtes est la somme par match.
	metricKillsTotal:   metricKills,
	"headshots_total":  metricHeadshotKills,
	"avg_damage_dealt": metricDamageDealt,
}

// metricSpec décrit la mesure d'une métrique.
type metricSpec struct {
	// expr : valeur d'UN match en SQL, sur les alias mp (match_participants) et mr
	// (match_registry), et med.n (total de médailles du match) quand medalIDs est renseigné.
	// Inutilisée pour un agrégat.
	expr string
	// guard : condition SQL sous laquelle la valeur existe (« attendus connus », « au moins une
	// mort »). Un match qui ne la tient pas n'est pas mesuré : il n'est ni dans la fenêtre ni
	// dans la moyenne. Vide = toujours mesuré.
	guard string
	// distinct : clé SQL d'un agrégat (cartes, modes). Non vide = genre agrégat.
	distinct string
	// medalIDs : identifiants de médailles comptés (genre par match, via v_medals_earned).
	medalIDs []int64
	// film : source de la valeur quand elle vient du film (genre par match, alias fm.v) ; un match
	// sans la valeur n'est pas mesuré. Cf. prestige_metric_film.go.
	film *filmSource
}

// aggregate dit si la métrique est du genre agrégat.
func (s metricSpec) aggregate() bool { return s.distinct != "" }

// plainColumn : valeur d'un match = une colonne de match_participants.
func plainColumn(col string) metricSpec {
	return metricSpec{expr: "COALESCE(CAST(mp." + col + " AS DOUBLE), 0)"}
}

// staticMetricSpecs : les métriques qui ne dépendent ni du titre ni d'un nom de médaille.
var staticMetricSpecs = map[string]metricSpec{
	metricKDA: plainColumn("kda"),
	// KDR = frags / morts (ADR 0006), plancher d'une mort comme analysis.KDR : la base réelle n'a pas de colonne `kd`.
	metricKDR:            {expr: "CAST(mp.kills AS DOUBLE) / GREATEST(1, mp.deaths)"},
	metricColAccuracy:    plainColumn("accuracy"),
	metricKills:          plainColumn("kills"),
	metricDeaths:         plainColumn("deaths"),
	"assists":            plainColumn("assists"),
	metricHeadshotKills:  plainColumn("headshot_kills"),
	"melee_kills":        plainColumn("melee_kills"),
	"grenade_kills":      plainColumn("grenade_kills"),
	"power_weapon_kills": plainColumn("power_weapon_kills"),
	metricDamageDealt:    plainColumn("damage_dealt"),
	"personal_score":     plainColumn("personal_score"),
	"max_killing_spree":  plainColumn("max_killing_spree"),
	"matches_played":     {expr: "1.0"},
	metricWinRate:        {expr: fmt.Sprintf("CASE WHEN mp.outcome = %d THEN %v ELSE 0.0 END", domain.OutcomeWin, winRateMatchScale)},
	"ranked_wins":        {expr: fmt.Sprintf("CASE WHEN COALESCE(mr.is_ranked, FALSE) AND mp.outcome = %d THEN 1.0 ELSE 0.0 END", domain.OutcomeWin)},
	metricKillsVsExpected: {
		// Frags du match sur frags attendus : la définition de la note de performance
		// (analysis.computeCompositeScore). Les attendus infinis existent en base : isfinite.
		guard: "mp.kills_expected > 0 AND isfinite(mp.kills_expected)",
		expr:  "CAST(mp.kills AS DOUBLE) / mp.kills_expected",
	},
	metricDeathsVsExpected: {
		// Morts attendues sur morts du match (au moins 1) : même source, même plancher.
		guard: "mp.deaths_expected > 0 AND isfinite(mp.deaths_expected)",
		expr:  "mp.deaths_expected / GREATEST(1, mp.deaths)",
	},
	// Dégâts par frag (moins est mieux) : la définition de la mesure du profil, sur les matchs qui ont au
	// moins un frag.
	"damage_per_kill": {
		guard: "mp.kills > 0",
		expr:  "CAST(mp.damage_dealt AS DOUBLE) / mp.kills",
	},
	"assists_per_kill": {
		guard: "mp.kills > 0",
		expr:  "CAST(mp.assists AS DOUBLE) / mp.kills",
	},
	"kills_per_min": {
		guard: "mp.time_played_seconds > 0",
		expr:  "mp.kills * 60.0 / mp.time_played_seconds",
	},
	"damage_per_min": {
		guard: "mp.time_played_seconds > 0",
		expr:  "mp.damage_dealt * 60.0 / mp.time_played_seconds",
	},
	"maps_played_distinct": {distinct: "mr.map_id", guard: "mr.map_id IS NOT NULL"},
	metricModesPlayed:      {distinct: "mr.game_variant_id", guard: "mr.game_variant_id IS NOT NULL"},
}

// titleMetricSpec rend les métriques qui dépendent du titre : la vie effective à abattre
// (rendement offensif et résistance défensive, analysis/combat_yield.go).
func titleMetricSpec(canonical, titleSlug string) (metricSpec, bool) {
	hp := strconv.FormatFloat(games.EffectiveHpToKill(titleSlug), 'f', -1, 64)
	switch canonical {
	case "defensive_resistance":
		// damage_taken / (vie effective * morts) : « dégâts encaissés par mort » rapportés à la
		// vie d'un joueur, l'échelle des cibles du catalogue (1,05 à 1,70).
		return metricSpec{
			guard: "mp.damage_taken > 0 AND mp.deaths > 0",
			expr:  "mp.damage_taken / (" + hp + " * mp.deaths)",
		}, true
	case "offensive_conversion":
		// vie effective * frags équivalents / dégâts infligés : FragEquivalents donne le poids
		// d'une assistance (un tiers, ou zéro si le réglage les exclut).
		assistWeight := strconv.FormatFloat(analysis.FragEquivalents(0, 1), 'f', -1, 64)
		return metricSpec{
			guard: "mp.damage_dealt > 0",
			expr:  hp + " * (CAST(mp.kills AS DOUBLE) + mp.assists * CAST(" + assistWeight + " AS DOUBLE)) / mp.damage_dealt",
		}, true
	}
	return metricSpec{}, false
}

// MedalIDResolver rend le medal_name_id de chaque nom anglais de médaille connu du référentiel
// (metadata). Un nom inconnu est absent du résultat.
type MedalIDResolver func(ctx context.Context, namesEN []string) (map[string]int64, error)

// metricResolver résout une métrique en sa mesure. Les noms de médailles passent par medalIDs.
type metricResolver struct {
	medalIDs MedalIDResolver
}

// canonicalMetric ramène une orthographe de métrique à sa clé canonique.
func canonicalMetric(metric string) string {
	m := strings.TrimSpace(metric)
	if c, ok := metricAliases[m]; ok {
		return c
	}
	return m
}

// metricIsMeasurable dit si la table sait mesurer `metric`, sans consulter le référentiel des
// médailles : la forme du nom suffit (garde du catalogue et de la grammaire).
func metricIsMeasurable(metric string) bool {
	m := canonicalMetric(metric)
	if strings.HasPrefix(m, medalMetricPrefix) {
		return strings.TrimPrefix(m, medalMetricPrefix) != ""
	}
	if _, ok := staticMetricSpecs[m]; ok {
		return true
	}
	if _, ok := filmMetricSpecs[m]; ok {
		return true
	}
	_, ok := titleMetricSpec(m, "")
	return ok
}

// resolve rend la mesure de `metric` pour le titre. ok est faux, avec une trace, quand la
// métrique n'est pas dans la table ou qu'un nom de médaille n'a pas pu être résolu : l'appelant
// rend alors « aucun match », jamais une valeur inventée.
func (r metricResolver) resolve(ctx context.Context, titleSlug, metric string) (metricSpec, bool) {
	m := canonicalMetric(metric)
	if strings.HasPrefix(m, medalMetricPrefix) {
		return r.medalSpec(ctx, strings.TrimPrefix(m, medalMetricPrefix))
	}
	if spec, ok := staticMetricSpecs[m]; ok {
		return spec, true
	}
	if spec, ok := filmMetricSpecs[m]; ok {
		return spec, true
	}
	if spec, ok := titleMetricSpec(m, titleSlug); ok {
		return spec, true
	}
	slog.DebugContext(ctx, "prestige_metric_unmapped", "metric", metric)
	return metricSpec{}, false
}

// medalSpec mesure les médailles d'un nom anglais : le nombre obtenu par match.
func (r metricResolver) medalSpec(ctx context.Context, name string) (metricSpec, bool) {
	if name == "" || r.medalIDs == nil {
		slog.WarnContext(ctx, "prestige_metric_medal_unresolved",
			"medal", name, "impact", "objectif sur médaille sans mesure : aucun match servi",
			"fix", "brancher le résolveur de médailles sur le référentiel metadata")
		return metricSpec{}, false
	}
	ids, err := r.medalIDs(ctx, []string{name})
	if err != nil || ids[name] == 0 {
		slog.WarnContext(ctx, "prestige_metric_medal_unresolved",
			"medal", name, "err", err,
			"impact", "objectif sur médaille sans mesure : aucun match servi")
		return metricSpec{}, false
	}
	return metricSpec{expr: "COALESCE(med.n, 0)", medalIDs: []int64{ids[name]}}, true
}

// ─── Fragments SQL partagés ───

// valueSQL : la valeur d'un match en DOUBLE (genre par match).
func (s metricSpec) valueSQL() string { return "CAST(" + s.expr + " AS DOUBLE)" }

// firstSeenSQL : 1 pour la première apparition de la clé dans l'ensemble lu, 0 ensuite (genre
// agrégat). order est l'expression de date du match ; partition ajoute des colonnes de
// partition (une par joueur pour une escouade).
func (s metricSpec) firstSeenSQL(order, partition string) string {
	return "CASE WHEN ROW_NUMBER() OVER (PARTITION BY " + partition + s.distinct +
		" ORDER BY " + order + " ASC) = 1 THEN 1.0 ELSE 0.0 END"
}

// medalJoinSQL : jointure des totaux de médailles par (match, joueur), bornée aux matchs de
// `matchSet` (une sous-requête ou une liste) pour que la vue ne soit jamais lue sans borne.
// Vide quand la mesure ne compte pas de médaille.
func (s metricSpec) medalJoinSQL(matchSet, onMatch, onXUID string) string {
	if len(s.medalIDs) == 0 {
		return ""
	}
	ids := make([]string, len(s.medalIDs))
	for i, id := range s.medalIDs {
		ids[i] = strconv.FormatInt(id, 10)
	}
	return " LEFT JOIN (SELECT match_id, xuid, SUM(count) AS n FROM v_medals_earned" +
		" WHERE medal_name_id IN (" + strings.Join(ids, ",") + ")" +
		" AND match_id IN (" + matchSet + ") GROUP BY match_id, xuid) med" +
		" ON med.match_id = " + onMatch + " AND med.xuid = " + onXUID
}
