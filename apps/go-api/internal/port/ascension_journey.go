package port

// ascension_journey.go — le parcours d'un joueur (onglet Parcours d'Ascension) : le service que consomme le
// handler et les sources en lecture que ce service réunit. Chaque source lit des lignes déjà écrites ; aucune
// n'écrit.

import (
	"context"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/prestige"
)

// AscensionJourneyQuery filtre le journal : Kinds vide = tous les genres, Limit <= 0 = valeur par défaut du
// service (qui borne aussi le maximum).
type AscensionJourneyQuery struct {
	Kinds []string
	Limit int
}

// AscensionJourneyService assemble le parcours d'un joueur. Un joueur introuvable est un *ProgressionError
// de nature ProgErrPlayerNotFound.
type AscensionJourneyService interface {
	Journey(ctx context.Context, playerSlug, titleSlug string, q AscensionJourneyQuery, now time.Time) (domain.AscensionJourney, error)
}

// Statuts d'un objectif terminé, tels que les rend JourneyObjectivesSource.
const (
	JourneyObjectiveCompleted = "completed"
	JourneyObjectiveExpired   = "expired"
	JourneyObjectiveAbandoned = "abandoned"
)

// JourneyObjective est un objectif terminé (réussi, expiré ou abandonné). At est la date de cette fin ;
// Label est dans la langue de la requête. ArcID est vide pour un objectif seul ; Points sont les points
// crédités à la réussite (0 sinon).
type JourneyObjective struct {
	ID     string
	Label  string
	Status string
	At     time.Time
	ArcID  string
	Tier   string
	Points int
	// Target est la cible de l'objectif (dans l'échelle de sa métrique), atteinte puisque l'objectif est réussi. La
	// valeur effectivement atteinte n'est pas conservée à la fin d'un objectif, et la métrique d'un objectif ne porte
	// pas d'unité d'affichage fiable : seule la cible est servie, sans unité.
	Target float64
	// Direction est le sens de la cible : une cible « au plus » s'écrit « sous N » au journal.
	Direction prestige.Direction
}

// JourneyArc est un arc terminé ; Title est dans la langue de la requête.
type JourneyArc struct {
	ID          string
	Title       string
	CompletedAt time.Time
	// BonusPoints est le bonus crédité à la fin de l'arc (0 si aucun).
	BonusPoints int
}

// JourneyObjectivesSource lit les objectifs et arcs terminés d'un joueur depuis `since`.
type JourneyObjectivesSource interface {
	FinishedObjectives(ctx context.Context, playerSlug, titleSlug string, since time.Time) ([]JourneyObjective, []JourneyArc, error)
}

// JourneyPrestigeState est l'état Prestige d'un joueur : total de points, niveau et événements de points
// depuis une date.
type JourneyPrestigeState struct {
	Points int
	Level  prestige.Level
	Events []prestige.PrestigeEvent
	// Levels : les niveaux de la configuration, noms dans la langue de la requête.
	Levels []prestige.LevelThreshold
}

// JourneyPrestigeSource lit l'état Prestige d'un joueur ; les événements sont bornés par `since`.
type JourneyPrestigeSource interface {
	PrestigeState(ctx context.Context, playerSlug, titleSlug string, since time.Time) (JourneyPrestigeState, error)
	// FriendsPoints rend le total de points des amis suivis du joueur, du plus haut au plus bas.
	FriendsPoints(ctx context.Context, playerSlug, titleSlug string) ([]domain.AscensionJourneyFriend, error)
}

// JourneyTierGain est un palier de note gagné, tel que la notification de montée le consigne.
type JourneyTierGain struct {
	ID            string
	At            time.Time
	RatingType    string
	Tier          string
	SubTier       int
	PlaylistGroup string
}

// JourneyTierSource lit les paliers de note gagnés par un joueur depuis `since`.
type JourneyTierSource interface {
	TierGains(ctx context.Context, playerSlug string, since time.Time) ([]JourneyTierGain, error)
}

// JourneyMilestoneSource rend la valeur actuelle de chaque métrique cumulative des jalons d'un joueur.
type JourneyMilestoneSource interface {
	MilestoneValues(ctx context.Context, playerSlug string) (map[string]float64, error)
}

// JourneyActivitySource rend les matchs datés d'un joueur sur [since, until] : le calendrier d'activité en tire
// les jours joués. Un match peut y figurer plusieurs fois.
type JourneyActivitySource interface {
	MatchDays(ctx context.Context, playerSlug string, since, until time.Time) ([]ProfileMatchTime, error)
}

// JourneyRatingSource rend les notes LUSR datées d'un joueur sur [since, until], en ordre chronologique.
type JourneyRatingSource interface {
	RatingPoints(ctx context.Context, playerSlug string, since, until time.Time) ([]ProfileLUSRPoint, error)
}

// JourneyGameChallenge est un défi officiel du jeu terminé : FinishedAt est la première capture où le défi
// est à l'état terminé. Titles porte le titre de chaque langue capturée (clé = code de langue, vide pour
// une capture sans langue).
type JourneyGameChallenge struct {
	Path       string
	FinishedAt time.Time
	XP         int
	Titles     map[string]string
}

// JourneyGameChallengeSource lit les défis officiels du jeu qu'un joueur a terminés depuis `since`, du plus
// récent au plus ancien, une ligne par défi.
type JourneyGameChallengeSource interface {
	FinishedGameChallenges(ctx context.Context, playerSlug string, since time.Time) ([]JourneyGameChallenge, error)
}

// JourneyLevelGain est un niveau de prestige gagné, tel que la notification de montée le consigne : ID est
// l'indice du niveau atteint (celui que porte l'adresse de la notification), Name son nom dans la langue de la
// requête.
type JourneyLevelGain struct {
	ID    string
	At    time.Time
	Level int
	Name  string
}

// JourneyLevelSource lit les niveaux de prestige gagnés par un joueur depuis `since`.
type JourneyLevelSource interface {
	LevelGains(ctx context.Context, playerSlug string, since time.Time) ([]JourneyLevelGain, error)
}
