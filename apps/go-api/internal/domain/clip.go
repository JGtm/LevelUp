package domain

// clip.go — LES CLIPS DES TEMPS FORTS : un clip est le MP4 qu'une page de rendu du bureau tire du rejeu 3D pour un
// moment (un joueur, deux bornes sur l'axe du rejeu). Ce fichier porte ce que la file des clips (service/clips)
// persiste, ce que les routes `/desktop/clips/*` servent, et les erreurs que `service/clips`, `service` et
// `api/handlers` partagent par `errors.Is`. Le serveur ne sert que des codes et un texte déjà résolu dans la
// langue de la requête (`message`) : le web écrit le reste.

import (
	"errors"
	"time"

	"levelup/go-api/internal/i18n"
)

// États d'un clip dans la file. `paused` n'est jamais écrit dans le fichier de la file : c'est un clip `queued` que
// la file retient en ce moment (partie en cours, préparation 3D, place libre insuffisante ; voir `pause_reason`).
const (
	ClipStateQueued    = "queued"
	ClipStatePaused    = "paused"
	ClipStateRunning   = "running"
	ClipStateReady     = "ready"
	ClipStateFailed    = "failed"
	ClipStateCancelled = "cancelled"
)

// Causes qui retiennent la file (`ClipQueueBlock.Reason`, `ClipJobView.PauseReason`), de la plus prioritaire à la
// moins prioritaire : la partie en cours prend la carte graphique, puis les rejeux 2D, la synchronisation et la
// préparation 3D passent avant les clips (ordre : rejeux, préparation 3D, clips). La scène 3D qui démarre est la dernière :
// elle ne dure que les secondes de l'ouverture, au lancement du serveur.
const (
	ClipWaitGame            = "game"
	ClipWaitReplayRegen     = "replay_regen"
	ClipWaitSync            = "sync"
	ClipWaitPreparation3D   = "preparation_3d"
	ClipWaitScene3DStarting = "scene_3d_starting"
	ClipWaitLowDisk         = "low_disk"
)

// Raisons d'un échec (`ClipJob.Reason`) : elles fixent le texte que le web affiche, jamais la cause brute.
const (
	// ClipReasonRenderFailed : la page de rendu a déclaré l'échec (scène, encodage, son).
	ClipReasonRenderFailed = "render_failed"
	// ClipReasonRenderStalled : la page de rendu n'a plus donné signe de vie, après plusieurs reprises.
	ClipReasonRenderStalled = "render_stalled"
	// ClipReasonMomentGone : le moment n'est plus dans les temps forts du match (recalcul, rejeu régénéré).
	ClipReasonMomentGone = "moment_gone"
	// ClipReasonPreparation3DFailed : le rejeu 3D du match n'a pas pu être préparé en haute définition.
	ClipReasonPreparation3DFailed = "preparation_3d_failed"
	// ClipReasonStoreFailed : le MP4 reçu n'a pas pu être rangé dans la bibliothèque.
	ClipReasonStoreFailed = "store_failed"
)

// Natures d'une origine de média (`media_files.origin`). Absente (NULL) : un fichier déposé par l'utilisateur.
const (
	// MediaOriginReplay3DClip : un clip généré depuis le rejeu 3D ; le web le reconnaît à son symbole de pellicule.
	MediaOriginReplay3DClip = "replay_3d_clip"
)

// Plafonds du MP4 reçu et réglages de rendu. La DURÉE du clip (de 8 à 20 s, fin raccourcie par la mort du joueur) n'est
// pas décidée ici : le serveur donne les bornes du MOMENT et les instants de ses actes, la page de rendu applique les
// règles de durée (features/match-replay/export/clipWindow.ts).
const (
	// ClipMaxBytes : taille maximale du MP4 reçu. Un clip de 20 s en 1080p à 60 images par seconde pèse environ
	// 32 Mo : huit fois plus laisse la place à un débit élevé sans accepter un fichier quelconque.
	ClipMaxBytes int64 = 256 << 20
	// ClipMinFreeBytes : espace libre sous lequel aucun rendu ne démarre : 2 Go.
	ClipMinFreeBytes int64 = 2 << 30
	// ClipDefaultWarnBytes : total occupé par les clips au-delà duquel un avertissement s'affiche : 10 Go.
	ClipDefaultWarnBytes int64 = 10 << 30
	// ClipMaxRequestItems : nombre de moments d'une même demande ; ce n'est pas un plafond de clips par match.
	ClipMaxRequestItems = 200
	// ClipFPS30 et ClipFPS60 : les deux cadences que la page de rendu accepte.
	ClipFPS30 = 30
	ClipFPS60 = 60
	// ClipResolution : la hauteur du rendu, en pixels (1080p ; la page accepte aussi 720).
	ClipResolution = 1080
	// ClipRulesMoment : les bornes servies sont celles d'un moment fort, la page y applique ses règles de durée.
	ClipRulesMoment = "moment"
)

// ClipJob : un clip demandé, tel que la file le persiste (fichier `clip_queue.json`). Il ne porte aucun secret.
type ClipJob struct {
	// ID : identifiant stable de la demande, dérivé du titre, du match et du moment : une même demande garde le
	// même identifiant (le doublon est sans effet).
	ID        string `json:"id"`
	TitleSlug string `json:"title_slug"`
	// MatchID : l'identifiant du match tel que la demande l'a donné.
	MatchID string `json:"match_id"`
	// PlayerSlug : le joueur suivi qui a demandé le clip ; le média lui est rattaché.
	PlayerSlug string `json:"player_slug"`
	// MomentID : l'identité du moment (temps forts du match) ; XUID : le joueur dont le clip montre la vue.
	MomentID string `json:"moment_id"`
	XUID     string `json:"xuid"`
	// Kind : la nature du moment (clutch, objective, ...), rendue à la page pour la marge d'avant du clip ; vide sur un
	// clip demandé avant qu'elle soit rangée (aucune marge).
	Kind string `json:"kind,omitempty"`
	// StartReplayMs et EndReplayMs : les bornes du MOMENT sur l'axe du rejeu (images du document x pas), telles que le
	// détecteur les donne ; ActsMs : les instants de ses actes sur le même axe.
	StartReplayMs int64   `json:"start_replay_ms"`
	EndReplayMs   int64   `json:"end_replay_ms"`
	ActsMs        []int64 `json:"acts_ms,omitempty"`
	// StartMatchMs : le début du moment au chrono du match (le coup d'envoi se lit 0), le même instant que les
	// tableaux des temps forts ; absent quand le coup d'envoi du film n'est pas lu.
	StartMatchMs *int64 `json:"start_match_ms,omitempty"`
	// MapNames, ModeNames et PlayedAt : la carte et le mode du match (un libellé par langue, choisi à la lecture) et sa date
	// de fin, tels que le registre les dit ; vides ou absents tant que le registre ne les a pas donnés.
	MapNames  i18n.Text  `json:"map_names,omitempty"`
	ModeNames i18n.Text  `json:"mode_names,omitempty"`
	PlayedAt  *time.Time `json:"played_at,omitempty"`
	// FPS : la cadence du rendu.
	FPS int `json:"fps"`
	// State : queued, running, ready, failed ou cancelled (jamais paused : voir plus haut).
	State string `json:"state"`
	// Reason : la raison d'un échec ; vide sinon.
	Reason string `json:"reason,omitempty"`
	// Attempts : les prises par la page de rendu qui n'ont pas abouti ; borne les reprises d'un rendu qui cale.
	Attempts    int        `json:"attempts"`
	RequestedAt time.Time  `json:"requested_at"`
	FinishedAt  *time.Time `json:"finished_at,omitempty"`
	// MediaID, MediaPath et SizeBytes : le média de la bibliothèque une fois le clip prêt.
	MediaID   int64  `json:"media_id,omitempty"`
	MediaPath string `json:"media_path,omitempty"`
	SizeBytes int64  `json:"size_bytes,omitempty"`
	// MediaThumbPath : la miniature animée du média, sous la forme stockée en base ; vide quand il n'en a pas (les clips
	// prêts d'avant cette donnée aussi : la demande suivante du moment la lit).
	MediaThumbPath string `json:"media_thumbnail_path,omitempty"`
}

// ClipJobView : un clip de la file tel que la route d'état le sert.
type ClipJobView struct {
	ID            string `json:"id" doc:"Identifiant de la demande de clip."`
	TitleSlug     string `json:"title_slug"`
	MatchID       string `json:"match_id"`
	PlayerSlug    string `json:"player_slug" doc:"Joueur suivi qui a demandé le clip."`
	MomentID      string `json:"moment_id" doc:"Identité du moment des temps forts."`
	XUID          string `json:"xuid" doc:"Joueur dont le clip montre la vue."`
	StartReplayMs int64  `json:"start_replay_ms"`
	EndReplayMs   int64  `json:"end_replay_ms"`
	// StartMatchMs : l'instant du moment sur l'horloge du match, comme les tableaux des temps forts ; absent quand le
	// coup d'envoi du film n'est pas lu (l'axe du film n'est pas l'horloge du match).
	StartMatchMs *int64 `json:"start_match_ms,omitempty" doc:"Début du moment au chrono du match, en millisecondes (le coup d'envoi se lit 0) ; absent quand le coup d'envoi n'est pas lu."`
	MapName      string `json:"map_name" doc:"Carte du match dans la langue de la requête ; vide tant que le registre ne l'a pas donnée."`
	ModeName     string `json:"mode_name" doc:"Mode du match dans la langue de la requête, sans le suffixe de carte ; vide tant que le registre ne l'a pas donné."`
	// PlayedAt : la fin du match.
	PlayedAt *time.Time `json:"played_at,omitempty" doc:"Fin du match, quand le registre la donne."`
	FPS      int        `json:"fps"`
	State    string     `json:"state" enum:"queued,paused,running,ready,failed,cancelled" doc:"État du clip. paused : en file, retenu par une cause que message dit."`
	// Position : rang dans la file (1 = le suivant) ; 0 hors file.
	Position    int        `json:"position" doc:"Rang dans la file (1 = le suivant) ; 0 hors de la file."`
	Progress    float64    `json:"progress" doc:"Avancement du rendu, de 0 à 1 (clip en cours seulement)."`
	Message     string     `json:"message" doc:"Texte à afficher, dans la langue de la requête : la cause qui retient un clip en pause, la raison d'un échec ; vide quand l'état se passe de texte."`
	RequestedAt time.Time  `json:"requested_at"`
	FinishedAt  *time.Time `json:"finished_at,omitempty"`
	SizeBytes   int64      `json:"size_bytes,omitempty"`
	// ThumbnailURL : l'adresse de la miniature animée du média, que la galerie sert aussi ; absente tant que le clip n'est pas
	// prêt ou quand son média n'a pas de miniature.
	ThumbnailURL string `json:"thumbnail_url,omitempty" doc:"Adresse de la miniature animée du clip prêt (WebP) ; absente quand le clip n'est pas prêt ou n'a pas de miniature."`
}

// ClipQueueBlock : ce qui retient la file en ce moment ; vide quand rien ne la retient.
type ClipQueueBlock struct {
	Reason  string `json:"reason" enum:",game,replay_regen,sync,preparation_3d,scene_3d_starting,low_disk" doc:"Cause qui retient la file ; vide quand rien ne la retient."`
	Message string `json:"message" doc:"Texte à afficher, dans la langue de la requête ; vide quand rien ne retient la file."`
}

// ClipQueueState : la réponse de GET /desktop/clips : la file, la place occupée par les clips et l'espace libre.
type ClipQueueState struct {
	Jobs  []ClipJobView  `json:"jobs" doc:"Le clip en cours, puis ceux qui attendent dans l'ordre, puis les derniers terminés (le plus récent d'abord)."`
	Block ClipQueueBlock `json:"block"`
	// ClipCount et UsedBytes : les clips de la bibliothèque et la place qu'ils occupent.
	ClipCount int   `json:"clip_count" doc:"Clips générés présents dans la bibliothèque."`
	UsedBytes int64 `json:"used_bytes" doc:"Place occupée par les clips générés, en octets."`
	// WarnBytes : le seuil réglable ; OverWarn : le total le dépasse (WarnMessage le dit).
	WarnBytes   int64  `json:"warn_bytes" doc:"Seuil d'avertissement du total occupé, en octets (10 Go par défaut)."`
	OverWarn    bool   `json:"over_warn" doc:"Le total occupé dépasse le seuil d'avertissement."`
	WarnMessage string `json:"warn_message" doc:"Avertissement à afficher quand le total dépasse le seuil ; vide sinon."`
	// FreeBytes : l'espace libre du disque des clips ; le minimum sous lequel aucun rendu ne démarre est dit par le message
	// de la cause « place » (`Block.Message`).
	FreeBytes int64 `json:"free_bytes" doc:"Espace libre du disque qui porte les clips, en octets ; 0 quand il ne se lit pas."`
}

// ClipRequestItem : un moment demandé.
type ClipRequestItem struct {
	MatchID  string `json:"match_id" doc:"Match du moment."`
	MomentID string `json:"moment_id" doc:"Identité du moment (temps forts du match)."`
}

// ClipRequest : le corps de POST /players/{player_slug}/clips.
type ClipRequest struct {
	Items []ClipRequestItem `json:"items" doc:"Moments dont on veut le clip ; un moment déjà en file ou déjà rendu est sans effet."`
}

// Codes d'un moment refusé (`ClipRequestResult.Error`).
const (
	ClipErrorInvalid        = "invalid"
	ClipErrorNotParticipant = "match_not_participant"
	ClipErrorMomentNotFound = "moment_not_found"
	ClipErrorUnavailable    = "unavailable"
)

// ClipRequestResult : le sort d'un moment demandé. `job` est absent quand le moment est refusé (`error`).
type ClipRequestResult struct {
	MatchID  string       `json:"match_id"`
	MomentID string       `json:"moment_id"`
	Created  bool         `json:"created" doc:"Vrai quand la demande vient d'entrer dans la file ; faux pour un doublon (déjà en file, en cours ou déjà rendu)."`
	Error    string       `json:"error,omitempty" enum:"invalid,match_not_participant,moment_not_found,unavailable" doc:"Code du refus du moment ; absent quand il est accepté."`
	Job      *ClipJobView `json:"job,omitempty"`
}

// ClipRequestResponse : la réponse de POST /players/{player_slug}/clips.
type ClipRequestResponse struct {
	Items []ClipRequestResult `json:"items" doc:"Un résultat par moment demandé, dans l'ordre de la demande."`
}

// ClipTask : ce que la page de rendu reçoit pour rendre un clip.
type ClipTask struct {
	JobID string `json:"job_id"`
	// Claim : le jeton de cette prise ; la page le rend avec la progression, le MP4 et l'échec. Une prise perdue
	// (partie lancée, annulation, rendu qui cale) rend 409.
	Claim     string `json:"claim"`
	TitleSlug string `json:"title_slug"`
	MatchID   string `json:"match_id"`
	// PlayerSlug : le joueur suivi dont la page de rejeu s'ouvre (le chemin de la page est celui de ce joueur).
	PlayerSlug string `json:"player_slug" doc:"Joueur suivi dont la page de rejeu du match se rend."`
	// XUID : le joueur dont la vue est rendue (clipPov de la page).
	XUID string `json:"xuid" doc:"Joueur dont la vue est rendue (clipPov)."`
	// Kind : la nature du moment (clipKind) ; la page en tire la marge d'avant d'un clutch ou d'un objectif.
	Kind string `json:"kind,omitempty" doc:"Nature du moment (clipKind), pour la marge d'avant du clutch et de l'objectif."`
	// StartReplayMs, EndReplayMs et ActsMs : le moment sur l'axe du film (clipStart, clipEnd, clipActs) ; la page applique
	// ses règles de durée (clipRules = moment).
	StartReplayMs int64   `json:"start_replay_ms" doc:"Début du moment sur l'axe du film, en millisecondes (clipStart)."`
	EndReplayMs   int64   `json:"end_replay_ms" doc:"Fin du moment sur l'axe du film, en millisecondes (clipEnd)."`
	ActsMs        []int64 `json:"acts_ms" doc:"Instants des actes du moment sur l'axe du film, en millisecondes (clipActs)."`
	Rules         string  `json:"rules" enum:"moment" doc:"Règles de durée de la page : les bornes sont celles d'un moment fort (clipRules)."`
	FPS           int     `json:"fps" enum:"30,60" doc:"Cadence du rendu, en images par seconde (clipFps)."`
	Resolution    int     `json:"resolution" enum:"1080" doc:"Hauteur du rendu, en pixels (clipRes)."`
	Quality       string  `json:"quality" enum:"high" doc:"Qualité de la scène 3D du rendu : haute définition."`
}

// ClipNextResponse : la réponse de POST /desktop/clips/render/next. `task` est absent quand il n'y a rien à rendre
// maintenant ; `wait` dit pourquoi.
type ClipNextResponse struct {
	Task *ClipTask `json:"task,omitempty" doc:"Le clip à rendre ; absent quand il n'y a rien à rendre maintenant."`
	// Wait : la cause quand aucune tâche n'est donnée : une cause de ClipWait*, `busy` (un rendu est déjà en cours)
	// ou `idle` (la file est vide).
	Wait    string `json:"wait,omitempty" enum:"game,replay_regen,sync,preparation_3d,scene_3d_starting,low_disk,busy,idle" doc:"Pourquoi aucune tâche n'est donnée."`
	Message string `json:"message" doc:"Texte à afficher, dans la langue de la requête ; vide quand la file est simplement vide."`
	// RetryAfterS : le délai conseillé avant de redemander.
	RetryAfterS int `json:"retry_after_s" doc:"Délai conseillé avant de redemander une tâche, en secondes."`
}

// ClipProgressRequest : le corps de POST /desktop/clips/render/{job_id}/progress.
type ClipProgressRequest struct {
	Claim    string  `json:"claim"`
	Progress float64 `json:"progress" minimum:"0" maximum:"1" doc:"Avancement du rendu, de 0 à 1."`
}

// ClipProgressResponse : la réponse de la progression. `abort` vrai : la prise est perdue, la page abandonne ce rendu.
type ClipProgressResponse struct {
	Abort bool `json:"abort" doc:"Vrai quand la prise est perdue (partie lancée, annulation) : la page abandonne ce rendu."`
}

// Codes d'échec que la page de rendu peut déclarer ; tout autre code vaut `render_failed`.
const ClipFailCodeRender = "render_failed"

// ClipFailRequest : le corps de POST /desktop/clips/render/{job_id}/fail.
type ClipFailRequest struct {
	Claim  string `json:"claim"`
	Code   string `json:"code,omitempty" doc:"Code d'échec ; render_failed par défaut."`
	Detail string `json:"detail,omitempty" maxLength:"500" doc:"Cause brute, pour le journal seulement : elle n'est jamais servie."`
}

// ClipCancelRequest : le corps de POST /desktop/clips/cancel.
type ClipCancelRequest struct {
	JobID string `json:"job_id" doc:"Clip à annuler : retiré de la file, ou rendu en cours abandonné."`
}

// ClipSettingsRequest : le corps de POST /desktop/clips/settings.
type ClipSettingsRequest struct {
	WarnBytes int64 `json:"warn_bytes" minimum:"1" doc:"Nouveau seuil d'avertissement du total occupé par les clips, en octets."`
}

// Erreurs de la file des clips ; leur identité fixe le code d'API que les handlers rendent.
var (
	// ErrClipUnavailable : la file n'est pas reliée à ce serveur.
	ErrClipUnavailable = errors.New("clips: file non reliée")
	// ErrClipNotFound : aucun clip de cet identifiant.
	ErrClipNotFound = errors.New("clips: clip introuvable")
	// ErrClipNotCancellable : le clip est déjà terminé.
	ErrClipNotCancellable = errors.New("clips: clip déjà terminé")
	// ErrClipClaimLost : la prise du rendu n'est plus celle de l'appelant (annulé, remis en file, repris).
	ErrClipClaimLost = errors.New("clips: prise du rendu perdue")
	// ErrClipTooLarge : le MP4 dépasse [ClipMaxBytes].
	ErrClipTooLarge = errors.New("clips: fichier trop volumineux")
	// ErrClipBadType : le contenu reçu n'est pas un MP4.
	ErrClipBadType = errors.New("clips: contenu non MP4")
	// ErrClipMomentNotFound : le moment n'est pas dans les temps forts du match.
	ErrClipMomentNotFound = errors.New("clips: moment introuvable")
	// ErrClipInvalid : la demande est mal formée.
	ErrClipInvalid = errors.New("clips: demande invalide")
)
