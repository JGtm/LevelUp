package service

// session_page_role_time.go : LES RÔLES MVP ET LVP DE LA PAGE SESSIONS — le temps passé dans chaque
// rôle, sommé sur les matchs mesurés de la session affichée et de la session comparée.

import (
	"context"

	"levelup/go-api/internal/analysis/roletimeline"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service/roletimeload"
)

// WithSessionRoleTimeline injecte la lecture des rôles dans le temps (câblée sous film.role_timeline).
// Nil : aucune session ne porte le bloc, comme un titre qui ne le produit pas.
func (s *SessionPageService) WithSessionRoleTimeline(repo port.RoleTimelineRepository) *SessionPageService {
	s.roleTimelineRepo = repo
	return s
}

// attachSessionRoleTime pose `role_time` sur la session affichée et la session comparée. UNE lecture
// pour les deux sessions, bornée par la liste de leurs matchs et par le joueur de la page (ADR 0036).
// Une session sans match mesuré ne porte rien, jamais un zéro.
func (s *SessionPageService) attachSessionRoleTime(ctx context.Context, resp *domain.SessionPageResponse) {
	if s.roleTimelineRepo == nil || s.sessionXUID == "" {
		return
	}
	current, compare := sessionMatchIDs(resp.Matches), sessionMatchIDs(resp.CompareMatches)
	got, ok := roletimeload.LoadTime(ctx, s.roleTimelineRepo, append(append([]string{}, current...), compare...),
		[]string{s.sessionXUID}, "session_page")
	if !ok {
		return
	}
	applyRoleTimeToEntry(resp.CurrentSession, got, current, s.sessionXUID)
	applyRoleTimeToEntry(resp.CompareSession, got, compare, s.sessionXUID)
}

// sessionMatchIDs rend les identifiants des lignes d'une session, dans l'ordre.
func sessionMatchIDs(rows []domain.SessionDetailMatchRow) []string {
	ids := make([]string, 0, len(rows))
	for i := range rows {
		ids = append(ids, rows[i].MatchID)
	}
	return ids
}

// applyRoleTimeToEntry pose la somme des matchs mesurés de `ids` sur la session ; rien sans mesure.
func applyRoleTimeToEntry(
	entry *domain.SessionCompareEntry, got map[string]map[string]roletimeline.PlayerTime, ids []string, xuid string,
) {
	if entry == nil {
		return
	}
	if total, ok := roletimeline.Sum(got, ids, xuid); ok {
		entry.RoleTime = &total
	}
}
