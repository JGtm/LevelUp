// Package roletimeload héberge la LECTURE des rôles MVP et LVP dans le temps commune aux services qui
// les servent (vue du match, page Sessions, Séries temporelles, Escouade, Tendances). Extrait pour être
// appelé sans duplication par `package service` ET par `service/teammates`, qui ne peut pas importer
// son parent.
//
// Un seul point décide de la dégradation : un lecteur nil (titre sans `film.role_timeline`) et une
// capability absente (`games.ErrCapabilityNotSupported`) ne posent rien sans journal ; une lecture en
// échec est journalisée avant de dégrader. Dans les trois cas l'appelant ne pose rien, jamais un zéro.
package roletimeload

import (
	"context"
	"errors"
	"log/slog"

	"levelup/go-api/internal/analysis/roletimeline"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
)

// LoadTime charge le temps par rôle des joueurs `xuids` sur `ids` en UNE lecture bornée par ces deux
// listes (ADR 0036). `scope` nomme l'appelant dans le journal. Rend faux quand l'appelant ne doit
// rien poser : lecteur nil, liste de matchs vide, lecture en échec.
func LoadTime(
	ctx context.Context, repo port.RoleTimelineRepository, ids, xuids []string, scope string,
) (map[string]map[string]roletimeline.PlayerTime, bool) {
	if repo == nil || len(ids) == 0 {
		return nil, false
	}
	got, err := repo.LoadRoleTime(ctx, ids, xuids)
	if err != nil {
		degrade(ctx, scope, len(ids), err)
		return nil, false
	}
	return got, true
}

// LoadPasses charge, en UNE lecture bornée par `ids`, quels matchs ont une passe retenue et si elle est
// mesurée. Rend faux quand l'appelant ne doit rien poser : lecteur nil, liste vide, lecture en échec.
func LoadPasses(ctx context.Context, repo port.RoleTimelineRepository, ids []string, scope string) (map[string]bool, bool) {
	if repo == nil || len(ids) == 0 {
		return nil, false
	}
	got, err := repo.LoadRolePasses(ctx, ids)
	if err != nil {
		degrade(ctx, scope, len(ids), err)
		return nil, false
	}
	return got, true
}

// LoadMatch charge la passe retenue d'UN match et rend son statut servi : `no_film` quand aucune
// passe n'est rangée, `unmeasured` quand la passe refuse la mesure, `measured` sinon. Rend faux quand
// l'appelant ne doit pas servir le bloc (lecteur nil, capability absente, lecture en échec).
func LoadMatch(
	ctx context.Context, repo port.RoleTimelineRepository, matchID, scope string,
) (roletimeline.MatchRoles, string, bool) {
	if repo == nil || matchID == "" {
		return roletimeline.MatchRoles{}, "", false
	}
	m, err := repo.LoadMatchRoles(ctx, matchID)
	switch {
	case errors.Is(err, port.ErrNotFound):
		return roletimeline.MatchRoles{}, domain.RoleTimelineNoFilm, true
	case err != nil:
		degrade(ctx, scope, 1, err)
		return roletimeline.MatchRoles{}, "", false
	case !m.Measured:
		return m, domain.RoleTimelineUnmeasured, true
	default:
		return m, domain.RoleTimelineMeasured, true
	}
}

// degrade journalise une lecture en échec, sauf une capability absente (cas normal d'un titre sans
// la mesure).
func degrade(ctx context.Context, scope string, matches int, err error) {
	if errors.Is(err, games.ErrCapabilityNotSupported) {
		return
	}
	slog.WarnContext(ctx, "rôles dans le temps illisibles, réponse servie sans la mesure",
		"scope", scope, "matchs", matches, "err", err)
}

// Block met une passe sous la forme servie. Hors `measured`, seul le statut est servi.
func Block(status string, m roletimeline.MatchRoles) *domain.MatchRoleTimeline {
	out := &domain.MatchRoleTimeline{Status: status}
	if status != domain.RoleTimelineMeasured {
		return out
	}
	out.SliceMS, out.Estimated = m.SliceMS, m.Estimated
	out.Slices = make([]domain.MatchRoleSlice, 0, len(m.Slices))
	for _, s := range m.Slices {
		out.Slices = append(out.Slices, domain.MatchRoleSlice{
			StartMS: s.StartMS, EndMS: s.EndMS, MVPXUID: s.MVPXUID, LVPXUID: s.LVPXUID,
		})
	}
	out.Players = make([]domain.MatchRolePlayer, 0, len(m.Players))
	for _, p := range m.Players {
		out.Players = append(out.Players, domain.MatchRolePlayer{
			XUID: p.XUID, MVPMS: p.MVPMS, LVPMS: p.LVPMS, RankedMS: p.RankedMS, JoinedMS: p.JoinedMS,
		})
	}
	return out
}
