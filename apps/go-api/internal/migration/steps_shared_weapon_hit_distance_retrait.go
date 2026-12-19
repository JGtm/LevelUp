package migration

// steps_shared_weapon_hit_distance_retrait.go — retrait de la table `match_weapon_hit_distance`, de sa vue
// `_latest` et de sa séquence.
//
// POURQUOI. La passe du collecteur qui remplissait la table (précision par arme selon la distance, lue
// par l'ancien appariement tir-dégât) est retirée avec le décodeur v1.5.0 : aucun écrivain ne reste, et
// aucun lecteur n'a jamais existé (ni Go, ni web, ni requête d'API). La table n'avait plus de raison
// d'exister au schéma.
//
// CE QUE LE RETRAIT EFFACE. Rien tant que la table est vide, ce qui est son état attendu : le step ne
// supprime la table que VIDE. Une base qui en porterait des lignes la garde, avec un avertissement
// qui donne le compte : l'effacement de données ne se décide pas dans une migration de démarrage.
// L'index de la table part avec elle. La table existe dans les fichiers partagés des deux titres
// (le step qui la crée est global) ; aucun titre ne l'a jamais écrite hors Halo Infinite, donc le
// retrait s'applique aux deux fichiers.
//
// ORDRE ET HISTOIRE. Après `shared_match_weapon_hit_distance_v1`, qui reste enregistré : son nom est
// dans le journal des migrations des bases existantes, et le retirer du registre ferait reculer la
// version de schéma que les bases ont atteinte. Sur une base neuve le step de création pose la table,
// celui-ci la retire dans le même démarrage ; le coût est nul. Idempotent : no-op quand la table, la
// vue et la séquence sont absentes. Pas de CHECKPOINT ici : celui qui clôt les migrations de démarrage
// referme la suppression (registry.go, checkpointPostMigration).

import (
	"database/sql"
	"fmt"
	"log/slog"
)

const tableDistancesDeTouche = "match_weapon_hit_distance"

func init() {
	Register(Migration{
		Name:     "shared_drop_match_weapon_hit_distance_v1",
		TargetDB: TargetShared,
		Description: "Retire la table match_weapon_hit_distance (vide, sans écrivain ni lecteur), " +
			"sa vue _latest et sa séquence ; une table non vide est conservée",
		ApplySchema: applyDropMatchWeaponHitDistance,
	})
}

// applyDropMatchWeaponHitDistance supprime la vue, la table puis la séquence, sauf si la table porte des lignes.
func applyDropMatchWeaponHitDistance(db *sql.DB) error {
	ctx := bootCtx()
	var existe int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM duckdb_tables() WHERE table_name = ?`, tableDistancesDeTouche).Scan(&existe); err != nil {
		return fmt.Errorf("duckdb_tables(%s): %w", tableDistancesDeTouche, err)
	}
	if existe > 0 {
		var lignes int64
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+tableDistancesDeTouche).Scan(&lignes); err != nil {
			return fmt.Errorf("compte de %s: %w", tableDistancesDeTouche, err)
		}
		if lignes > 0 {
			slog.WarnContext(ctx, "migration: table des distances de touche non vide, conservée",
				"table", tableDistancesDeTouche, "lignes", lignes)
			return nil
		}
	}
	return execScript(db, `
		DROP VIEW IF EXISTS match_weapon_hit_distance_latest;
		DROP TABLE IF EXISTS match_weapon_hit_distance;
		DROP SEQUENCE IF EXISTS match_weapon_hit_distance_id_seq;
	`)
}
