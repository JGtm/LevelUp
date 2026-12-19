package weapons

// role_order_precision_test.go — l'ordre des rôles servi par la série de précision
// (weaponprecision.RoleOrder) reste d'accord avec le registre : `analysis/` ne peut pas lire ce paquet
// (il tire database/sql), l'accord se tient donc ici.

import (
	"slices"
	"testing"

	"levelup/go-api/internal/analysis/weaponprecision"
)

// rolesDeTir sont les rôles du registre qu'une arme à tirs porte ; les autres rôles (mêlée, grenade,
// équipement, engins, résidus) n'ont pas de ligne de précision.
var rolesDeTir = []string{roleAuto, rolePrecision, roleSniper, roleShotgun, clsSidearm, rolePower, roleSpecial}

func TestRoleOrderPrecision_CouvreLesRolesDeTirDuRegistre(t *testing.T) {
	ordre := weaponprecision.RoleOrder()
	present := map[string]bool{}
	for _, r := range RolesByKey() {
		present[r] = true
	}
	for _, r := range rolesDeTir {
		if !present[r] {
			t.Errorf("le rôle de tir %q n'existe plus au registre : le retirer de rolesDeTir", r)
		}
		if !slices.Contains(ordre, r) {
			t.Errorf("le rôle %q du registre manque à weaponprecision.RoleOrder", r)
		}
	}
	if len(ordre) != len(rolesDeTir) {
		t.Errorf("RoleOrder = %v : un rôle sans arme au registre", ordre)
	}
}
