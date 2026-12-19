package port

// ascension_progress.go — l'onglet Progresser d'Ascension : le service que consomme le handler et les sources
// en lecture que ce service réunit. Aucune source n'écrit. Les libellés que les sources rendent sont déjà
// dans la langue de la requête.

import (
	"context"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/prestige"
)

// AscensionProgressService assemble l'onglet Progresser d'un joueur. Un joueur introuvable est un
// *ProgressionError de nature ProgErrPlayerNotFound.
type AscensionProgressService interface {
	Progress(ctx context.Context, playerSlug, titleSlug string, now time.Time) (domain.AscensionProgress, error)
}

// ProgressFocus est la campagne active telle que la source la lit : le cap sans sa cible, que le service
// tire des objectifs en cours (ProgressObjective.Dimension).
type ProgressFocus struct {
	ID        string // identifiant de la campagne
	Status    string // "active" ou "paused"
	Axis      string // clé de la dimension du profil ; le service en rend le libellé
	StartedAt time.Time
	Start     *float64
	Current   *float64
	Series    []float64
}

// ProgressFocusSource lit le cap du moment d'un joueur ; nil quand aucune campagne n'est active.
type ProgressFocusSource interface {
	Focus(ctx context.Context, playerSlug, titleSlug string, now time.Time) (*ProgressFocus, error)
}

// ProgressObjective est un objectif en cours. Source vaut "coach", "arc", "pilot_mode" ou "user".
type ProgressObjective struct {
	ID     string
	Label  string
	Source string
	Tier   string
	Points int
	Value  float64
	Target float64
	// Dimension est la dimension du profil que l'objectif fait progresser : celle de la suggestion du coach
	// dont il vient ; vide pour un objectif d'une autre origine ou d'une suggestion sans dimension.
	Dimension string
	// Direction est le sens de la cible ; une valeur nulle veut dire « pas encore mesuré ».
	Direction prestige.Direction
	CreatedAt time.Time
	ExpiresAt *time.Time
}

// ProgressArcStep est une étape de l'arc en cours : Status est celui de l'objectif de l'étape (prestige).
type ProgressArcStep struct {
	Label     string
	Position  int // rang dans l'arc, à partir de 1
	Status    string
	Value     float64
	Target    float64
	Direction prestige.Direction
}

// Statuts d'une étape d'arc, tels que les rend ProgressObjectivesSource.
const (
	ProgressStepDraft     = "draft"
	ProgressStepActive    = "active"
	ProgressStepCompleted = "completed"
	ProgressStepExpired   = "expired"
	ProgressStepAbandoned = "abandoned"
)

// ProgressArc est l'arc en cours, ses étapes dans l'ordre (aucune pour un arc libre tout juste créé) ;
// ID sert à l'abandonner.
type ProgressArc struct {
	ID    string
	Label string
	Steps []ProgressArcStep
}

// ProgressObjectives réunit les objectifs en cours et l'arc en cours (nil sans arc).
type ProgressObjectives struct {
	Active []ProgressObjective
	Arc    *ProgressArc
}

// ProgressObjectivesSource lit les objectifs et l'arc en cours d'un joueur.
type ProgressObjectivesSource interface {
	Objectives(ctx context.Context, playerSlug, titleSlug string) (ProgressObjectives, error)
}

// ProgressProposalsSource lit les suggestions du coach en attente d'un joueur, motif composé.
type ProgressProposalsSource interface {
	Proposals(ctx context.Context, playerSlug, titleSlug string) ([]domain.AscensionProposal, error)
}
