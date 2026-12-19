package service

// timeseries_service_role_time.go : LES RÔLES MVP ET LVP DES SÉRIES TEMPORELLES — le temps passé dans
// chaque rôle par session, par semaine ou par mois, sur l'historique solo du joueur.

import (
	"context"
	"time"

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

// attachRolesOverTime pose `roles_over_time` sur la réponse : UNE lecture bornée par les matchs de
// l'historique solo et le joueur de la page (ADR 0036), regroupée par session puis, quand les sessions
// sont trop nombreuses, par semaine ou par mois : la population et l'échelle de buildSoloSessionPerf.
// Le filtre de période de la page n'y entre pas. Aucun match mesuré : champ absent, jamais un zéro.
func (s *TimeseriesService) attachRolesOverTime(
	ctx context.Context, resp *domain.TimeseriesPageResponse, historical []legacymatch.StatsMatchRow,
) {
	if s.roleTimelineRepo == nil || s.playerXUID == "" || len(historical) == 0 {
		return
	}
	got, ok := roletimeload.LoadTime(ctx, s.roleTimelineRepo, idsDesMatchs(historical), []string{s.playerXUID}, "timeseries")
	if !ok {
		return
	}
	matches := make([]roletimeline.SessionMatch, 0, len(historical))
	for i := range historical {
		label := historical[i].SessionLabel
		if label == nil || *label == "" {
			continue
		}
		matches = append(matches, roletimeline.SessionMatch{ID: historical[i].MatchID, Session: *label, Start: historical[i].StartTime})
	}
	resp.RolesOverTime = rolesOverTime(roletimeline.BySession(matches, got, s.playerXUID))
}

// rolesOverTime choisit la largeur des périodes : les sessions telles quelles jusqu'à sessionSeriesCap,
// sinon les semaines, sinon les mois. Nil sans session mesurée.
func rolesOverTime(sessions []roletimeline.TimePoint) *domain.RolesOverTime {
	if len(sessions) == 0 {
		return nil
	}
	granularity, pts := sessionSeriesBySession, sessions
	for _, mode := range []string{sessionSeriesByWeek, sessionSeriesByMonth} {
		if len(pts) <= sessionSeriesCap {
			break
		}
		granularity = mode
		pts = roletimeline.Rollup(sessions, func(t time.Time) (string, time.Time) { return sessionSeriesBucket(mode, t) })
	}
	out := &domain.RolesOverTime{Granularity: granularity, Points: make([]domain.RolePeriodPoint, 0, len(pts))}
	for _, p := range pts {
		out.Points = append(out.Points, domain.RolePeriodPoint{
			PeriodLabel: p.Label, StartedAtUTC: p.Start.UTC().Format(time.RFC3339), RoleTime: p.Time,
		})
	}
	return out
}
