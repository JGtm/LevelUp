package migration

// steps_player_drop_arc_owner_index.go — retire l'index secondaire de `arc` sur (user_id, title_slug).
//
// La reprise du propriétaire des arcs du coach (prestige.OwnerRepair) réécrit `user_id` : un index ART sur une
// colonne mutée est une surface de corruption (#23645, même raison que drop_challenge_mutated_art_indexes_v1).
// La table compte quelques lignes par joueur, l'index n'apportait rien. La clé primaire (id) reste.

import "database/sql"

func init() {
	Register(Migration{
		Name:        "drop_arc_owner_art_index_v1",
		TargetDB:    TargetPlayer,
		Description: "Retire idx_arc_user_title (user_id réécrit par la reprise du propriétaire = surface ART player DB)",
		ApplySchema: func(db *sql.DB) error {
			return execScript(db, `DROP INDEX IF EXISTS idx_arc_user_title;`)
		},
	})
}
