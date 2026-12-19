package migration

// steps_shared_usage_summary_film_perfect_duel.go — LES DEUX MESURES DE DUEL LUES DANS LE FILM, rangées à côté du
// résumé d'usage du joueur (profil par dimensions, mesures nouvelles sous garde-fou de validité) :
//
//   - match_usage_players.lost_duel_shield : bouclier moyen (0..1, surbouclier compris) du joueur au début de
//     chacun de ses duels perdus du match (`analysis/duelfacts`).
//   - match_usage_players.isolated_kill_share : part de ses frags du match faits sans coéquipier visible à portée
//     de radar alors qu'un coéquipier au moins pouvait l'accompagner (`analysis/duelfacts`).
//
// NULLABLES et sans défaut, comme les autres mesures de LevelUp sur le film : NULL = non mesuré, jamais zéro.
// Aucun backfill SQL : les passes déjà écrites se rattrapent par une re-projection en INSERT purs
// (`levelup backfill-usage-summary`, la révision `UsageLevelUpRev` ayant changé).

import "database/sql"

func init() {
	Register(Migration{
		Name:        "shared_match_usage_duel_v1",
		TargetDB:    TargetShared,
		Description: "Colonnes lost_duel_shield et isolated_kill_share sur match_usage_players (bouclier au début d'un duel perdu, part des frags isolés, lus dans le film) + recréation des vues _latest",
		ApplySchema: applyMatchUsageDuel,
	})
}

// applyMatchUsageDuel ajoute les deux colonnes puis recrée les deux vues `_latest`, qui figent leur SELECT * à la
// création.
func applyMatchUsageDuel(db *sql.DB) error {
	if err := addColumnIfMissing(db, "match_usage_players", "lost_duel_shield", "DOUBLE"); err != nil {
		return err
	}
	if err := addColumnIfMissing(db, "match_usage_players", "isolated_kill_share", "DOUBLE"); err != nil {
		return err
	}
	return ApplyMatchUsageLatestViews(db)
}
