// Package archlint — weapon_head_totals_invalidation_test.go : ratchet « l'écriture d'une passe de précision par
// arme invalide les totaux de têtes gardés en mémoire » (ADR 0036, invariant I3).
//
// Les pages du bloc « Précision » lisent les totaux de têtes de toute la base du titre dans un cache
// (platform/duckdb/weapon_head_totals_cache.go, TTL en filet). Leurs deux écrivains, le post-sync des
// artefacts de rejeu et le rattrapage sync/weaponprecision, écrivent par WeaponAccuracyPersister.PersistPass :
// c'est là que l'invalidation vit. Retirer l'appel ne casse aucun test fonctionnel, les pages servent des
// listes d'armes à tête périmées jusqu'au TTL.
package archlint

import (
	"path/filepath"
	"runtime"
	"testing"
)

func TestWeaponHeadTotalsInvalidatedByPersistPass(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller a échoué")
	}
	internalRoot := filepath.Dir(filepath.Dir(thisFile))
	body := parsedFuncBody(t, filepath.Join(internalRoot, "persist", "weapon_accuracy_persister.go"), "PersistPass")
	if !callsFunc(body, "InvalidateWeaponHeadTotals") {
		t.Error("WeaponAccuracyPersister.PersistPass n'appelle plus InvalidateWeaponHeadTotals : les totaux de têtes " +
			"gardés en mémoire resteraient périmés jusqu'au TTL après une passe de précision")
	}
}
