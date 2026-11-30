package port

import (
	"context"
	"net/http"
	"time"

	"levelup/go-api/internal/domain"
)

// Scene3D est la scène du rejeu 3D ouverte dans ce processus, vue par l'orchestration du rejeu 3D. Son
// adaptateur est `internal/scene3d` ; un hôte de la scène ne sert que tant qu'il n'est pas fermé.
type Scene3D interface {
	// Handler rend les routes que la page de la scène lit. Toute autre route répond 404 : la scène n'a ni
	// connexion ni liste de matchs.
	Handler() http.Handler
	// PrepareLibraries met en file les bibliothèques communes de la scène qui ne sont pas déjà
	// construites, et rend aussitôt.
	PrepareLibraries()
	// Close arrête la file de constructions, en laissant grace à celle qui tourne pour s'arrêter.
	Close(grace time.Duration)
}

// Scene3DPlacement est ce qui fait qu'un hôte de la scène en remplace un autre : le dossier des fichiers
// 3D et la racine `deploy` du jeu. Deux emplacements égaux désignent le même hôte.
type Scene3DPlacement struct {
	DataDir  string
	GameRoot string
}

// Scene3DOpener ouvre un hôte de la scène à un emplacement. Il ne rend jamais un hôte non nil avec une
// erreur.
type Scene3DOpener func(ctx context.Context, at Scene3DPlacement) (Scene3D, error)

// Replay3DService tient la scène du rejeu 3D : son ouverture selon le réglage « Rejeu 3D », son service
// HTTP et la préparation de ses bibliothèques.
type Replay3DService interface {
	// ServeScene sert la requête par la scène ouverte et rend vrai ; faux, sans rien écrire, quand aucune
	// scène n'est ouverte.
	ServeScene(w http.ResponseWriter, r *http.Request) bool
	// SettingsChanged met la scène en accord avec le réglage qui vient d'être enregistré : ouverture,
	// réouverture si le dossier du jeu ou celui des fichiers 3D a changé, fermeture si le rejeu 3D n'est
	// plus actif. Le passage à l'état actif met aussi en file les bibliothèques communes. Une scène qui ne
	// s'ouvre pas est journalisée et laisse la 2D intacte.
	SettingsChanged(ctx context.Context, prev, next domain.Replay3DSettings)
}
