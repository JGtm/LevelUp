package prestige

import (
	"math"
	"strconv"
	"time"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/domain"
)

// squad_reach_session.go - portée d'un objectif d'escouade CUMULATIF jugée par session commune (D-32).
//
// Un modèle cumulatif porte sur un total (matchs joués, médailles cumulées...) : juger chaque match
// n'a pas de sens, et une durée calendaire non plus (l'escouade ne joue pas toutes les semaines).
// L'unité de la règle de portée devient la session commune : les matchs joués par tout le roster sont
// regroupés par analysis.ComputeSessions (écart maximal analysis.DefaultSessionGapMinutes entre deux
// matchs, le découpage du reste du projet), la métrique est cumulée par membre et par session.
//
// Règle de la cible par session : cible du modèle (NormalTarget, par membre) divisée par le nombre de
// sessions que l'escouade joue typiquement sur la durée de l'objectif, arrondi, au moins 1 :
//   - fenêtre en sessions (WindowSession, N) : N sessions, par définition du modèle ;
//   - fenêtre en jours (WindowRollingDays, N) : rythme réel de l'escouade, soit les sessions lues
//     rapportées aux jours écoulés entre la plus ancienne et now, multiplié par N ;
//   - fenêtre en matchs (WindowLastNMatches, N) : N matchs divisés par le nombre moyen de matchs par
//     session lue ;
//   - toute autre fenêtre (échéance, valeur illisible) : 1 session (la cible entière tient en une session).
//
// Un coup au but est une session où CHAQUE membre atteint la cible ramenée à une session ; les bornes
// sont celles de Reach.Acceptable, sur les ReachUnits sessions les plus récentes (proportion sur celles
// qui existent, minimum ReachMinHits coups au but).

// ReachUnitKind dit ce que compte une preuve de portée servie avec une suggestion d'escouade.
type ReachUnitKind string

const (
	ReachPerMatch   ReachUnitKind = "match"
	ReachPerSession ReachUnitKind = "session"
)

// SquadReach est la preuve de portée d'une suggestion d'escouade : Reach plus l'unité comptée.
type SquadReach struct {
	Reach
	Unit ReachUnitKind `json:"unit"`
}

// squadReachMatchLimit borne la lecture des matchs communs pour couvrir ReachUnits sessions.
const squadReachMatchLimit = ReachUnits * 10

// squadSession est une session commune : début, nombre de matchs et métrique cumulée par membre.
type squadSession struct {
	start   time.Time
	matches int
	sums    map[string]float64
}

// squadSessions regroupe les matchs communs en sessions (de la plus ancienne à la plus récente). Quand la
// lecture a atteint sa borne (truncated), la plus ancienne session peut être incomplète : elle est écartée
// s'il en reste une autre.
func squadSessions(matches []SquadMatchMetric, truncated bool) []squadSession {
	rows := make([]domain.SessionMatchRow, 0, len(matches))
	byID := make(map[string]SquadMatchMetric, len(matches))
	for _, m := range matches {
		rows = append(rows, domain.SessionMatchRow{MatchID: m.MatchID, StartTime: m.StartTime})
		byID[m.MatchID] = m
	}
	var out []squadSession
	for _, a := range analysis.ComputeSessions(rows, analysis.DefaultSessionGapMinutes) {
		for len(out) <= a.SessionID {
			out = append(out, squadSession{sums: map[string]float64{}})
		}
		m := byID[a.MatchID]
		sess := &out[a.SessionID]
		if sess.matches == 0 || m.StartTime.Before(sess.start) {
			sess.start = m.StartTime
		}
		sess.matches++
		for x, v := range m.Values {
			sess.sums[x] += v
		}
	}
	if truncated && len(out) > 1 {
		out = out[1:]
	}
	return out
}

// sessionsPerObjective est le nombre de sessions qu'une escouade joue typiquement sur la durée de
// l'objectif du modèle (règle en tête de fichier), au moins 1.
func sessionsPerObjective(t Template, sessions []squadSession, matchCount int, now time.Time) int {
	n, err := strconv.Atoi(t.WindowValue)
	if err != nil || n <= 0 || len(sessions) == 0 {
		return 1
	}
	var perObjective float64
	switch t.WindowType {
	case WindowSession:
		perObjective = float64(n)
	case WindowRollingDays:
		days := math.Max(1, now.Sub(sessions[0].start).Hours()/24)
		perObjective = float64(len(sessions)) / days * float64(n)
	case WindowLastNMatches:
		if matchCount > 0 {
			perObjective = float64(n) * float64(len(sessions)) / float64(matchCount)
		}
	}
	return max(1, int(math.Round(perObjective)))
}

// squadSessionReach juge le modèle cumulatif par session commune : les ReachUnits sessions les plus
// récentes, la cible par session = NormalTarget / sessionsPerObjective.
func squadSessionReach(roster []string, matches []SquadMatchMetric, t Template, now time.Time) Reach {
	sessions := squadSessions(matches, len(matches) >= squadReachMatchLimit)
	perObjective := sessionsPerObjective(t, sessions, len(matches), now)
	if len(sessions) > ReachUnits {
		sessions = sessions[len(sessions)-ReachUnits:]
	}
	target := t.NormalTarget / float64(perObjective)
	r := Reach{Of: len(sessions)}
	for _, sess := range sessions {
		if sessionReached(roster, sess, target) {
			r.Hits++
		}
	}
	return r
}

// sessionReached : chaque membre du roster atteint la cible sur le cumul de la session.
func sessionReached(roster []string, sess squadSession, target float64) bool {
	for _, x := range roster {
		if sess.sums[x] < target {
			return false
		}
	}
	return true
}
