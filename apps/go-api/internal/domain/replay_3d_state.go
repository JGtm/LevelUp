package domain

// replay_3d_state.go — l'état de la préparation du rejeu 3D d'un match et l'état de l'application de bureau
// (file, place occupée, plafond, espace libre) tels que les routes `/replay/3d/*` et `/desktop/replay-3d/*`
// les servent. Le texte `message` est résolu dans la langue de la requête (catalogue `replay3d.*`) ; les codes
// (`state`, `step`, `reason`) restent ceux que le web branche.

import "errors"

// Qualités d'une construction 3D. La valeur est celle que la route reçoit et rend.
const (
	Replay3DQualityStandard = "standard"
	Replay3DQualityHigh     = "high"
)

// États d'un match à une qualité (`Replay3DQualityState.State`).
const (
	// Replay3DBuildUnavailable : aucune scène ne sert ce match (réglage inactif, jeu absent, scène non ouverte).
	Replay3DBuildUnavailable = "unavailable"
	// Replay3DBuildStarting : la scène voulue par le réglage n'a pas fini de s'ouvrir au démarrage du serveur (quelques
	// secondes) ; la page relit l'état jusqu'à ce qu'elle soit ouverte.
	Replay3DBuildStarting = "starting"
	// Replay3DBuildAbsent : ni construit ni en file.
	Replay3DBuildAbsent = "absent"
	// Replay3DBuildQueued : en file chez LevelUp.
	Replay3DBuildQueued = "queued"
	// Replay3DBuildBuilding : étape en cours (`step`), avec son pourcentage pour la construction.
	Replay3DBuildBuilding = "building"
	// Replay3DBuildReady : construit et courant.
	Replay3DBuildReady = "ready"
	// Replay3DBuildOutdated : construit dans un format plus ancien de la scène ; la demande suivante le refait.
	Replay3DBuildOutdated = "outdated"
	// Replay3DBuildFailed : la dernière tentative a échoué (`reason`, `retryable`).
	Replay3DBuildFailed = "failed"
	// Replay3DBuildNoSpace : la garde d'espace libre a refusé la construction (`missing_bytes`).
	Replay3DBuildNoSpace = "no_space"
)

// Étapes d'un match en cours de préparation (`Replay3DQualityState.Step`).
const (
	Replay3DStepRegistering = "registering"
	Replay3DStepBuilding    = "building"
)

// Raisons d'un échec : elles fixent le texte que la page affiche (`Replay3DQualityState.Message`) et ne se servent pas.
const (
	// Replay3DReasonMapUnknown : la scène ne reconnaît pas la carte du match (définitif).
	Replay3DReasonMapUnknown = "map_unknown"
	// Replay3DReasonGameFilesMissing : les fichiers du jeu sont introuvables (définitif tant que le dossier du jeu ne change pas).
	Replay3DReasonGameFilesMissing = "game_files_missing"
	// Replay3DReasonBuildFailed : l'enregistrement ou la construction a échoué (réessayable).
	Replay3DReasonBuildFailed = "build_failed"
	// Replay3DReasonFilmMissing : le film du match n'est pas à l'archive (réessayable une fois le film archivé).
	Replay3DReasonFilmMissing = "film_missing"
)

// États des bibliothèques communes (`Replay3DLibrariesState.State`) : ceux d'une construction.
const (
	Replay3DLibrariesAbsent   = Replay3DBuildAbsent
	Replay3DLibrariesBuilding = Replay3DBuildBuilding
	Replay3DLibrariesReady    = Replay3DBuildReady
	Replay3DLibrariesFailed   = Replay3DBuildFailed
	// Replay3DLibrariesNoSpace : la garde d'espace libre a refusé la construction (`message` dit la place qui manque).
	Replay3DLibrariesNoSpace = Replay3DBuildNoSpace
)

// Replay3DQualityState : l'état d'un match pour une qualité de construction.
type Replay3DQualityState struct {
	State          string  `json:"state" enum:"unavailable,absent,queued,building,ready,outdated,failed,no_space" doc:"État de la préparation du rejeu 3D de ce match à cette qualité."`
	Position       int     `json:"position" doc:"Rang dans la file de LevelUp (1 = le suivant) ; 0 hors file."`
	Step           string  `json:"step,omitempty" enum:"registering,building" doc:"Étape en cours (état building seulement)."`
	Progress       float64 `json:"progress" doc:"Avancement de la construction, de 0 à 1 (étape building seulement)."`
	WaitingForGame bool    `json:"waiting_for_game" doc:"La file automatique attend la fin de la partie en cours."`
	// WaitingForDownload : la demande est en file et ne part pas tant que le jeu se télécharge.
	WaitingForDownload bool   `json:"waiting_for_download" doc:"La demande attend la fin du téléchargement du jeu ; elle reprend seule."`
	Retryable          bool   `json:"retryable" doc:"Un nouvel essai peut aboutir (état failed seulement)."`
	Message            string `json:"message" doc:"Texte à afficher, dans la langue de la requête ; vide quand l'état se passe de texte."`
}

// Replay3DMatchState : l'état d'un match aux deux qualités.
type Replay3DMatchState struct {
	Standard Replay3DQualityState `json:"standard" doc:"État de la préparation en qualité standard."`
	High     Replay3DQualityState `json:"high" doc:"État de la préparation en haute définition."`
}

// Replay3DPrepareRequest : le corps de POST .../replay/3d/prepare et .../replay/3d/cancel.
type Replay3DPrepareRequest struct {
	Quality string `json:"quality" enum:"standard,high" doc:"Qualité demandée : standard ou high (haute définition)."`
}

// Replay3DLibrariesState : l'état des bibliothèques communes (armes, armures, bras, peintures).
type Replay3DLibrariesState struct {
	State   string `json:"state" enum:"unavailable,absent,queued,building,ready,outdated,failed,no_space" doc:"État de la première construction des bibliothèques communes."`
	Message string `json:"message" doc:"Texte à afficher, dans la langue de la requête ; vide quand l'état se passe de texte."`
}

// Replay3DMapEntry : une carte construite que « Libérer l'espace » peut retirer.
type Replay3DMapEntry struct {
	MapKey string `json:"map_key" doc:"Clé de la carte dans le dossier des fichiers 3D."`
}

// Replay3DDesktopState : l'état d'ensemble de la préparation 3D, pour l'onglet Jeux.
type Replay3DDesktopState struct {
	Libraries      Replay3DLibrariesState `json:"libraries" doc:"État des bibliothèques communes."`
	QueueLength    int                    `json:"queue_length" doc:"Demandes en file, demande en cours comprise."`
	Maps           []Replay3DMapEntry     `json:"maps" doc:"Cartes construites, la plus anciennement ouverte d'abord."`
	MapsBytes      int64                  `json:"maps_bytes" doc:"Place des cartes et des calques de leurs matchs, en octets."`
	OverCapBytes   int64                  `json:"over_cap_bytes" doc:"Place des cartes au-dessus du plafond, en octets ; zéro quand le plafond est tenu."`
	LibrariesBytes int64                  `json:"libraries_bytes" doc:"Place des bibliothèques communes, jamais supprimées, en octets."`
	CapBytes       int64                  `json:"cap_bytes" doc:"Plafond du cache des cartes, en octets."`
	FreeBytes      int64                  `json:"free_bytes" doc:"Espace libre du disque qui porte le dossier des fichiers 3D, en octets."`
	Active         *Replay3DJobActive     `json:"active,omitempty" doc:"Préparation en cours ; absente quand la boucle est au repos."`
	Queue          []Replay3DJobQueued    `json:"queue" doc:"File ordonnée des demandes qui attendent, la suivante d'abord."`
	Failures       []Replay3DJobFailed    `json:"failures" doc:"Échecs récents, le plus récent d'abord."`
	FailuresTotal  int                    `json:"failures_total" doc:"Échecs que l'index tient, au-delà de la liste bornée."`
	ReadyTotal     int                    `json:"ready_total" doc:"Rejeux 3D prêts que l'index tient, au-delà de la liste bornée."`
	Recent         []Replay3DJobDone      `json:"recent" doc:"Derniers rejeux 3D préparés, le plus récent d'abord."`
	FormatNotice   string                 `json:"format_notice,omitempty" doc:"Texte, dans la langue de la requête : ce serveur travaille sur son dossier par défaut, le dossier choisi tenant des fichiers plus récents."`
}

// Replay3DPurgeRequest : le corps de POST /desktop/replay-3d/purge. Sans clé, la purge retire les cartes les
// plus anciennement ouvertes jusqu'à retrouver la place d'une construction.
type Replay3DPurgeRequest struct {
	MapKey  string `json:"map_key,omitempty" doc:"Retire cette carte seulement."`
	MatchID string `json:"match_id,omitempty" doc:"Retire les fichiers 3D de ce match seulement ; sa carte reste."`
}

// Replay3DPurgeResult : la réponse de la purge.
type Replay3DPurgeResult struct {
	Message   string `json:"message" doc:"Texte à afficher, dans la langue de la requête."`
	Satisfied bool   `json:"satisfied" doc:"Faux quand la libération n'a pas rendu la place d'une construction Standard (disque plein pour une autre raison) ; vrai sinon, et pour un retrait ciblé (carte ou match)."`
}

// Erreurs de la préparation 3D ; leur identité fixe le code d'API que les handlers rendent.
var (
	// ErrReplay3DUnavailable : aucune scène n'est ouverte dans ce processus.
	ErrReplay3DUnavailable = errors.New("replay 3d: scène non ouverte")
	// ErrReplay3DInvalidQuality : la qualité demandée n'est ni standard ni high.
	ErrReplay3DInvalidQuality = errors.New("replay 3d: qualité inconnue")
	// ErrReplay3DUnknownMatch : le match n'est pas au registre, ou son mode ne se rejoue pas.
	ErrReplay3DUnknownMatch = errors.New("replay 3d: match inconnu")
	// ErrReplay3DBuilding : une construction lit ces fichiers, rien n'a été retiré.
	ErrReplay3DBuilding = errors.New("replay 3d: construction en cours sur ces fichiers")
	// ErrReplay3DMapUnknown : la scène ne reconnaît pas la carte du match (typé par la scène, sans lecture de texte).
	ErrReplay3DMapUnknown = errors.New("replay 3d: carte non reconnue")
	// ErrReplay3DGameNotFound : le dossier du jeu n'est pas un dossier, aucune bibliothèque ne peut se construire
	// (typé par la scène, sans lecture de texte).
	ErrReplay3DGameNotFound = errors.New("replay 3d: installation du jeu introuvable")
	// ErrReplay3DGameDownloading : Steam n'a pas fini de télécharger le jeu, les bibliothèques attendent la fin du
	// téléchargement (typé par la scène, sans lecture de texte).
	ErrReplay3DGameDownloading = errors.New("replay 3d: jeu en cours de téléchargement")
)

// ErrReplay3DNoReplay : le match n'a pas de rejeu 2D, que la 3D suppose.
var ErrReplay3DNoReplay = errors.New("replay 3d: le match n'a pas de rejeu 2D")

// ErrReplay3DFilmMissing : le film du match n'est pas dans l'archive des films.
var ErrReplay3DFilmMissing = errors.New("replay 3d: film absent de l'archive")

// Replay3DFormat est le format des fichiers 3D que construit une version de la scène : le format des cartes et
// des calques, puis la révision de construction des calques d'objets. Deux versions de numéros différents se
// reconstruisent les fichiers l'une de l'autre ; le tampon que chaque serveur laisse dans le dossier commun
// garde le plus récent vu. Le zéro (aucun numéro) veut dire « format inconnu ».
type Replay3DFormat struct {
	Build   int `json:"build_format"`
	Variant int `json:"variant_revision"`
}

// Known dit si le format porte un numéro : un serveur compilé sans la scène n'en a pas.
func (f Replay3DFormat) Known() bool { return f.Build > 0 || f.Variant > 0 }

// Newer dit si f est plus récent que other : le format des cartes d'abord, la révision des calques ensuite.
func (f Replay3DFormat) Newer(other Replay3DFormat) bool {
	if f.Build != other.Build {
		return f.Build > other.Build
	}
	return f.Variant > other.Variant
}
