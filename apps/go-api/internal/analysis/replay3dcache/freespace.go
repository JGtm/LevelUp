package replay3dcache

import "math"

// SpaceDecision est la décision de la garde d'espace libre.
type SpaceDecision struct {
	// Allowed vaut true quand la construction peut avoir lieu.
	Allowed bool
	// MissingBytes est la place qui manque pour que la construction laisse le minimum libre ;
	// 0 quand Allowed vaut true, strictement positif sinon.
	MissingBytes int64
}

// CheckFreeSpace décide si une construction d'estimatedBytes octets peut commencer sur un
// disque qui a freeBytes octets libres, en gardant au moins minFreeBytes libres après elle.
//
// L'égalité est autorisée : il reste alors exactement minFreeBytes. Une valeur négative compte
// pour 0. Le calcul ne déborde pas : une somme hors de int64 se plafonne à math.MaxInt64.
// La taille estimée est celle de l'appelant ; aucune n'est supposée ici.
func CheckFreeSpace(freeBytes, estimatedBytes, minFreeBytes int64) SpaceDecision {
	freeBytes = max(freeBytes, 0)
	needed := addSaturating(max(estimatedBytes, 0), max(minFreeBytes, 0))
	if freeBytes >= needed {
		return SpaceDecision{Allowed: true}
	}
	return SpaceDecision{MissingBytes: needed - freeBytes}
}

// addSaturating additionne deux entiers positifs ou nuls, plafonné à math.MaxInt64.
func addSaturating(a, b int64) int64 {
	if a > math.MaxInt64-b {
		return math.MaxInt64
	}
	return a + b
}
