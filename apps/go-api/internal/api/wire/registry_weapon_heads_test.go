package wire

import "testing"

// La liste des armes sans tête se lit par clé de titre : un titre sans liste n'a aucune arme sans tête.
func TestWeaponAccuracySource_WeaponsWithoutHead(t *testing.T) {
	r := (&ServiceRegistry{}).WithWeaponsWithoutHead(map[string]map[string]bool{
		"titre_a": {"arme_x": true},
	})
	src := weaponAccuracySource{withoutHead: r.weaponsWithoutHead}
	if got := src.WeaponsWithoutHead("titre_a"); !got["arme_x"] || len(got) != 1 {
		t.Errorf("titre_a : %v", got)
	}
	if got := src.WeaponsWithoutHead("titre_b"); got["arme_x"] {
		t.Errorf("titre_b sans liste : %v, aucune arme sans tête attendue", got)
	}
}
