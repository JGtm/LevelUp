package port

// profile_store.go — les types des lectures de la note et de l'activité d'un joueur : note LUSR et sa série,
// jours joués, composantes de performance. Les lectures sont liées à UN joueur (ses bases) ; les services qui les
// consomment ne connaissent aucun type SQL.

import "time"

// ProfileLUSR est la dernière note LUSR du joueur (valeurs nulles quand il n'en a aucune) et le nombre de
// matchs notés.
type ProfileLUSR struct {
	Mu           float64
	Sigma        float64
	LastMatchAt  *time.Time
	MatchesCount int
}

// ProfileLUSRPoint est une note LUSR datée.
type ProfileLUSRPoint struct {
	At    time.Time
	Value float64
}

// ProfileMatchTime est l'instant de début (canonique) d'un match.
type ProfileMatchTime struct {
	MatchID string
	At      time.Time
}

// ProfileComponentAggregate agrège une composante LUSR sur l'historique du joueur ; un champ nil est une
// valeur inconnue (NULL).
type ProfileComponentAggregate struct {
	Name     string
	Avg      *float64
	Top20    *float64
	LastAvg  *float64
	FirstAvg *float64
	N        int
}
