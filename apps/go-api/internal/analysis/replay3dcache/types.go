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
	// DefaultMinFreeBytes est l'espace à garder libre sur le disque après une construction :
	// 10 Go.
	DefaultMinFreeBytes = 10 * bytesPerGiB
)

// ProtectedWindow est le délai pendant lequel une carte ouverte n'est jamais retirée par le plafond quand un autre
// serveur partage le dossier : une carte ouverte depuis moins longtemps, par n'importe quel serveur, reste. Le serveur
// qui retire ne voit pas l'autre afficher la carte, seule sa date d'ouverture commune le lui dit. Un serveur seul sur
// son dossier n'a personne à ménager : il n'applique aucune fenêtre.
const ProtectedWindow = 15 * time.Minute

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
	// LastOpened est l'instant de la dernière ouverture d'un rejeu sur cette entrée, d'après l'index de ce
	// serveur ; la valeur nulle est l'instant le plus ancien possible.
	LastOpened time.Time
	// SharedOpened est la dernière ouverture lue au fichier commun aux serveurs qui partagent le dossier, nulle
	// quand le fichier manque (la date de l'index fait alors foi).
	SharedOpened time.Time
}

// Opened est la dernière ouverture connue de l'entrée : la plus récente de celle de l'index de ce serveur et de
// celle du fichier commun. Le fichier commun porte aussi les ouvertures de ce serveur ; la plus récente des deux
// couvre une écriture du fichier qui aurait échoué.
func (e Entry) Opened() time.Time {
	if e.SharedOpened.After(e.LastOpened) {
		return e.SharedOpened
	}
	return e.LastOpened
}
