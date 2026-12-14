package domain

import "time"

// ascension_progress.go — l'onglet « Progresser » de la page Ascension : le cap du moment (la campagne
// d'amélioration active), les objectifs en cours, les suggestions du coach et l'arc en cours. Tous les
// libellés sont résolus dans la langue de la requête.

// États du rythme d'un objectif (AscensionPace.State).
const (
	// PaceReached : la cible est atteinte.
	PaceReached = "reached"
	// PaceNotStarted : aucune progression encore.
	PaceNotStarted = "not_started"
	// PaceOnTrack : la part de la cible atteinte est au moins celle du temps écoulé.
	PaceOnTrack = "on_track"
	// PaceBehind : la part de la cible atteinte est en retard sur le temps écoulé.
	PaceBehind = "behind"
	// PaceOpen : l'objectif n'a pas d'échéance.
	PaceOpen = "open"
)

// États d'une étape d'arc (AscensionArcStep.Status).
const (
	ArcStepDone     = "done"
	ArcStepCurrent  = "current"
	ArcStepUpcoming = "upcoming"
	ArcStepMissed   = "missed"
)

// AscensionFocusTarget est l'objectif accepté du coach qui porte sur la dimension du cap : sa valeur
// visée et son avancement, dans l'unité de la mesure de l'objectif (pas sur l'échelle de la dimension).
type AscensionFocusTarget struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
	// Target est la valeur visée par l'objectif.
	Target float64 `json:"target"`
	// Direction est le sens de la cible : « at_least » (la valeur doit atteindre la cible) ou « at_most » (moins
	// est mieux : la valeur doit passer sous la cible).
	Direction string `json:"direction" enum:"at_least,at_most"`
}

// AscensionFocus est le cap du moment : la campagne d'amélioration active, à défaut la plus récente en
// pause (Status ; ses valeurs restent celles de sa dernière évaluation). Axis est une des six dimensions du
// profil, avec la clé et le libellé du Profil ; Start, Current et Series sont des positions de cette dimension
// (de 0 à 100, 50 = médiane). Start est absent quand le départ n'est pas mesuré (aucun match mesuré avant le
// démarrage), Current quand la campagne n'a pas encore été évaluée, Target quand le coach n'a aucun objectif
// en cours sur cette dimension. Series est la série lissée de la dimension depuis le départ.
type AscensionFocus struct {
	ID        string                `json:"id"`
	Status    string                `json:"status" enum:"active,paused"`
	Axis      AscensionLabeled      `json:"axis"`
	StartedAt time.Time             `json:"started_at"`
	Start     *float64              `json:"start,omitempty"`
	Current   *float64              `json:"current,omitempty"`
	Target    *AscensionFocusTarget `json:"target,omitempty"`
	Series    []float64             `json:"series"`
}

// AscensionPace situe un objectif par rapport à son échéance ; Label est le texte résolu.
type AscensionPace struct {
	State string `json:"state" enum:"reached,not_started,on_track,behind,open"`
	Label string `json:"label"`
}

// AscensionObjective est un objectif en cours. Source vaut "coach", "arc", "pilot_mode" ou "user" ; Tier est
// le palier de difficulté ; Points sont les points crédités à la réussite.
type AscensionObjective struct {
	ID     string  `json:"id"`
	Label  string  `json:"label"`
	Source string  `json:"source"`
	Tier   string  `json:"tier"`
	Points int     `json:"points"`
	Value  float64 `json:"value"`
	Target float64 `json:"target"`
	// Direction est le sens de la cible : « at_least » (la valeur doit atteindre la cible) ou « at_most » (moins
	// est mieux : la valeur doit passer sous la cible).
	Direction string        `json:"direction" enum:"at_least,at_most"`
	Pace      AscensionPace `json:"pace"`
	ExpiresAt *time.Time    `json:"expires_at,omitempty"`
}

// AscensionReach est la preuve d'atteignabilité d'une suggestion : sa cible a été atteinte Hits fois sur Of
// unités récentes.
type AscensionReach struct {
	Hits int `json:"hits"`
	Of   int `json:"of"`
}

// AscensionProposal est une suggestion du coach en attente. Why cite la mesure qui la motive et sa
// référence ; Measure est cette mesure du profil (absente quand la suggestion naît d'un autre signal) ;
// Reach est absent d'une suggestion écrite avant la preuve d'atteignabilité.
type AscensionProposal struct {
	ID      string            `json:"id"`
	Label   string            `json:"label"`
	Why     string            `json:"why"`
	Measure *AscensionLabeled `json:"measure,omitempty"`
	Reach   *AscensionReach   `json:"reach,omitempty"`
	Tier    string            `json:"tier"`
	Points  int               `json:"points"`
}

// AscensionArcStep est une étape de l'arc en cours ; Progress vaut de 0 à 1. Position est son rang dans l'arc (à
// partir de 1, avec des trous quand une étape a été retirée) : le rang d'une étape ajoutée est le plus grand + 1.
type AscensionArcStep struct {
	Label    string  `json:"label"`
	Position int     `json:"position"`
	Status   string  `json:"status" enum:"done,current,upcoming,missed"`
	Progress float64 `json:"progress"`
}

// AscensionArc est l'arc en cours ; il n'a aucune étape tant qu'un arc libre n'en a pas reçu.
type AscensionArc struct {
	ID    string             `json:"id"`
	Label string             `json:"label"`
	Steps []AscensionArcStep `json:"steps"`
}

// AscensionProgress est la réponse de la route de progression. Focus et Arc sont absents quand il n'y a ni
// cap ni arc en cours.
type AscensionProgress struct {
	Focus      *AscensionFocus      `json:"focus,omitempty"`
	Objectives []AscensionObjective `json:"objectives"`
	Proposals  []AscensionProposal  `json:"proposals"`
	Arc        *AscensionArc        `json:"arc,omitempty"`
}
