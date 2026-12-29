package domain

// replay_3d_jobs.go — le détail de la préparation du rejeu 3D que l'état d'ensemble sert à la page « Tâches » de
// l'administration : la préparation en cours, la file ordonnée, les échecs récents et les derniers rejeux prêts,
// et les références que les commandes de cette page reçoivent. Les textes (`message`) sont résolus dans la
// langue de la requête (catalogue `replay3d.*`) ; les codes restent ceux que le web branche.

import (
	"errors"
	"time"
)

// Ce que la file attend avant de reprendre une demande (`Replay3DJobQueued.WaitingFor`).
const (
	// Replay3DWaitGame : une préparation automatique attend la fin de la partie en cours.
	Replay3DWaitGame = "game"
	// Replay3DWaitFilm : le film du match n'est pas encore à l'archive ; la reprise se fait seule à l'heure dite.
	Replay3DWaitFilm = "film"
	// Replay3DWaitDownload : Steam télécharge encore le jeu ; la reprise se fait seule une fois le jeu complet.
	Replay3DWaitDownload = "download"
)

// Replay3DJobMatch : le match d'un travail de préparation, avec ce que le registre en dit.
type Replay3DJobMatch struct {
	TitleSlug string     `json:"title_slug" doc:"Titre du match."`
	MatchID   string     `json:"match_id" doc:"Identifiant complet du match au registre."`
	XUID      string     `json:"xuid" doc:"Joueur dont le jeton sert aux lectures de l'API Halo ; vide quand l'index d'avant son suivi ne le porte pas. La page en tire le lien vers le rejeu."`
	MapName   string     `json:"map_name" doc:"Nom de carte brut du registre ; vide tant que le registre n'a pas été lu."`
	ModeName  string     `json:"mode_name" doc:"Nom du mode du registre, sans le suffixe de carte ; vide tant que le registre n'a pas été lu."`
	PlayedAt  *time.Time `json:"played_at,omitempty" doc:"Fin du match, quand le registre la donne."`
}

// Replay3DJobActive : la préparation que la boucle traite en ce moment.
type Replay3DJobActive struct {
	Match     Replay3DJobMatch `json:"match" doc:"Match en cours de préparation."`
	Quality   string           `json:"quality" enum:"standard,high" doc:"Qualité en cours de construction."`
	Step      string           `json:"step" enum:"registering,building" doc:"Étape en cours."`
	Progress  float64          `json:"progress" doc:"Avancement de la construction, de 0 à 1 (étape building seulement)."`
	StartedAt time.Time        `json:"started_at" doc:"Début de la préparation."`
	Message   string           `json:"message" doc:"Texte de l'étape, dans la langue de la requête."`
}

// Replay3DJobQueued : une demande qui attend dans la file.
type Replay3DJobQueued struct {
	Position      int              `json:"position" doc:"Rang dans la file (1 = la suivante)."`
	Match         Replay3DJobMatch `json:"match" doc:"Match en file."`
	Quality       string           `json:"quality" enum:"standard,high" doc:"Qualité demandée."`
	Requested     bool             `json:"requested" doc:"Demande du joueur ; faux : préparation automatique."`
	WaitingFor    string           `json:"waiting_for,omitempty" enum:"game,film,download" doc:"Ce que la demande attend : la fin de la partie (game), l'arrivée du film à l'archive (film) ou la fin du téléchargement du jeu (download)."`
	NextAttemptAt *time.Time       `json:"next_attempt_at,omitempty" doc:"Heure de la prochaine tentative, quand la demande attend le film."`
}

// Replay3DJobFailed : une préparation qui a échoué ou que la garde d'espace a refusée.
type Replay3DJobFailed struct {
	Match     Replay3DJobMatch `json:"match" doc:"Match dont la préparation a échoué."`
	Quality   string           `json:"quality" enum:"standard,high" doc:"Qualité tentée."`
	Message   string           `json:"message" doc:"Cause en clair, dans la langue de la requête."`
	Retryable bool             `json:"retryable" doc:"Un nouvel essai peut aboutir et le joueur du match est connu."`
	FailedAt  time.Time        `json:"failed_at" doc:"Date de l'échec."`
}

// Replay3DJobDone : un rejeu 3D préparé.
type Replay3DJobDone struct {
	Match      Replay3DJobMatch `json:"match" doc:"Match préparé."`
	Quality    string           `json:"quality" enum:"standard,high" doc:"Qualité construite."`
	FinishedAt time.Time        `json:"finished_at" doc:"Fin de la préparation."`
	DurationMS int64            `json:"duration_ms" doc:"Durée de la préparation en millisecondes ; zéro quand elle n'a pas été mesurée."`
}

// Replay3DJobRef désigne une demande de la file par son match et sa qualité.
type Replay3DJobRef struct {
	TitleSlug string `json:"title_slug" minLength:"1" doc:"Titre du match."`
	MatchID   string `json:"match_id" minLength:"1" doc:"Identifiant complet du match, tel que l'état d'ensemble le sert."`
	Quality   string `json:"quality" enum:"standard,high" doc:"Qualité de la demande."`
}

// Replay3DRetryRequest : le corps de POST /desktop/replay-3d/jobs/retry.
type Replay3DRetryRequest struct {
	Job *Replay3DJobRef `json:"job,omitempty" doc:"Une seule préparation à relancer ; absente : tous les échecs réessayables."`
}

// ErrReplay3DJobNotFound : la demande désignée n'est pas (ou plus) là : ni en file, ni parmi les échecs réessayables.
var ErrReplay3DJobNotFound = errors.New("replay 3d: demande introuvable")
