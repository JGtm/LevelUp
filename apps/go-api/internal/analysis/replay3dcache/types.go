// Package replay3dcache porte les règles pures qui bornent la place prise par le cache des
// fichiers 3D du rejeu : choix des cartes à supprimer au-delà du plafond, garde d'espace libre
// avant une construction.
//
// Calcul pur : aucun disque, aucun réseau, aucune horloge. L'appelant (le service du rejeu 3D)
// lit les tailles et l'espace libre, passe les valeurs ici, puis exécute la décision rendue.
// Toutes les tailles sont en octets.
package replay3dcache

import "time"

// bytesPerGiB est le nombre d'octets d'un gibioctet : le plafond et le minimum libre se
// comptent en multiples de 2^30, ce que les systèmes de fichiers affichent comme des « Go ».
const bytesPerGiB int64 = 1 << 30

const (
	// DefaultCapBytes est le plafond par défaut du cache 3D : 20 Go.
	DefaultCapBytes = 20 * bytesPerGiB

	// DefaultMinFreeBytes est l'espace à garder libre sur le disque après une construction :
	// 10 Go.
	DefaultMinFreeBytes = 10 * bytesPerGiB
)

// Kind distingue ce que représente une entrée du cache.
type Kind int

const (
	// KindMap est une carte construite : supprimable, reconstruite à la demande.
	KindMap Kind = iota
	// KindLibrary est une bibliothèque commune (armes, armures, bras, peintures) : construite
	// une fois, jamais supprimée par le plafond.
	KindLibrary
)

// Entry est une entrée du cache 3D telle que le service la connaît.
type Entry struct {
	// Key identifie l'entrée de façon unique dans le cache.
	Key string
	// Kind dit si c'est une carte ou une bibliothèque commune.
	Kind Kind
	// SizeBytes est la place occupée sur le disque ; une valeur négative compte pour 0.
	SizeBytes int64
	// LastOpened est l'instant de la dernière ouverture d'un rejeu sur cette entrée ; la valeur
	// nulle est l'instant le plus ancien possible.
	LastOpened time.Time
}
