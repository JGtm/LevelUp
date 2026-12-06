// Package teammates — teammates_service_role_time.go : LES RÔLES MVP ET LVP PAR MEMBRE — le temps passé
// dans chaque rôle par le joueur de la page et chaque membre choisi, sur les matchs mesurés du
// périmètre.
package teammates

import (
	"context"

	"levelup/go-api/internal/analysis/roletimeline"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service/roletimeload"
)

// WithRoleTimeline injecte la lecture des rôles dans le temps (câblée sous film.role_timeline). Nil :
// la page ne porte pas le bloc, comme un titre qui ne le produit pas.
func (s *TeammatesService) WithRoleTimeline(repo port.RoleTimelineRepository) *TeammatesService {
	s.roleTimelineRepo = repo
	return s
}

// buildSquadRoleTime rend le temps de chaque membre dans chaque rôle : le joueur de la page d'abord,
// puis les membres choisis dans leur ordre. UNE lecture bornée par les matchs du périmètre et ces
// joueurs (ADR 0036). Un membre sans match mesuré est absent ; aucune mesure : liste vide (nil).
func (s *TeammatesService) buildSquadRoleTime(
	ctx context.Context, rows []domain.SquadMatchRow, mainXUID string, teammates []domain.TeammateRow,
) []domain.SquadMemberRoleTime {
	if len(rows) == 0 {
		return nil
	}
	members := []roletimeline.Member{{XUID: mainXUID, Gamertag: s.gamertag}}
	for _, tm := range teammates {
		if tm.XUID != nil && *tm.XUID != "" {
			members = append(members, roletimeline.Member{XUID: *tm.XUID, Gamertag: tm.Gamertag})
		}
	}
	ids := make([]string, 0, len(rows))
	for i := range rows {
		ids = append(ids, rows[i].MatchID)
	}
	xuids := make([]string, 0, len(members))
	for _, m := range members {
		xuids = append(xuids, m.XUID)
	}
	got, ok := roletimeload.LoadTime(ctx, s.roleTimelineRepo, ids, xuids, "squad")
	if !ok {
		return nil
	}
	return roletimeline.ByMember(got, ids, members)
}
