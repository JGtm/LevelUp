package domain

import (
	"sort"
	"time"
)

// coach_tracking.go — le suivi des propositions du coach : de la proposition au succès, par mesure du
// profil, et part des candidates écartées par la règle d'atteignabilité. Un seul comptage : le serveur
// d'administration et l'outil en ligne de commande lisent le même (platform/duckdb.CollectCoachTracking)
// et le fusionnent par MergeCoachTracking.

// Événements de télémétrie du filtre d'atteignabilité : une ligne par candidate jugée, rangée dans la
// télémétrie Prestige du joueur (INSERT seul). `shown` (proposition affichée) n'est enregistré nulle part :
// le suivi ne le sert pas.
const (
	CoachReachKept    = "coach_reach_kept"
	CoachReachTooEasy = "coach_reach_too_easy"
	CoachReachTooHard = "coach_reach_too_hard"
)

// Périodes du suivi, en jours.
const (
	CoachTrackingPeriod30d = "30d"
	CoachTrackingPeriod90d = "90d"
	CoachTrackingPeriod12m = "12m"
)

// CoachTrackingDays rend la durée en jours d'une période ; faux pour une période inconnue.
func CoachTrackingDays(period string) (int, bool) {
	switch period {
	case CoachTrackingPeriod30d:
		return 30, true
	case CoachTrackingPeriod90d:
		return 90, true
	case CoachTrackingPeriod12m:
		return 365, true
	}
	return 0, false
}

// Genres d'une ligne par mesure : la mesure du profil, ou le signal d'origine quand la proposition n'en a pas.
const (
	CoachTrackingKindMeasure = "measure"
	CoachTrackingKindSignal  = "signal"
)

// CoachFunnel compte les propositions de la période par état enregistré. Proposed est le total ; les états
// sont ceux de la table des propositions (jamais d'état déduit). Succeeded compte les propositions acceptées
// dont l'objectif créé est terminé avec succès (un arc : toutes ses étapes).
type CoachFunnel struct {
	Proposed   int `json:"proposed"`
	Accepted   int `json:"accepted"`
	Ignored    int `json:"ignored"`
	Expired    int `json:"expired"`
	Superseded int `json:"superseded"`
	Obsoleted  int `json:"obsoleted"`
	Pending    int `json:"pending"`
	Succeeded  int `json:"succeeded"`
}

// CoachMeasureStat : le même découpage pour une mesure (ou un signal) ; Label est résolu dans la langue de
// la requête par le serveur.
type CoachMeasureStat struct {
	Key       string `json:"key"`
	Kind      string `json:"kind"`
	Label     string `json:"label"`
	Proposed  int    `json:"proposed"`
	Accepted  int    `json:"accepted"`
	Ignored   int    `json:"ignored"`
	Succeeded int    `json:"succeeded"`
}

// CoachReachFilter : les candidates jugées par la règle d'atteignabilité. Candidates = Kept + TooEasy +
// TooHard.
type CoachReachFilter struct {
	Candidates int `json:"candidates"`
	Kept       int `json:"kept"`
	TooEasy    int `json:"too_easy"`
	TooHard    int `json:"too_hard"`
}

// CoachTracking est la réponse du suivi pour un titre et une période.
type CoachTracking struct {
	TitleSlug      string             `json:"title_slug"`
	Period         string             `json:"period"`
	Since          string             `json:"since"`
	PlayersScanned int                `json:"players_scanned"`
	Funnel         CoachFunnel        `json:"funnel"`
	ByMeasure      []CoachMeasureStat `json:"by_measure"`
	ReachFilter    CoachReachFilter   `json:"reach_filter"`
}

// CoachTrackingCounts est le comptage d'un seul joueur (et, fusionné, de tous) : la clé de ByMeasure est
// (genre, clé).
type CoachTrackingCounts struct {
	Funnel      CoachFunnel
	ByMeasure   map[CoachMeasureKey]CoachMeasureStat
	ReachFilter CoachReachFilter
}

// CoachMeasureKey identifie une ligne par mesure.
type CoachMeasureKey struct{ Kind, Key string }

// NewCoachTrackingCounts rend un comptage vide, prêt à recevoir des lignes.
func NewCoachTrackingCounts() CoachTrackingCounts {
	return CoachTrackingCounts{ByMeasure: map[CoachMeasureKey]CoachMeasureStat{}}
}

// MergeCoachTracking additionne des comptages de joueurs.
func MergeCoachTracking(parts ...CoachTrackingCounts) CoachTrackingCounts {
	out := NewCoachTrackingCounts()
	for _, p := range parts {
		out.Funnel.Proposed += p.Funnel.Proposed
		out.Funnel.Accepted += p.Funnel.Accepted
		out.Funnel.Ignored += p.Funnel.Ignored
		out.Funnel.Expired += p.Funnel.Expired
		out.Funnel.Superseded += p.Funnel.Superseded
		out.Funnel.Obsoleted += p.Funnel.Obsoleted
		out.Funnel.Pending += p.Funnel.Pending
		out.Funnel.Succeeded += p.Funnel.Succeeded
		out.ReachFilter.Candidates += p.ReachFilter.Candidates
		out.ReachFilter.Kept += p.ReachFilter.Kept
		out.ReachFilter.TooEasy += p.ReachFilter.TooEasy
		out.ReachFilter.TooHard += p.ReachFilter.TooHard
		for k, s := range p.ByMeasure {
			m := out.ByMeasure[k]
			m.Key, m.Kind = k.Key, k.Kind
			m.Proposed += s.Proposed
			m.Accepted += s.Accepted
			m.Ignored += s.Ignored
			m.Succeeded += s.Succeeded
			out.ByMeasure[k] = m
		}
	}
	return out
}

// Rows rend les lignes par mesure, les plus proposées d'abord (puis par clé, ordre stable).
func (c CoachTrackingCounts) Rows() []CoachMeasureStat {
	rows := make([]CoachMeasureStat, 0, len(c.ByMeasure))
	for _, s := range c.ByMeasure {
		rows = append(rows, s)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Proposed != rows[j].Proposed {
			return rows[i].Proposed > rows[j].Proposed
		}
		if rows[i].Kind != rows[j].Kind {
			return rows[i].Kind < rows[j].Kind
		}
		return rows[i].Key < rows[j].Key
	})
	return rows
}

// CoachTrackingSince rend le début de la période finissant à `now`.
func CoachTrackingSince(now time.Time, days int) time.Time {
	return now.UTC().AddDate(0, 0, -days)
}
