package ascension

import (
	"context"
	"fmt"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/analysis/narrative"
	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/domain/highlightevent"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/games/canonical"
)

// firstBloodObservations dérive le bilan des ouvertures de chaque joueur humain par match : +1 pour le
// premier frag du match, -1 pour la première mort, 0 sinon. Les humains d'un match sont ceux que le tableau
// des scores a rendus. Un match sans aucun événement n'est pas mesuré.
func firstBloodObservations(ctx context.Context, sc Scope, ids []string, scoreboard []playerdims.Observation) ([]playerdims.Observation, error) {
	if !sc.has(games.CapMatchEventsTimeline) {
		return nil, nil
	}
	events, err := sc.Dims.KillDeathEvents(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("événements de frag: %w", err)
	}
	byMatch := map[string][]analysis.ImpactEvent{}
	for _, ev := range events {
		if ev.TimeMS < 0 {
			continue
		}
		switch ev.EventType {
		case string(canonical.EventKill):
			byMatch[ev.MatchID] = append(byMatch[ev.MatchID], analysis.ImpactEvent{
				TimeMS: ev.TimeMS, EventType: highlightevent.EventTypeKill, ActorXUID: deref(ev.KillerXUID)})
		case string(canonical.EventDeath):
			byMatch[ev.MatchID] = append(byMatch[ev.MatchID], analysis.ImpactEvent{
				TimeMS: ev.TimeMS, EventType: highlightevent.EventTypeDeath, ActorXUID: deref(ev.VictimXUID)})
		}
	}
	var out []playerdims.Observation
	for _, o := range scoreboard {
		if o.Key != playerdims.MeasureAssists {
			continue
		}
		evs, ok := byMatch[o.MatchID]
		if !ok {
			continue
		}
		bal := 0.0
		if fb := analysis.FirstBlood(evs); fb != nil && fb.ActorXUID == o.XUID {
			bal++
		}
		if fd := analysis.FirstDeath(evs); fd != nil && fd.ActorXUID == o.XUID {
			bal--
		}
		out = append(out, playerdims.Observation{MatchID: o.MatchID, XUID: o.XUID, Key: playerdims.MeasureFirstBloodBalance, Value: bal})
	}
	return out, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// roleMeasures associe chaque rôle d'objectif à la mesure de sa part dans l'objectif de l'équipe.
var roleMeasures = []struct {
	role    narrative.ObjectiveRole
	measure string
}{
	{narrative.ObjectiveRoleTake, playerdims.MeasureObjectiveTakeShare},
	{narrative.ObjectiveRoleDefend, playerdims.MeasureObjectiveDefShare},
	{narrative.ObjectiveRoleHold, playerdims.MeasureObjectiveHoldShare},
}

// objectiveObservations dérive, par match à objectifs, la part de chaque joueur dans les actions de son
// équipe (prise, défense, tenue) et ses frags d'objectif. Une équipe sans aucune action sur un rôle ne
// donne pas de part pour ce rôle.
func objectiveObservations(ctx context.Context, sc Scope, ids []string) ([]playerdims.Observation, error) {
	if !sc.has(games.CapMatchObjectiveStats) {
		return nil, nil
	}
	byMatch, err := sc.Dims.ObjectiveTeamRows(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("lignes d'objectif: %w", err)
	}
	var out []playerdims.Observation
	for matchID, rows := range byMatch {
		for _, rm := range roleMeasures {
			out = append(out, roleShares(matchID, rows, rm.role, rm.measure)...)
		}
		for _, r := range rows {
			if r.Family == "" {
				continue
			}
			out = append(out, playerdims.Observation{
				MatchID: matchID, XUID: r.XUID, Key: playerdims.MeasureObjectiveKills,
				Value: float64(narrative.ObjectiveKillsOf(r.Values)),
			})
		}
	}
	return out, nil
}

// roleShares calcule la part de chaque ligne dans le total de son équipe pour un rôle.
func roleShares(matchID string, rows []narrative.ObjectiveTeamRow, role narrative.ObjectiveRole, measure string) []playerdims.Observation {
	cols := narrative.ObjectiveRoleColumns(role)
	mine := make([]float64, len(rows))
	team := map[int]float64{}
	for i, r := range rows {
		if r.Family == "" || r.TeamID == narrative.NoObjectiveTeam {
			continue
		}
		for _, c := range cols {
			mine[i] += r.Values[c]
		}
		team[r.TeamID] += mine[i]
	}
	var out []playerdims.Observation
	for i, r := range rows {
		if r.Family == "" || r.TeamID == narrative.NoObjectiveTeam || team[r.TeamID] <= 0 {
			continue
		}
		out = append(out, playerdims.Observation{MatchID: matchID, XUID: r.XUID, Key: measure, Value: mine[i] / team[r.TeamID]})
	}
	return out
}
