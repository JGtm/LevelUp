package service

// synthesis_service_usage.go — LES BLOCS ANNEXES DE LA SYNTHÈSE chargés par un
// repo OPTIONNEL, gaté par capability et best-effort : les KPI d'objectifs.

//
// Fichier thématique au sens de l'en-tête de synthesis_service.go : ce dernier
// tient le seuil des 500 lignes du dépôt, les responsabilités qui s'y ajoutent
// vivent à côté. Même patron que synthesis_weapon_range.go.

import (
	"context"
	"log/slog"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games/canonical"
	"levelup/go-api/internal/observability/timing"
)

// synthesisMatchIDs — les identifiants d'un scope canonical, dans l'ordre. Helper
// unique du fichier Synthèse : la boucle existait en trois exemplaires, plafond
// de la règle CLAUDE.md n°6 — un quatrième l'aurait franchi.
func synthesisMatchIDs(rows []canonical.PlayerMatchRow) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Summary.MatchID)
	}
	return out
}

// loadObjectiveStats agrège (SUM) les stats objectifs du joueur sur le scope filtré.
// Best-effort : nil si repo non câblé (capability absente), joueur inconnu, scope vide,
// erreur SQL, ou aucun match à objectif dans le scope (bloc omis de la réponse).
func (s *SynthesisService) loadObjectiveStats(
	ctx context.Context, filteredCanon []canonical.PlayerMatchRow,
) *domain.ObjectiveAggregate {
	defer timing.FromContext(ctx).Section("objective_stats")()
	if s.objectiveStatsRepo == nil || s.playerXUID == "" || len(filteredCanon) == 0 {
		return nil
	}
	matchIDs := synthesisMatchIDs(filteredCanon)
	byXUID, err := s.objectiveStatsRepo.LoadAggregatedByXUID(ctx, matchIDs, []string{s.playerXUID})
	if err != nil {
		slog.WarnContext(ctx, "synthesis: objective stats query failed (best-effort)",
			"player_xuid", s.playerXUID, "match_count", len(matchIDs), "err", err)
		return nil
	}
	agg := byXUID[s.playerXUID]
	if agg == nil {
		return nil
	}
	// La Synthèse ne lit que les actions et les durées : les six totaux d'élimination n'y sont pas servis (un
	// champ servi a un lecteur). Un cumul qui n'en portait que ces totaux n'a plus rien à dire : bloc omis.
	slim := agg.WithoutKillTotals()
	if slim.IsEmpty() {
		return nil
	}
	return &slim
}
