package domain

import "time"

// ascension_journey.go — le parcours d'un joueur (onglet Parcours d'Ascension) : journal des événements,
// note LUSR sur 12 mois, records, calendrier, séries, prochains jalons et bloc Prestige. Tout est lu à la
// demande à partir de lignes déjà écrites ; rien n'est stocké pour lui.

// Genres d'événement du journal, valeurs de `kind` et du filtre `kinds`.
const (
	JourneyKindObjective     = "objectif"
	JourneyKindArc           = "arc"
	JourneyKindRecord        = "record"
	JourneyKindMilestone     = "jalon"
	JourneyKindStreak        = "serie"
	JourneyKindTier          = "palier"
	JourneyKindGameChallenge = "defi"
	JourneyKindLevel         = "niveau"
	JourneyKindCap           = "cap"
)

// AllJourneyKinds liste les genres d'événement dans l'ordre du contrat.
func AllJourneyKinds() []string {
	return []string{
		JourneyKindObjective, JourneyKindArc, JourneyKindRecord,
		JourneyKindMilestone, JourneyKindStreak, JourneyKindTier, JourneyKindGameChallenge, JourneyKindLevel,
		JourneyKindCap,
	}
}

// Statuts d'une série dans le parcours.
const (
	JourneyStreakActive = "active"
	JourneyStreakPaused = "paused"
	JourneyStreakBroken = "broken"
)

// AscensionJourneyPoint est une valeur datée (jour UTC, YYYY-MM-DD).
type AscensionJourneyPoint struct {
	Date  string  `json:"date"`
	Value float64 `json:"value"`
}

// AscensionJourneyEvent est une ligne du journal. ID est celui de la ligne source (objectif, arc, record
// battu, jalon, série, notification de palier) : il désigne l'événement de façon stable.
type AscensionJourneyEvent struct {
	ID     string    `json:"id"`
	Kind   string    `json:"kind"`
	Date   time.Time `json:"date"`
	Label  string    `json:"label"`
	Detail string    `json:"detail,omitempty"`
}

// AscensionJourneyWeek sont les points gagnés pendant une semaine (lundi UTC, YYYY-MM-DD), par source.
type AscensionJourneyWeek struct {
	Week         string `json:"week"`
	Objectives   int    `json:"objectives"`
	Arcs         int    `json:"arcs"`
	StreakBonus  int    `json:"streak_bonus"`
	OtherSources int    `json:"other_sources,omitempty"`
}

// AscensionJourneyFriend est le total de points Prestige d'un ami suivi.
type AscensionJourneyFriend struct {
	Gamertag string `json:"gamertag"`
	Points   int    `json:"points"`
}

// AscensionJourneyLevel est un niveau de prestige : son libellé dans la langue de la requête et le total de points
// qui l'ouvre.
type AscensionJourneyLevel struct {
	Label     string `json:"label"`
	Threshold int    `json:"threshold"`
}

// AscensionJourneyPrestige est le bloc Prestige du parcours. NextThreshold est absent au niveau maximal.
// Bonus est le multiplicateur de série en cours (1 = aucun bonus).
type AscensionJourneyPrestige struct {
	Level         int                      `json:"level"`
	LevelName     string                   `json:"level_name"`
	Points        int                      `json:"points"`
	NextThreshold *int                     `json:"next_threshold,omitempty"`
	Bonus         float64                  `json:"bonus"`
	Weekly        []AscensionJourneyWeek   `json:"weekly"`
	Friends       []AscensionJourneyFriend `json:"friends"`
	// Levels : tous les niveaux de la configuration, du plus bas au plus haut, pour tracer les seuils.
	Levels []AscensionJourneyLevel `json:"levels"`
}

// AscensionJourneyRecord est une métrique avec son meilleur des 90 derniers jours et son record de
// carrière ; une valeur absente est nil.
type AscensionJourneyRecord struct {
	Metric     string   `json:"metric"`
	Label      string   `json:"label"`
	RecentBest *float64 `json:"recent_best,omitempty"`
	CareerBest *float64 `json:"career_best,omitempty"`
}

// AscensionJourneyStreak est une série à tracer sous le calendrier : de son premier à son dernier jour.
type AscensionJourneyStreak struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Status string `json:"status"`
	// BrokenAt : jour de l'interruption (YYYY-MM-DD), seulement pour une série rompue dont la date est connue.
	BrokenAt *string `json:"broken_at,omitempty"`
}

// AscensionJourneyGameWeek est le bilan d'une semaine (lundi UTC, YYYY-MM-DD) des défis officiels du jeu :
// défis terminés et XP gagnée.
type AscensionJourneyGameWeek struct {
	Week      string `json:"week"`
	Completed int    `json:"completed"`
	XP        int    `json:"xp"`
}

// AscensionJourneyMilestone est un jalon non obtenu avec la valeur actuelle et son seuil.
type AscensionJourneyMilestone struct {
	Label     string  `json:"label"`
	Value     float64 `json:"value"`
	Threshold float64 `json:"threshold"`
}

// AscensionJourney est la réponse de l'onglet Parcours. Prestige est nil quand le module est désactivé.
type AscensionJourney struct {
	RatingYear []AscensionJourneyPoint `json:"rating_year"`
	Events     []AscensionJourneyEvent `json:"events"`
	// RatingMarks : les événements posés en repère sur la courbe de note (records, arcs, paliers) sur les douze
	// mois, indépendants du filtre et de la limite du journal.
	RatingMarks    []AscensionJourneyEvent     `json:"rating_marks"`
	Prestige       *AscensionJourneyPrestige   `json:"prestige,omitempty"`
	Records        []AscensionJourneyRecord    `json:"records"`
	Calendar       []ActivityDay               `json:"calendar"`
	Streaks        []AscensionJourneyStreak    `json:"streaks"`
	NextMilestones []AscensionJourneyMilestone `json:"next_milestones"`
	// GameChallenges : défis officiels du jeu terminés et XP par semaine, sur les douze dernières semaines.
	GameChallenges []AscensionJourneyGameWeek `json:"game_challenges"`
}

// ActivityDay est un jour où le joueur a joué au moins un match (les jours vides sont omis : le front les
// rend en cases neutres).
type ActivityDay struct {
	Date  string `json:"date"`  // jour UTC (YYYY-MM-DD)
	Count int    `json:"count"` // nombre de matchs distincts ce jour-là
}
