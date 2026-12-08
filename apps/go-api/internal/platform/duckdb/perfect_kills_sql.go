package duckdb

import (
	"strings"

	"levelup/go-api/internal/analysis"
	title "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/platform/duckdb/sqlfrag"
)

// pdbTitleSlug retourne le slug de titre effectif d'un PlayerDB, avec fallback
// sur title.DefaultSlug (halo_infinite) si pdb est nil ou le slug vide. Centralise
// le pattern (déjà présent dans HomeRepo.titleSlug / CareerRepo.titleSlug) pour
// les repos qui n'ont pas de helper local.
func pdbTitleSlug(pdb *PlayerDB) string {
	if pdb == nil {
		return title.DefaultSlug
	}
	if trimmed := strings.TrimSpace(pdb.TitleSlug); trimmed != "" {
		return trimmed
	}
	return title.DefaultSlug
}

// perfectKillMedalInClause résout le fragment SQL « col fait partie des médailles
// frag-parfait du titre `slug` » via la source unique analysis.PerfectKillMedalIDs.
// Évite le magic number `1512363953` codé en dur dans les agrégats perfect_kills
// des repos / requêtes statiques.
//
// `col` doit être un littéral de confiance (nom de colonne, jamais d'entrée
// utilisateur) ; seuls des ids int64 CONSTANTES sont embarqués dans le IN (...).
// Byte-identique pour halo_infinite (`col IN (1512363953)` ≡ `col = 1512363953`).
func perfectKillMedalInClause(col, slug string) string {
	return analysis.PerfectKillMedalInClause(col, slug)
}

// perfectKillToken est le marqueur SQL inséré dans les requêtes STATIQUES (const)
// à la place d'un littéral `medal_name_id = 1512363953`. Il est résolu au moment
// de l'exécution par resolvePerfectKillClause vers le fragment IN (...) du titre.
const perfectKillToken = "/*__PERFECT_KILL_IN__*/"

// resolvePerfectKillClause remplace toutes les occurrences de perfectKillToken
// dans `query` par le fragment `col IN (...)` du titre `slug`. Permet de garder
// des requêtes `const` lisibles tout en restant title-aware au runtime.
func resolvePerfectKillClause(query, col, slug string) string {
	return strings.ReplaceAll(query, perfectKillToken, perfectKillMedalInClause(col, slug))
}

// perfectKillsFilmFirstCTE rend les CTE `film_lu` et `me_perfect` (match_id, xuid, perfect_kills) que
// partagent les deux lectures du tableau final (Q12, page du match, et les tableaux réduits de
// l'historique) : SEUL point de décision SQL des éliminations parfaites du badge (D-19).
//
//   - film lu (`match_usage_films_latest.perfect_read`) : les comptes du film
//     (`match_usage_players.perfect_kills` de la passe retenue) ; un joueur sans ligne se lit zéro ;
//   - sinon : la somme de `medals_earned` pour les médailles « frag parfait » du titre.
//
// `medals` et `film` rendent le prédicat de périmètre sur une colonne `match_id` (un match :
// `col = ?` ; une liste : semi-jointure pour la table, `list_contains` constant pour les vues
// `_latest`, que seul celui-là traverse, cf. sqlfrag/sql_liste.go). La passe retenue de chaque match se
// décide sur `match_usage_films_latest`, filtrée sur SA colonne `match_id` (le filtre descend sous la fenêtre,
// ADR 0036 I2, comme `v_medals_earned`), puis se joint aux joueurs de cette passe. Le texte lie deux
// paramètres, dans l'ordre : film, médailles ; le WHERE de la requête qui l'emploie en ajoute un troisième.
func perfectKillsFilmFirstCTE(medals, film func(col string) string) string {
	return `film_lu AS (
    SELECT f.match_id, f.summary_pass
    FROM match_usage_films_latest AS f
    WHERE COALESCE(f.perfect_read, FALSE) AND ` + film("f.match_id") + `
),
me_perfect AS (
    SELECT u.match_id, u.xuid, CAST(COALESCE(u.perfect_kills, 0) AS BIGINT) AS perfect_kills
    FROM film_lu AS f
    JOIN match_usage_players AS u ON u.match_id = f.match_id AND u.summary_pass = f.summary_pass
    UNION ALL
    SELECT me.match_id, me.xuid, CAST(COALESCE(SUM(me.count), 0) AS BIGINT)
    FROM medals_earned AS me
    WHERE ` + medals("me.match_id") + ` AND /*__PERFECT_KILL_IN__*/
      AND me.match_id NOT IN (SELECT match_id FROM film_lu)
    GROUP BY me.match_id, me.xuid
)`
}

// perfectKillsFilmFirstPourUnMatch : le périmètre d'UN match (`col = ?`), pour la page du match.
func perfectKillsFilmFirstPourUnMatch() string {
	egal := func(col string) string { return col + " = ?" }
	return perfectKillsFilmFirstCTE(egal, egal)
}

// perfectKillsFilmFirstPourUneListe : le périmètre d'une liste de matchs liée en un paramètre, pour
// les tableaux réduits d'une page de résultats.
func perfectKillsFilmFirstPourUneListe() string {
	return perfectKillsFilmFirstCTE(sqlfrag.SQLDansListeParJointure, sqlfrag.SQLDansListe)
}
