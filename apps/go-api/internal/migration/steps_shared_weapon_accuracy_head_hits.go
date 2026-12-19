package migration

// steps_shared_weapon_accuracy_head_hits.go — deux colonnes de `match_weapon_accuracy` : les TETES et la REVISION
// de la projection qui les a écrites.
//
// head_hits       touches à la tête de l'arme pour le joueur (catégorie `Headshot` des touches du document de
//                 rejeu, bornées par les touches du bilan). NULL = têtes INCONNUES (document sans touche
//                 catégorisée, ou ligne d'avant cette colonne) : jamais 0, qui dirait « aucune tête ».
// projection_rev  révision de la projection (`weaponprecision.ProjectionRev`) qui a écrit la passe. NULL = passe
//                 d'avant la colonne. Le rattrapage au démarrage saute un match dont la dernière passe porte la
//                 révision courante : un arrêt en cours de route se reprend sans empiler de passes.
//
// APPEND-ONLY (ADR 0026) : ALTER ADD COLUMN seul, aucune PK ajoutée, aucun UPDATE. Les lignes anciennes restent à
// NULL ; seule une nouvelle passe entière (INSERT) porte les valeurs.
//
// PIEGE VUE : `match_weapon_accuracy_latest` fait `SELECT *`, que DuckDB fige à la création. La vue est donc
// recréée APRÈS l'ALTER (même précédent que `shared_h5_weapon_kill_kind_v1`). Doit suivre
// `shared_match_weapon_accuracy_v1`, qui crée la table et la vue (cf. canonicalOrder, order.go).

import (
	"database/sql"
	"fmt"
)

func init() {
	Register(Migration{
		Name:     "shared_match_weapon_accuracy_head_hits_v1",
		TargetDB: TargetShared,
		Description: "match_weapon_accuracy.head_hits (touches à la tête, NULL = inconnues) et projection_rev " +
			"(révision de la projection) + recréation de la vue match_weapon_accuracy_latest",
		ApplySchema: applyMatchWeaponAccuracyHeadHits,
	})
}

func applyMatchWeaponAccuracyHeadHits(db *sql.DB) error {
	has, err := tableExists(db, "match_weapon_accuracy")
	if err != nil {
		return fmt.Errorf("weapon_accuracy head_hits: check table: %w", err)
	}
	if !has {
		return nil
	}
	if err := addColumnIfMissing(db, "match_weapon_accuracy", "head_hits", "INTEGER"); err != nil {
		return fmt.Errorf("weapon_accuracy head_hits: add column: %w", err)
	}
	if err := addColumnIfMissing(db, "match_weapon_accuracy", "projection_rev", "VARCHAR"); err != nil {
		return fmt.Errorf("weapon_accuracy projection_rev: add column: %w", err)
	}
	return execScript(db, MatchWeaponAccuracyLatestViewSQL("match_weapon_accuracy"))
}
