package domain

import "errors"

// settings_replay_3d.go — le réglage « Rejeu 3D » de l'application de bureau : l'état de la
// question posée à l'utilisateur, l'installation du jeu qu'il a désignée, le plafond et le dossier des
// fichiers 3D. Il se range sous la clé `replay_3d` de app_settings.json ; il n'a d'effet que sous la
// capacité de déploiement UseGameInstall (bureau seulement).

// États du réglage « Rejeu 3D ». Le premier est la valeur d'une clé absente.
const (
	// Replay3DStateNotAsked : la question « Où est installé Halo Infinite ? » n'a jamais reçu de réponse.
	Replay3DStateNotAsked = "non_demande"
	// Replay3DStateRefused : l'utilisateur a répondu « Pas maintenant » ; la question ne revient pas d'elle-même.
	Replay3DStateRefused = "refuse"
	// Replay3DStateActive : le rejeu 3D est activé ; `deploy` désigne une installation valide.
	Replay3DStateActive = "actif"
)

// Replay3DDefaultCapBytes est le plafond du cache des fichiers 3D quand le réglage n'en pose pas : 20 Go
// comptés en multiples de 2^30.
const Replay3DDefaultCapBytes int64 = 20 << 30

// Replay3DMinCapBytes est le plafond le plus bas que le réglage accepte : 1 Go. Un plafond plus bas
// supprimerait chaque carte aussitôt construite.
const Replay3DMinCapBytes int64 = 1 << 30

// Erreurs de l'installation du jeu ; leur identité fixe le code d'API que les handlers rendent.
var (
	// ErrGameInstallUnknownStore : la boutique demandée n'est ni Steam ni Xbox.
	ErrGameInstallUnknownStore = errors.New("game install: boutique inconnue")
	// ErrGameInstallInvalid : le dossier n'est pas une racine `deploy` de Halo Infinite.
	ErrGameInstallInvalid = errors.New("game install: dossier deploy invalide")
	// ErrGameInstallUnavailable : ce serveur ne lit pas l'installation du jeu (build sans l'étiquette `scene3d`).
	ErrGameInstallUnavailable = errors.New("game install: lecture de l'installation indisponible dans ce serveur")
)

// Replay3DSettings : ce que app_settings.json porte du rejeu 3D.
type Replay3DSettings struct {
	// State : non_demande (clé absente), refuse ou actif.
	State string `json:"etat" enum:"non_demande,refuse,actif" doc:"État du rejeu 3D : question pas encore posée, refusée, ou activée."`
	// Deploy : racine `deploy` de l'installation de Halo Infinite, chemin absolu ; vide tant qu'aucune n'est choisie.
	Deploy string `json:"deploy" doc:"Dossier deploy de l'installation de Halo Infinite (chemin absolu) ; vide tant qu'aucune n'est choisie."`
	// CacheCap : plafond du cache des fichiers 3D, en octets (au moins 1 Go).
	CacheCap int64 `json:"plafond_cache" doc:"Plafond du cache des fichiers 3D, en octets (20 Go par défaut, 1 Go au minimum)."`
	// Dir : dossier des fichiers 3D, chemin absolu ; vide = emplacement par défaut (voir Replay3DStatus).
	Dir string `json:"dossier" doc:"Dossier des fichiers 3D (chemin absolu). Vide = emplacement par défaut."`
	// SameMapAuto : quand la carte d'un match vient d'être préparée, les autres matchs des 30 derniers jours joués sur la
	// même carte se préparent d'eux-mêmes, en tâche de fond ([port.Replay3DSameMapWindow]). Vrai par défaut ; faux vide
	// aussi la file de ces préparations.
	SameMapAuto bool `json:"meme_carte_auto" doc:"Prépare d'elle-même la 3D des autres matchs des 30 derniers jours d'une carte déjà préparée (tâche de fond, après les demandes et les nouveaux matchs). Activé par défaut."`
}

// Replay3DUpdate : les clés du réglage, en écriture partielle (PATCH /settings, clé `replay_3d`).
type Replay3DUpdate struct {
	State       *string `json:"etat,omitempty"`
	Deploy      *string `json:"deploy,omitempty"`
	CacheCap    *int64  `json:"plafond_cache,omitempty"`
	Dir         *string `json:"dossier,omitempty"`
	SameMapAuto *bool   `json:"meme_carte_auto,omitempty"`
}

// Replay3DStatus est la réponse de GET /settings/replay-3d : le réglage et ce que le serveur en déduit.
type Replay3DStatus struct {
	Replay3DSettings
	// DefaultDir : l'emplacement des fichiers 3D quand `dossier` est vide.
	DefaultDir string `json:"dossier_defaut" doc:"Emplacement des fichiers 3D quand le réglage est vide."`
	// GameFound : `deploy` désigne, à l'instant de la lecture, une racine deploy valide.
	GameFound bool `json:"jeu_trouve" doc:"Vrai quand le dossier du jeu enregistré existe et contient les cartes de Halo Infinite."`
	// SceneCompiled : la scène 3D est compilée dans ce serveur (build de bureau avec l'étiquette scene3d).
	SceneCompiled bool `json:"scene_compilee" doc:"Vrai quand la scène 3D est compilée dans ce serveur."`
}

// Boutiques que la recherche de l'installation du jeu accepte (valeurs de GameInstallSearchRequest.Store).
const (
	GameStoreSteam = "steam"
	GameStoreXbox  = "xbox"
)

// GameInstallSearchRequest : le corps de POST /desktop/game-install/search.
type GameInstallSearchRequest struct {
	Store string `json:"store" doc:"Boutique où le jeu a été acheté : steam ou xbox."`
}

// GameInstallSearchResult est la réponse de POST /desktop/game-install/search : les installations
// trouvées pour la boutique, chacune déjà vérifiée comme racine `deploy`.
type GameInstallSearchResult struct {
	Store      string   `json:"store" doc:"Boutique cherchée."`
	Candidates []string `json:"candidates" doc:"Dossiers deploy valides trouvés ; liste vide quand rien n'est trouvé."`
}
