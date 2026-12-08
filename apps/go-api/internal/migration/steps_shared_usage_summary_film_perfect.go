package migration

// steps_shared_usage_summary_film_perfect.go — LES ÉLIMINATIONS PARFAITES LUES DANS LE FILM, rangées
// à côté du résumé d'usage (décision D-19 : le badge de fin de match lit les éliminations parfaites
// dans les faits du film quand ils sont lisibles, dans `medals_earned` sinon).
//
//   - match_usage_films.perfect_read : le film a livré toutes ses médailles (le calque est lu et
//     aucune n'a été écartée). Vrai = les comptes de ce match sont une mesure, zéro compris. NULL ou
//     faux = pas de lecture : le lecteur retombe sur `medals_earned`.
//   - match_usage_players.perfect_kills : éliminations parfaites du joueur dans le film. Une ligne
//     de joueur absente d'un match lu se lit zéro.
//
// NULLABLES et sans défaut, comme les autres mesures de LevelUp sur le film. Aucun backfill SQL : les
// passes déjà écrites se rattrapent par une re-projection en INSERT purs
// (`levelup backfill-usage-summary`, la révision `UsageLevelUpRev` ayant changé).

import "database/sql"

func init() {
	Register(Migration{
		Name:        "shared_match_usage_perfect_v1",
		TargetDB:    TargetShared,
		Description: "Colonnes perfect_kills sur match_usage_players et perfect_read sur match_usage_films (éliminations parfaites lues dans le film, source du badge de fin de match, D-19) + recréation des vues _latest",
		ApplySchema: applyMatchUsagePerfect,
	})
}

// applyMatchUsagePerfect ajoute les deux colonnes puis recrée les deux vues `_latest`, qui figent
// leur SELECT * à la création.
func applyMatchUsagePerfect(db *sql.DB) error {
	if err := addColumnIfMissing(db, "match_usage_players", "perfect_kills", "INTEGER"); err != nil {
		return err
	}
	if err := addColumnIfMissing(db, "match_usage_films", "perfect_read", "BOOLEAN"); err != nil {
		return err
	}
	return ApplyMatchUsageLatestViews(db)
}
