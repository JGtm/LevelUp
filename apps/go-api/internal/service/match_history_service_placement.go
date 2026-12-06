package service

// match_history_service_placement.go : la place au tableau des scores et le titre de fin de match des
// lignes de la page servie (colonne « Placement » de l'Explorateur). Une lecture groupée des tableaux
// finaux des seuls matchs de la page (bornée par la pagination, ADR 0036), puis le badge de la page du
// match (analysis.ComputeMVPLVP) sur chaque tableau : le titre de la ligne est celui du badge.

import (
	"context"
	"log/slog"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability/timing"
	"levelup/go-api/internal/port"
)

// WithFinalScoreboards branche la lecture des tableaux finaux et le xuid du joueur de la page, qui
// voyagent ensemble : un tableau ne dit rien sans le joueur à y chercher. Non câblé ou xuid vide :
// les lignes ne portent ni place ni titre.
func (s *MatchHistoryService) WithFinalScoreboards(repo port.FinalScoreboardRepository, xuid string) *MatchHistoryService {
	s.finalScoreboards = repo
	s.finalScoreboardsXUID = xuid
	return s
}

// attachPlacements pose la place, la taille du lobby et le titre de fin de match sur les lignes de la
// page. Une lecture en échec est journalisée et ne pose rien : la page reste servie.
func (s *MatchHistoryService) attachPlacements(ctx context.Context, items []domain.MatchHistoryRow) {
	if s.finalScoreboards == nil || s.finalScoreboardsXUID == "" || len(items) == 0 {
		return
	}
	ids := make([]string, len(items))
	for i := range items {
		ids[i] = items[i].MatchID
	}
	stop := timing.FromContext(ctx).Section("match_history_placements")
	boards, err := s.finalScoreboards.LoadFinalScoreboards(ctx, ids)
	stop()
	if err != nil {
		slog.WarnContext(ctx, "match_history: tableaux finaux illisibles, colonne de place omise",
			"titleSlug", s.titleSlug, "matches", len(ids), "err", err)
		return
	}
	for i := range items {
		if fs, ok := boards[items[i].MatchID]; ok {
			items[i].MatchPlacementFields = placementOf(fs, s.finalScoreboardsXUID)
		}
	}
}

// placementOf rend la place du joueur `xuid` au tableau final `fs`, la taille du lobby et son titre de
// fin de match. Joueur absent du tableau : rien.
func placementOf(fs port.FinalScoreboard, xuid string) domain.MatchPlacementFields {
	var out domain.MatchPlacementFields
	found := false
	for i := range fs.Rows {
		if fs.Rows[i].XUID == xuid {
			found = true
			out.LobbyRank = fs.Rows[i].RankInTeam
			break
		}
	}
	if !found {
		return out
	}
	if fs.LobbySize > 0 {
		n := fs.LobbySize
		out.LobbySize = &n
	}
	switch ext := analysis.ComputeMVPLVP(fs.Rows); xuid {
	case ext.MVPXUID:
		out.FinalRole = domain.FinalRoleMVP
	case ext.LVPXUID:
		out.FinalRole = domain.FinalRoleLVP
	}
	return out
}
