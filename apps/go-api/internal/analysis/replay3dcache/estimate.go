package replay3dcache

// Tailles estimées d'une construction, en octets : le pire chiffre mesuré d'une carte avec les calques d'un
// match (Standard 482 Mo et haute définition 1 034 Mo sur une carte native, 850 Mo et 1,4 Go d'après le
// contributeur de la scène). La garde d'espace libre s'appuie sur elles avant chaque construction.
const (
	// EstimatedStandardBuildBytes : 1 Go.
	EstimatedStandardBuildBytes = bytesPerGiB
	// EstimatedHighBuildBytes : 1,5 Go.
	EstimatedHighBuildBytes = bytesPerGiB + bytesPerGiB/2
	// EstimatedLibrariesBuildBytes : 3 Go pour les éléments communs (armes, bras, armures, peintures ; 2,5 Go mesurés).
	EstimatedLibrariesBuildBytes = 3 * bytesPerGiB
)

// EstimatedSize rend la taille estimée d'une construction en haute définition (high) ou en Standard.
func EstimatedSize(high bool) int64 {
	if high {
		return EstimatedHighBuildBytes
	}
	return EstimatedStandardBuildBytes
}
