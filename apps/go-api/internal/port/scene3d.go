package port

import (
	"context"
	"net/http"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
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
	// Register enregistre un match auprès de la scène : lectures de l'API Halo avec le jeton du joueur xuid, puis
	// identité de la carte lue dans le premier morceau du film. Un match déjà enregistré l'est de nouveau.
	Register(ctx context.Context, xuid string, m domain.Replay3DMatch) error
	// StartBuild met en file les constructions du match à la qualité (standard ou high) et rend l'état aussitôt.
	StartBuild(matchID, quality string) domain.Replay3DBuildStatus
	// Status rend l'état des constructions du match à la qualité.
	Status(matchID, quality string) domain.Replay3DBuildStatus
	// Cancel retire de la file ou arrête les constructions du match à la qualité.
	Cancel(matchID, quality string) domain.Replay3DBuildStatus
	// LibrariesStatus rend l'état de la première construction des bibliothèques communes.
	LibrariesStatus() domain.Replay3DBuildStatus
	// Usage mesure la place occupée par le dossier des fichiers 3D.
	Usage() (domain.Replay3DUsage, error)
	// RemoveMatch retire les fichiers construits d'un match ; sa carte reste. [domain.ErrReplay3DBuilding] quand une
	// construction les lit, rien n'étant alors retiré.
	RemoveMatch(matchID string) (freedBytes int64, err error)
	// RemoveMap retire une carte et les calques de ses matchs. Mêmes erreurs que RemoveMatch.
	RemoveMap(mapKey string) (freedBytes int64, err error)
	// PresenceFile rend le nom du fichier de présence que cet hôte tient dans le dossier des fichiers 3D (vide : aucun),
	// pour que [Scene3DPeerPresence] ne le compte pas parmi les autres hôtes.
	PresenceFile() string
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

// Scene3DPresence dit si un hôte de la scène tient sa présence sur le dossier des fichiers 3D dataDir, dans ce
// processus ou dans un autre. Une commande qui doit travailler scène fermée (le déplacement du dossier) la
// consulte avant d'écrire ; dans son propre processus, vrai veut dire « un autre hôte ». Les restes d'hôtes
// morts sont supprimés au passage. Son adaptateur est `scene3d.HostPresent`, que l'étiquette `scene3d` ne
// change pas : il se consulte aussi sur un serveur compilé sans la scène.
type Scene3DPresence func(dataDir string) (held bool, err error)

// Scene3DPeerPresence dit si un hôte de la scène AUTRE que celui dont le fichier de présence se nomme ownFile tient
// sa présence sur le dossier des fichiers 3D dataDir : un second serveur qui partage le dossier. Un serveur qui a
// ouvert son hôte se voit lui-même par [Scene3DPresence] ; celle-ci ne compte que ses voisins. Son adaptateur est
// `scene3d.OtherHostPresent`.
type Scene3DPeerPresence func(dataDir, ownFile string) (held bool, err error)

// Scene3DFormatRead lit le tampon de format du dossier des fichiers 3D dataDir : le format le plus récent qu'un serveur
// y ait posé, found faux quand il n'y en a pas. Un tampon illisible est une erreur, que l'appelant traite en absent.
// Son adaptateur est `scene3d.ReadFormat`.
type Scene3DFormatRead func(dataDir string) (f domain.Replay3DFormat, found bool, err error)

// Scene3DFormatRaise porte le tampon de format du dossier dataDir au format f s'il manque, est illisible ou annonce
// un format plus ancien ; il ne touche à rien sinon. Son adaptateur est `scene3d.RaiseFormat`.
type Scene3DFormatRaise func(ctx context.Context, dataDir string, f domain.Replay3DFormat) (wrote bool, err error)

// Scene3DShared est ce que deux serveurs qui partagent un dossier des fichiers 3D se disent par des fichiers de ce
// dossier (aucun document commun, donc aucune écriture perdue). Son adaptateur est `scene3d.Shared`, que l'étiquette
// `scene3d` ne change pas.
type Scene3DShared interface {
	// TouchOpened date à at l'ouverture de la carte mapKey, pour tous les serveurs du dossier dataDir.
	TouchOpened(dataDir, mapKey string, at time.Time) error
	// OpenedAt rend la dernière ouverture, lue au fichier commun, de chacune des cartes mapKeys ; une carte dont le
	// fichier manque n'est pas dans le résultat.
	OpenedAt(dataDir string, mapKeys []string) (map[string]time.Time, error)
	// ForgetOpened retire la date d'ouverture d'une carte qui n'existe plus.
	ForgetOpened(dataDir, mapKey string) error
	// PurgeBuildLocks supprime les fichiers de verrou de construction dont ni la carte ni le match n'existent dans
	// maps et que personne ne tient ; rend leur nombre. Un verrou tenu, la présence des hôtes et le tampon de format
	// ne sont jamais touchés.
	PurgeBuildLocks(dataDir string, maps []domain.Replay3DMapUsage) (removed int, err error)
}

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

// Replay3DMatchInfo est ce que le registre des matchs dit d'un match pour sa préparation 3D.
type Replay3DMatchInfo struct {
	// Known : le match est au registre (et son préfixe n'est pas ambigu).
	Known bool
	// FullID : l'identifiant complet du registre.
	FullID string
	// MapName : le nom de carte brut du registre ; vide si absent.
	MapName string
	// MapID : l'identifiant de la carte au registre (actif de la carte) ; vide si absent.
	MapID string
	// MapLabels et ModeLabels sont les libellés d'affichage de la carte et du mode, un par langue (i18n.Text, à
	// choisir par la langue de la requête) : jamais le pair_name brut. Vides quand le registre ne les a pas.
	MapLabels  i18n.Text
	ModeLabels i18n.Text
	// EndedAt : l'heure de fin du match (UTC) ; zéro si le registre ne la porte pas.
	EndedAt time.Time
	// UnmanagedMode : le rejeu ne fabrique pas le mode du match.
	UnmanagedMode bool
	// ArtifactPresent : le rejeu 2D du match est rangé.
	ArtifactPresent bool
}

// Replay3DRef désigne un match de la préparation 3D : son titre, son identifiant et le joueur dont le
// jeton sert aux lectures de l'API Halo.
type Replay3DRef struct {
	TitleSlug string
	MatchID   string
	XUID      string
}

// Replay3DControl est la préparation du rejeu 3D vue par les handlers : l'état d'un match, les demandes du
// joueur, l'état d'ensemble de l'application de bureau et la libération de la place.
type Replay3DControl interface {
	// MatchState rend l'état du match aux deux qualités. Sans scène ouverte, les deux sont `unavailable`.
	MatchState(ctx context.Context, ref Replay3DRef) (domain.Replay3DMatchState, error)
	// Prepare met la demande du joueur devant la file ; un refus faute de place est un état rendu, jamais une
	// erreur. Erreurs : [domain.ErrReplay3DInvalidQuality], [domain.ErrReplay3DUnavailable],
	// [domain.ErrReplay3DUnknownMatch].
	Prepare(ctx context.Context, ref Replay3DRef, quality string) (domain.Replay3DMatchState, error)
	// Cancel retire la demande de la file ou arrête sa construction. Mêmes erreurs que Prepare.
	Cancel(ctx context.Context, ref Replay3DRef, quality string) (domain.Replay3DMatchState, error)
	// DesktopState rend la file, la place occupée, le plafond, l'espace libre et l'état des bibliothèques.
	DesktopState(ctx context.Context) (domain.Replay3DDesktopState, error)
	// Purge libère de la place. Erreurs : [domain.ErrReplay3DUnavailable], [domain.ErrReplay3DBuilding].
	Purge(ctx context.Context, req domain.Replay3DPurgeRequest) (domain.Replay3DPurgeResult, error)
	// PromoteJob fait passer une demande de la file en tête. Erreurs : [domain.ErrReplay3DInvalidQuality],
	// [domain.ErrReplay3DUnavailable], [domain.ErrReplay3DJobNotFound]. Rend l'état d'ensemble mis à jour.
	PromoteJob(ctx context.Context, ref domain.Replay3DJobRef) (domain.Replay3DDesktopState, error)
	// CancelJob retire une demande de la file ou arrête sa construction. Mêmes erreurs que Cancel.
	CancelJob(ctx context.Context, ref domain.Replay3DJobRef) (domain.Replay3DDesktopState, error)
	// RetryFailed remet en file les échecs réessayables, ou celui que job désigne ; [domain.ErrReplay3DJobNotFound]
	// quand job ne désigne aucun échec réessayable.
	RetryFailed(ctx context.Context, job *domain.Replay3DJobRef) (domain.Replay3DDesktopState, error)
	// ClearFailures efface la liste des échecs récents ; les fichiers construits ne sont pas touchés.
	ClearFailures(ctx context.Context) (domain.Replay3DDesktopState, error)
}

// Replay3DConstructionState dit si la préparation 3D construit quelque chose à cet instant. C'est ce que la file des clips
// lit : un rendu de clip ne tourne jamais en parallèle d'une construction 3D (carte graphique et mémoire partagées). Une
// demande qui attend dans la file, ou son film, n'est pas une construction.
type Replay3DConstructionState interface {
	// ConstructionRunning : une construction 3D est donnée à la scène et n'a pas fini. Faux sans scène ouverte.
	ConstructionRunning() bool
}

// ReplayFullDocument rend le document STOCKÉ d'un rejeu, tous ses champs de décodeur, avec la clé `killCauses`
// ajoutée quand le match en a : ce que la scène 3D du bureau lit, que le document servi à la page ne porte pas en
// entier. Une interface à part de [ReplayService] : la page n'en a pas l'usage.
type ReplayFullDocument interface {
	// GetFullReplay rend les octets du document JSON. [ErrReplayNotAvailable] sans rejeu ou pour un mode non géré.
	GetFullReplay(ctx context.Context, matchID string) ([]byte, error)
}
