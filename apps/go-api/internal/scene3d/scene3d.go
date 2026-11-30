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
	"context"
	"errors"
	"net/http"
	"runtime/debug"
)

// modulePath est le chemin du module de la scène, tel que le déclare `go.mod` (D-21 : il se résout par
// un `replace` vers le fork).
const modulePath = "github.com/llampwall/infinite-theater-3d"

// Source fait les lectures de l'API Halo dont la scène a besoin pour enregistrer un match. [HaloSource]
// la satisfait ; l'interface de la scène (`theater.Source`) a les mêmes méthodes, ce que prouve la
// contrainte de compilation de `source_on.go`.
type Source interface {
	// MatchStats rend le document complet des statistiques du match.
	MatchStats(ctx context.Context, matchID string) ([]byte, error)
	// MapVariant rend le fichier de variante de la carte, par son identifiant et sa version.
	MapVariant(ctx context.Context, assetID, versionID string) ([]byte, error)
	// Customization rend le document de personnalisation d'un joueur.
	Customization(ctx context.Context, xuid string) ([]byte, error)
	// GameCMSFile rend un fichier de GameCMS par son chemin d'inventaire.
	GameCMSFile(ctx context.Context, path string) ([]byte, error)
}

var _ Source = (*HaloSource)(nil)

// Config est ce que [Open] reçoit de l'hôte.
type Config struct {
	// DataDir est le dossier des fichiers 3D choisi par le joueur : cartes et calques construits,
	// bibliothèques. Il est créé s'il manque.
	DataDir string
	// GameRoot est le dossier `deploy` de l'installation du jeu. Vide : rien ne se construit, ce qui est
	// déjà sur disque se sert.
	GameRoot string
	// Source fait les lectures de l'API Halo de l'enregistrement d'un match. Nil : la scène ne peut pas
	// enregistrer de match.
	Source Source
	// AllowOrigin décide si une requête qui change un état peut venir de l'origine qu'elle déclare. Nil :
	// la règle de l'application autonome de la scène (aucune origine, ou une origine de la boucle locale).
	AllowOrigin func(*http.Request) bool
	// BuildRevision entre dans la clé de cache des calques d'objets de carte. Vide : la scène prend
	// l'empreinte de l'exécutable, qui change à chaque build du serveur (donc vide le cache à chaque
	// mise à jour de LevelUp) : l'hôte passe plutôt [ModuleVersion].
	BuildRevision string
}

var (
	// ErrUnavailable est l'erreur d'[Open] quand la scène n'est pas compilée dans ce serveur.
	ErrUnavailable = errors.New("scene3d: la scène 3D n'est pas compilée dans ce serveur")
	// ErrAlreadyOpen est l'erreur d'[Open] tant qu'un autre [Host] du processus est ouvert : la scène
	// n'en admet qu'un par processus.
	ErrAlreadyOpen = errors.New("scene3d: un hôte de la scène est déjà ouvert dans ce processus")
)

// ModuleVersion rend la version du module de la scène liée dans ce binaire (la version du `replace` quand
// il y en a un), ou "" quand le binaire ne la porte pas (sans l'étiquette `scene3d`, ou sans information de
// build). Elle ne change qu'avec une montée du module : une mise à jour de LevelUp qui ne la touche pas
// garde le cache des calques de la scène.
func ModuleVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	return moduleVersionIn(info)
}

// moduleVersionIn lit la version de la scène dans les dépendances d'un binaire.
func moduleVersionIn(info *debug.BuildInfo) string {
	for _, dep := range info.Deps {
		if dep.Path != modulePath {
			continue
		}
		if dep.Replace != nil && dep.Replace.Version != "" {
			return dep.Replace.Version
		}
		return dep.Version
	}
	return ""
}
