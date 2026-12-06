package service

// timeseries_service_role_time.go : LES RÔLES MVP ET LVP DES SÉRIES TEMPORELLES — le temps passé dans
// chaque rôle par période, aux périodes des issues par période (OutcomesOverTime).

import (
	"context"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/analysis/roletimeline"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/legacymatch"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service/roletimeload"
)

// WithRoleTimeline injecte la lecture des rôles dans le temps (câblée sous film.role_timeline). Nil :
// la réponse ne porte jamais la série.
func (s *TimeseriesService) WithRoleTimeline(repo port.RoleTimelineRepository) *TimeseriesService {
	s.roleTimelineRepo = repo
	return s
}

// attachRolesOverTime pose `roles_over_time` sur la réponse : UNE lecture bornée par les matchs du
// périmètre filtré et le joueur de la page (ADR 0036), regroupée par [analysis.PeriodOf] sur la durée
// du périmètre, comme buildOutcomesOverTime. Aucun match mesuré : champ absent, jamais un zéro.
func (s *TimeseriesService) attachRolesOverTime(
	ctx context.Context, resp *domain.TimeseriesPageResponse, matches []legacymatch.StatsMatchRow,
) {
	if s.roleTimelineRepo == nil || s.playerXUID == "" || len(matches) == 0 {
		return
	}
	got, ok := roletimeload.LoadTime(ctx, s.roleTimelineRepo, idsDesMatchs(matches), []string{s.playerXUID}, "timeseries")
	if !ok {
		return
	}
	periods := make([]roletimeline.PeriodMatch, 0, len(matches))
	for i := range matches {
		periods = append(periods, roletimeline.PeriodMatch{ID: matches[i].MatchID, Start: matches[i].StartTime})
	}
	totalDays := analysis.ScopeSpanDays(matches[0].StartTime, matches[len(matches)-1].StartTime)
	resp.RolesOverTime = roletimeline.ByPeriod(periods, got, s.playerXUID, totalDays)
}
