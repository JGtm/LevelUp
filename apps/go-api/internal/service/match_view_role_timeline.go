package service

// match_view_role_timeline.go — LES RÔLES MVP ET LVP DANS LE TEMPS DE LA VUE DU MATCH : la passe
// rangée du match, posée sur l'onglet du tableau des scores, sa dernière tranche alignée sur le badge
// de fin de match servi par la même réponse.

import (
	"context"
	"log/slog"

	"levelup/go-api/internal/analysis/roletimeline"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service/roletimeload"
)

// roleTimelineRealignedCounter compte les lectures dont la dernière tranche rangée différait du
// badge servi (base modifiée depuis l'écriture de la passe).
const roleTimelineRealignedCounter = "match_view_role_timeline_realigned_total"

// WithRoleTimeline injecte la lecture des rôles dans le temps (câblée sous film.role_timeline). Nil :
// l'onglet ne porte jamais le bloc, comme un titre qui ne le produit pas.
func (s *MatchViewService) WithRoleTimeline(r port.RoleTimelineRepository) *MatchViewService {
	s.roleTimelineRepo = r
	return s
}

// applyTeamRoleTimeline pose `role_timeline` sur l'onglet du tableau des scores. UNE lecture, celle du
// match. Le badge de fin de match est celui des lignes `is_mvp` / `is_lvp` de `team` : la dernière
// tranche servie le porte toujours (une seule source du rôle final), et un écart avec la passe
// rangée est journalisé et compté. Lecteur nil, capability absente ou lecture en échec : champ absent.
func (s *MatchViewService) applyTeamRoleTimeline(ctx context.Context, matchID string, team *domain.MatchTeamTab) {
	if team == nil {
		return
	}
	m, status, ok := roletimeload.LoadMatch(ctx, s.roleTimelineRepo, matchID, "match_view")
	if !ok {
		return
	}
	mvp, lvp := badgeOfScoreboard(team.Scoreboard)
	if roletimeline.AlignLastSlice(&m, mvp, lvp) {
		observability.IncCounterT(s.titleSlug, roleTimelineRealignedCounter)
		slog.InfoContext(ctx, "rôles dans le temps : dernière tranche alignée sur le badge servi",
			"match_id", matchID, "calc_rev", m.CalcRev)
	}
	team.RoleTimeline = roletimeload.Block(status, m)
}

// badgeOfScoreboard rend le MVP et le LVP du badge de fin de match des lignes servies (vides = aucun).
func badgeOfScoreboard(rows []domain.MatchScoreboardRow) (mvp, lvp string) {
	for i := range rows {
		if rows[i].IsMVP {
			mvp = rows[i].XUID
		}
		if rows[i].IsLVP {
			lvp = rows[i].XUID
		}
	}
	return mvp, lvp
}
