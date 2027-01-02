package prestige

// prestige_metric_film.go — les métriques que le film fournit (temps de meilleur joueur, prises de
// drapeau, armes de puissance, bonus, équipement, placement près des coéquipiers). Elles se lisent
// dans les mêmes fragments SQL que le profil par dimensions (sqlfrag.SQLFilm…) : une mesure, un calcul.
//
// Une métrique du film n'existe que pour les matchs dont le film est lu. Le match qui n'a pas la valeur
// n'est pas dans la jointure : il ne compte ni dans la fenêtre, ni dans la moyenne, ni dans le cumul,
// jamais comme un zéro. Les vues `_latest` se bornent par la liste des matchs du joueur, liée en un
// paramètre (ADR 0036) ; la liste se lit d'abord (filmScope), la mesure ensuite.

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"levelup/go-api/internal/analysis/gameunits"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/duckdb/sqlfrag"
)

// filmCandidateCap : nombre de matchs récents du joueur parmi lesquels une lecture « derniers matchs »
// cherche ceux dont le film est lu.
const filmCandidateCap = 400

// Noms canoniques des métriques du film (les mêmes que les mesures du profil).
const (
	metricMVPShare         = "mvp_share"
	metricFlagGrabsNet     = "flag_grabs_net"
	metricPowerTaken       = "power_weapons_taken"
	metricPowerKillsPerPad = "power_kills_per_pickup"
	metricBonusTaken       = "bonus_taken"
	metricBonusKills       = "bonus_kills"
	metricEquipmentUsed    = "equipment_used_share"
	metricNearTeammate     = "near_teammate_time"
	metricTeammateDistance = "teammate_distance"
)

// Alias SQL de la jointure du film : une ligne (match_id, xuid, v) par match mesuré.
const (
	filmAlias = "fm"
	filmValue = filmAlias + ".v"
)

// filmSource décrit d'où vient la valeur d'une métrique du film.
type filmSource struct {
	// fragment : le SELECT partagé (sqlfrag.SQLFilm…) ; son premier paramètre est la liste des matchs.
	fragment string
	// lists : nombre de paramètres de liste de matchs du fragment (0 : une liste).
	lists int
	// col : la colonne du fragment qui porte la valeur.
	col string
}

// cte rend la CTE `film` : les (match, joueur) dont la valeur est connue.
func (f filmSource) cte() string {
	return "film AS (SELECT match_id, xuid, " + f.col + " AS v FROM (" + f.fragment + ") f WHERE " + f.col + " IS NOT NULL)"
}

// bound rend les paramètres de la CTE pour la liste de matchs `scope`.
func (f filmSource) bound(scope []string) []any {
	if scope == nil {
		scope = []string{}
	}
	n := max(f.lists, 1)
	args := make([]any, 0, n)
	for i := 0; i < n; i++ {
		args = append(args, scope)
	}
	return args
}

// filmMetric : la mesure d'une colonne d'un fragment du film.
func filmMetric(fragment, col string) metricSpec {
	return metricSpec{expr: filmValue, film: &filmSource{fragment: fragment, col: col}}
}

// usageMetric : la mesure d'une colonne de sqlfrag.SQLFilmUsage, qui prend deux listes de matchs.
func usageMetric(col string) metricSpec {
	return metricSpec{expr: filmValue, film: &filmSource{fragment: sqlfrag.SQLFilmUsage(), lists: sqlfrag.FilmUsageLists, col: col}}
}

// filmMetricSpecs : les métriques du film, par nom canonique.
var filmMetricSpecs = map[string]metricSpec{
	metricMVPShare:     filmMetric(sqlfrag.SQLFilmMVPShare(), sqlfrag.FilmColMVPShare),
	metricFlagGrabsNet: filmMetric(sqlfrag.SQLFilmFlagGrabsNet(), sqlfrag.FilmColFlagGrabsNet),
	metricPowerTaken: filmMetric(sqlfrag.SQLFilmPowerPickups(),
		sqlfrag.FilmColPowerTaken),
	metricPowerKillsPerPad: filmMetric(sqlfrag.SQLFilmPowerPickups(),
		sqlfrag.FilmColPowerKillsPerPick),
	metricNearTeammate: filmMetric(sqlfrag.SQLFilmPlacement(gameunits.UnitsToMeters(1)),
		sqlfrag.FilmColNearTeammate),
	metricTeammateDistance: filmMetric(sqlfrag.SQLFilmPlacement(gameunits.UnitsToMeters(1)),
		sqlfrag.FilmColTeammateDistance),
	metricBonusTaken:    usageMetric(sqlfrag.FilmColBonusTaken),
	metricBonusKills:    usageMetric(sqlfrag.FilmColBonusKills),
	metricEquipmentUsed: usageMetric(sqlfrag.FilmColEquipmentUsed),
}

// filmJoinSQL : la jointure de la CTE `film` sur (match, joueur) ; vide pour une métrique sans film.
func (s metricSpec) filmJoinSQL(onMatch, onXUID string) string {
	if s.film == nil {
		return ""
	}
	return " JOIN film " + filmAlias + " ON " + filmAlias + ".match_id = " + onMatch +
		" AND " + filmAlias + ".xuid = " + onXUID
}

// filmCTE : « film AS (...), » à placer devant la CTE de base ; vide pour une métrique sans film.
func (s metricSpec) filmCTE() string {
	if s.film == nil {
		return ""
	}
	return s.film.cte() + ", "
}

// filmArgs : les paramètres de filmCTE, à placer avant tous les autres.
func (s metricSpec) filmArgs(scope []string) []any {
	if s.film == nil {
		return nil
	}
	return s.film.bound(scope)
}

// populationReadable dit si la métrique a une moyenne par joueur sur la population (genre par match,
// sans médaille ni film) ; sinon le plafond de population est désactivé.
func (s metricSpec) populationReadable() bool {
	return !s.aggregate() && len(s.medalIDs) == 0 && s.film == nil
}

// playerScope : les matchs d'un joueur sur un titre ; `where` porte un paramètre, le xuid.
type playerScope struct{ xuid, where, titleSlug string }

// filmScope rend les matchs du joueur parmi lesquels chercher ceux dont le film est lu : les plus
// récents (`limit` > 0), depuis `since` (non nul), Campagne du titre exclue. Nil sans film : la
// lecture n'a pas besoin de liste.
func filmScope(ctx context.Context, db *sql.DB, spec metricSpec, scope playerScope, since time.Time, limit int) ([]string, error) {
	if spec.film == nil {
		return nil, nil
	}
	st := duckdb.StartTimeCanonicalSQL("mr")
	q := "SELECT mp.match_id FROM match_participants mp JOIN match_registry mr ON mr.match_id = mp.match_id" +
		scope.where + sqlfrag.SQLExcludeCampaignVariants(scope.titleSlug, "mr")
	args := []any{scope.xuid}
	if !since.IsZero() {
		q += " AND " + st + " >= ?"
		args = append(args, since.UTC())
	}
	q += " ORDER BY " + st + " DESC"
	if limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", limit)
	}
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("matchs candidats du film: %w", err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("matchs candidats du film, scan: %w", err)
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
