package migration

// steps_shared_weapon_accuracy_zones.go — huit colonnes de `match_weapon_accuracy` : les touches de la ligne
// rangées par zone du corps de la cible.
//
// zone_head, zone_chest, zone_pelvis, zone_left_arm, zone_right_arm, zone_left_leg, zone_right_leg
//                touches reçues par chaque zone (valeurs du bilan du décodeur, au centième, non plafonnées comme
//                `hits`). Gauche et droite sont celles de la cible.
// zone_unknown   touches dont le film ne donne pas la zone.
//
// NULL sur les huit = zones INCONNUES (document d'un schéma sans zone, film sans touche lue, ligne d'avant ces
// colonnes) : jamais 0, qui dirait « aucune touche à cette zone ». Connues, la somme des huit vaut `hits` à 0,05 près.
//
// APPEND-ONLY (ADR 0026) : ALTER ADD COLUMN seul, aucune PK ajoutée, aucun UPDATE. Les lignes anciennes restent à
// NULL ; seule une nouvelle passe entière (INSERT) porte les valeurs. `head_hits` reste en base sans écrivain ni
// lecteur (DuckDB refuse DROP COLUMN sur une table à index).
//
// PIEGE VUE : `match_weapon_accuracy_latest` fait `SELECT *`, que DuckDB fige à la création : la vue est recréée
// APRÈS les ALTER. Doit suivre `shared_match_weapon_accuracy_head_hits_v1` (cf. canonicalOrder, order.go).

import (
	"database/sql"
	"fmt"
)

// weaponAccuracyZoneColumns : les huit colonnes de zone, dans l'ordre des clés d'API (tête, torse, bassin, bras
// gauche, bras droit, jambe gauche, jambe droite, sans zone).
var weaponAccuracyZoneColumns = []string{
	"zone_head", "zone_chest", "zone_pelvis", "zone_left_arm", "zone_right_arm",
	"zone_left_leg", "zone_right_leg", "zone_unknown",
}

func init() {
	Register(Migration{
		Name:     "shared_match_weapon_accuracy_zones_v1",
		TargetDB: TargetShared,
		Description: "match_weapon_accuracy.zone_* (touches par zone du corps, NULL = inconnues) " +
			"+ recréation de la vue match_weapon_accuracy_latest",
		ApplySchema: applyMatchWeaponAccuracyZones,
	})
}

func applyMatchWeaponAccuracyZones(db *sql.DB) error {
	has, err := tableExists(db, "match_weapon_accuracy")
	if err != nil {
		return fmt.Errorf("weapon_accuracy zones: check table: %w", err)
	}
	if !has {
		return nil
	}
	for _, col := range weaponAccuracyZoneColumns {
		if err := addColumnIfMissing(db, "match_weapon_accuracy", col, "DOUBLE"); err != nil {
			return fmt.Errorf("weapon_accuracy zones: add column %s: %w", col, err)
		}
	}
	return execScript(db, MatchWeaponAccuracyLatestViewSQL("match_weapon_accuracy"))
}
