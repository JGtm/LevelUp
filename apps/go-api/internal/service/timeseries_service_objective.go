// Package service — timeseries_service_objective.go : le bloc « Objectif » des séries temporelles :
// le cumul des actions d'objectif du périmètre et la série des éliminations liées à l'objectif par
// match à objectif.
package service

import (
	"context"
	"log/slog"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/legacymatch"
	"levelup/go-api/internal/observability/timing"
)

// attachObjectiveStats pose sur la réponse le cumul d'objectif (ObjectiveStats) et la série des
// éliminations d'objectif (ObjectiveKillsOverTime). Best-effort et gated : sans source (repo nil hors
// capability match.objective.stats), sans xuid ou sans match, rien n'est posé ; une lecture en échec
// laisse le champ concerné absent (journalisé), jamais la page en erreur.
func (s *TimeseriesService) attachObjectiveStats(ctx context.Context, resp *domain.TimeseriesPageResponse, matches []legacymatch.StatsMatchRow) {
	if s.objectiveStatsRepo == nil || s.playerXUID == "" || len(matches) == 0 {
		return
	}
	defer timing.FromContext(ctx).Section("objective_stats")()
	ids := make([]string, 0, len(matches))
	for _, m := range matches {
		ids = append(ids, m.MatchID)
	}
	resp.ObjectiveStats = s.loadObjectiveStats(ctx, ids)
	if resp.ObjectiveStats == nil {
		return // aucun match à objectif dans le périmètre : pas de série non plus
	}
	resp.ObjectiveKillsOverTime = s.objectiveKillsOverTime(ctx, matches, ids)
}

// loadObjectiveStats agrège (SUM) les stats objectifs du joueur suivi sur le scope. Nil si erreur SQL
// (journalisée) ou aucun match à objectif.
func (s *TimeseriesService) loadObjectiveStats(ctx context.Context, matchIDs []string) *domain.ObjectiveAggregate {
	byXUID, err := s.objectiveStatsRepo.LoadAggregatedByXUID(ctx, matchIDs, []string{s.playerXUID})
	if err != nil {
		slog.WarnContext(ctx, "timeseries: objective stats query failed (best-effort)",
			"player_xuid", s.playerXUID, "match_count", len(matchIDs), "err", err)
		return nil
	}
	return byXUID[s.playerXUID]
}

// objectiveKillsOverTime compose la série par période : les éliminations liées à l'objectif de chaque
// match du périmètre (domain.ObjectiveMatchKills), regroupées à la granularité de OutcomesOverTime.
// Nil si la lecture échoue (journalisée) ou si aucun match n'a ces éliminations mesurées.
func (s *TimeseriesService) objectiveKillsOverTime(
	ctx context.Context, matches []legacymatch.StatsMatchRow, ids []string,
) *domain.ObjectiveKillsSeries {
	kills, err := s.objectiveStatsRepo.LoadKillsByMatch(ctx, ids, s.playerXUID)
	if err != nil {
		slog.WarnContext(ctx, "timeseries: objective kills query failed (best-effort)",
			"player_xuid", s.playerXUID, "match_count", len(ids), "err", err)
		return nil
	}
	in := make([]analysis.ObjectiveKillsMatch, 0, len(matches))
	for _, m := range matches {
		in = append(in, analysis.ObjectiveKillsMatch{StartTime: m.StartTime, Kills: kills[m.MatchID]})
	}
	totalDays := analysis.ScopeSpanDays(matches[0].StartTime, matches[len(matches)-1].StartTime)
	return analysis.ObjectiveKillsPerPeriod(in, totalDays)
}
