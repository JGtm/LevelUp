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

// sessionWithIDs : une session affichée et les identifiants de ses matchs.
type sessionWithIDs struct {
	entry *domain.SessionCompareEntry
	ids   []string
}

// attachSessionRoleTimeStatus pose `role_time_status` sur chaque session présente. Une session mesurée
// (`role_time` posé) est `measured` sans lecture ; la lecture des passes, bornée par les matchs des
// sessions sans mesure, ne se fait que si l'une d'elles existe.
func (s *SessionPageService) attachSessionRoleTimeStatus(ctx context.Context, resp *domain.SessionPageResponse) {
	if s.roleTimelineRepo == nil || s.sessionXUID == "" {
		return
	}
	var empty []sessionWithIDs
	var emptyIDs []string
	for _, e := range []sessionWithIDs{
		{resp.CurrentSession, sessionMatchIDs(resp.Matches)},
		{resp.CompareSession, sessionMatchIDs(resp.CompareMatches)},
	} {
		switch {
		case e.entry == nil:
		case e.entry.RoleTime != nil:
			e.entry.RoleTimeStatus = domain.RoleTimelineMeasured
		default:
			empty = append(empty, e)
			emptyIDs = append(emptyIDs, e.ids...)
		}
	}
	passes, ok := roletimeload.LoadPasses(ctx, s.roleTimelineRepo, emptyIDs, "session_page")
	if !ok {
		return
	}
	for _, e := range empty {
		e.entry.RoleTimeStatus = emptyRoleTimeStatus(passes, e.ids)
	}
}

// emptyRoleTimeStatus dit pourquoi une session sans match mesuré n'a pas de rôles : `unmeasured` dès
// qu'un de ses matchs a une passe (film lu, mesure refusée), sinon `no_film`.
func emptyRoleTimeStatus(passes map[string]bool, ids []string) string {
	for _, id := range ids {
		if _, has := passes[id]; has {
			return domain.RoleTimelineUnmeasured
		}
	}
	return domain.RoleTimelineNoFilm
}
