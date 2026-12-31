// Package duckdb — match_exclusion_filter.go : masquage à la lecture des matchs que le joueur a exclus de
// ses statistiques (`is_excluded` de player_match_enrichment).
//
// Le drapeau vit dans la base du joueur, les statistiques dans la base partagée : les deux connexions ne
// se joignent pas (ADR 0016). Les identifiants exclus sont donc lus d'abord, puis posés en littéraux dans
// la requête partagée. La forme littérale n'ajoute aucun paramètre et ne décale aucun argument.
//
// Un lecteur de statistiques du joueur passe par une méthode masquage* de PlayerDB, qui pose les DEUX
// masques : la Campagne du titre et les matchs exclus. Le garde archlint/match_exclusion_guard_test.go
// refuse l'appel direct des fonctions qui ne posent que la Campagne, hors de sa liste datée. Restent
// lisibles malgré l'exclusion : la page du match lui-même et la navigation entre matchs.
package duckdb

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"levelup/go-api/internal/platform/duckdb/sqlfrag"
)

// excludedMatchesReadCache : identifiants exclus d'un joueur, triés. Une page pose plusieurs dizaines de
// requêtes : la liste se lit une fois. SetExclusion invalide l'entrée (InvalidatePlayerReadCaches).
var excludedMatchesReadCache = newPlayerReadCache("excluded_matches_cache", slices.Clone[[]string])

// ExcludedMatchIDs rend, triés, les matchs que le joueur a exclus de ses statistiques. Une base sans la
// vue ou sans la colonne n'en porte aucun.
func (pdb *PlayerDB) ExcludedMatchIDs(ctx context.Context) ([]string, error) {
	if pdb == nil || pdb.Player == nil {
		return nil, nil
	}
	return excludedMatchesReadCache.load(ctx, scopeOf(pdb), "", pdb.loadExcludedMatchIDs)
}

func (pdb *PlayerDB) loadExcludedMatchIDs(ctx context.Context) ([]string, error) {
	rows, err := pdb.Player.QueryRecovered(ctx, sqlfrag.SQLExcludedMatchIDs)
	if err != nil {
		if sqlfrag.IsSchemaMissing(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("matchs exclus du joueur: %w", err)
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("matchs exclus du joueur, scan: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("matchs exclus du joueur: %w", err)
	}
	slices.Sort(ids)
	return ids, nil
}

// SQLWithoutExcluded rend ` AND <matchIDCol> NOT IN ('…')` pour les matchs exclus du joueur, ou "" s'il
// n'y en a aucun. Une lecture en échec est journalisée et ne masque rien : la page reste servie avec tous
// ses matchs, et le résultat n'est pas mis en cache (bestEffortFailed).
func (pdb *PlayerDB) SQLWithoutExcluded(ctx context.Context, matchIDCol string) string {
	return pdb.sansExclusSauf(ctx, "", matchIDCol)
}

// sansExclusSauf : SQLWithoutExcluded qui garde le match `matchID`. La page d'un match exclu compte ce
// match dans les rencontres de ses joueurs, et lui seul parmi les exclus.
func (pdb *PlayerDB) sansExclusSauf(ctx context.Context, matchID, matchIDCol string) string {
	ids, err := pdb.ExcludedMatchIDs(ctx)
	if err != nil {
		bestEffortFailed(ctx, "excluded_matches", err)
		return ""
	}
	ids = slices.DeleteFunc(ids, func(id string) bool { return id == matchID })
	return sqlfrag.SQLMatchIDNotIn(matchIDCol, ids)
}

// resoudreMasquageDeLaPageMatch remplace campaignExclusionToken par la Campagne et sansExclusSauf.
func (pdb *PlayerDB) resoudreMasquageDeLaPageMatch(ctx context.Context, matchID, query, matchIDCol string) string {
	return strings.Replace(query, campaignExclusionToken,
		excludeCampaignByMatchID(pdbTitleSlug(pdb), matchIDCol)+pdb.sansExclusSauf(ctx, matchID, matchIDCol), 1)
}

// masquage rend les clauses Campagne et matchs exclus pour une requête où le registre est joint sous
// `alias` (match_registry, v_match_full ou mv_player_matches).
func (pdb *PlayerDB) masquage(ctx context.Context, alias string) string {
	return excludeCampaignClause(pdbTitleSlug(pdb), alias) + pdb.SQLWithoutExcluded(ctx, alias+".match_id")
}

// masquageParMatch : les mêmes clauses pour une requête sans registre joint ; `matchIDCol` est la colonne
// match_id qualifiée.
func (pdb *PlayerDB) masquageParMatch(ctx context.Context, matchIDCol string) string {
	return excludeCampaignByMatchID(pdbTitleSlug(pdb), matchIDCol) + pdb.SQLWithoutExcluded(ctx, matchIDCol)
}

// masquageParMatchPour : masquageParMatch pour les lignes du joueur `xuid`. L'exclusion est un choix du
// propriétaire de la base : elle ne retire rien aux statistiques d'un autre joueur.
func (pdb *PlayerDB) masquageParMatchPour(ctx context.Context, xuid, titleSlug, matchIDCol string) string {
	return excludeCampaignByMatchID(titleSlug, matchIDCol) + pdb.sansExclusDe(ctx, xuid, matchIDCol)
}

// sansExclusDe rend la clause des matchs exclus si `xuid` est le propriétaire de la base, sinon "".
func (pdb *PlayerDB) sansExclusDe(ctx context.Context, xuid, matchIDCol string) string {
	if pdb == nil || xuid != pdb.XUID {
		return ""
	}
	return pdb.SQLWithoutExcluded(ctx, matchIDCol)
}

// resoudreMasquage remplace campaignExclusionToken par les clauses de masquage.
func (pdb *PlayerDB) resoudreMasquage(ctx context.Context, query, alias string) string {
	return strings.Replace(query, campaignExclusionToken, pdb.masquage(ctx, alias), 1)
}

// resoudreMasquageParMatch remplace campaignExclusionToken par les clauses de masquageParMatch.
func (pdb *PlayerDB) resoudreMasquageParMatch(ctx context.Context, query, matchIDCol string) string {
	return strings.Replace(query, campaignExclusionToken, pdb.masquageParMatch(ctx, matchIDCol), 1)
}

// masquagePour : masquage pour les lignes du joueur `xuid` (cf. masquageParMatchPour).
func (pdb *PlayerDB) masquagePour(ctx context.Context, xuid, alias string) string {
	return excludeCampaignClause(pdbTitleSlug(pdb), alias) + pdb.sansExclusDe(ctx, xuid, alias+".match_id")
}

// resoudreMasquagePour : resoudreMasquage pour les lignes du joueur `xuid`.
func (pdb *PlayerDB) resoudreMasquagePour(ctx context.Context, xuid, query, alias string) string {
	return strings.Replace(query, campaignExclusionToken, pdb.masquagePour(ctx, xuid, alias), 1)
}

// resoudreMasquageParMatchPour : resoudreMasquageParMatch pour les lignes du joueur `xuid`, sur une colonne
// `match_id` non qualifiée.
func (pdb *PlayerDB) resoudreMasquageParMatchPour(ctx context.Context, xuid, query string) string {
	return strings.Replace(query, campaignExclusionToken,
		pdb.masquageParMatchPour(ctx, xuid, pdbTitleSlug(pdb), "match_id"), 1)
}
