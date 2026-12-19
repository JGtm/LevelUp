// Package scene3d adapte la scène du rejeu 3D (module `github.com/llampwall/infinite-theater-3d`,
// ADR 0051) à LevelUp : c'est le seul paquet qui l'importe, ce que tient
// `archlint.TestSceneImporteSeulementParSonAdaptateur`.
//
// La scène compile du C++ par cgo : ses fichiers d'import portent `//go:build scene3d` et ne
// composent que le serveur de l'application de bureau. Sans l'étiquette (serveur hébergé, tests
// courants), le paquet se compile sur un bouchon dont [Open] rend [ErrUnavailable] ; [Compiled] dit
// quelle version est compilée.
package scene3d

import (
	"errors"
	"net/http"
)

// Config est ce que [Open] reçoit de l'hôte.
type Config struct {
	// DataDir est le dossier des fichiers 3D choisi par le joueur : cartes et calques construits,
	// bibliothèques. Il est créé s'il manque.
	DataDir string
	// GameRoot est le dossier `deploy` de l'installation du jeu. Vide : rien ne se construit, ce qui est
	// déjà sur disque se sert.
	GameRoot string
	// Tokens rend les jetons Halo d'un joueur, pour les lectures de la scène. Nil : le helper canonique
	// `tokencache.ResolveFreshPlayerTokens`.
	Tokens TokenFunc
	// HTTP est le client dont le transport émet les requêtes de la scène (derrière la garde réseau, voir
	// [NewHTTPClient]). Nil : un client au délai de lecture.
	HTTP *http.Client
	// AllowOrigin décide si une requête qui change un état peut venir de l'origine qu'elle déclare. Nil :
	// la règle de l'application autonome de la scène (aucune origine, ou une origine de la boucle locale).
	AllowOrigin func(*http.Request) bool
	// DressesRealArmor dit si un joueur (xuid décimal) porte sa vraie armure et ses vrais motifs d'armes dans le
	// rejeu. Les autres reçoivent une armure basique, la même pour un même xuid, et le motif d'arme par défaut :
	// leurs pièces et leurs peintures ne se chargent pas. Appelée à chaque lecture des armures d'un match, elle
	// reflète la liste du moment. Nil : tout le monde porte sa vraie armure.
	DressesRealArmor func(xuid string) bool
}

var (
	// ErrUnavailable est l'erreur d'[Open] quand la scène n'est pas compilée dans ce serveur.
	ErrUnavailable = errors.New("scene3d: la scène 3D n'est pas compilée dans ce serveur")
	// ErrAlreadyOpen est l'erreur d'[Open] tant qu'un autre [Host] du processus est ouvert : la scène
	// n'en admet qu'un par processus.
	ErrAlreadyOpen = errors.New("scene3d: un hôte de la scène est déjà ouvert dans ce processus")
)
