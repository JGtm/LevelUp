// Package teammates — teammates_service_formes.go : LE BLOC « FORMES RETENUES »
// de l'onglet Synergies (artefact 2ec1b8eb, lot D2 du 2026-09-13).
//
// MÊME PÉRIMÈTRE ET MÊMES AMIS QUE LES AUTRES BLOCS D'USAGE (teammates_service_usage.go) :
// le périmètre D2 — la composition exacte ∩ les matchs filtrés (période, cascade,
// sessions), les matchs filtrés seuls sans coéquipier — et les coéquipiers
// SÉLECTIONNÉS comme escouade. Deux blocs de la même page qui
// répondraient sur deux scopes différents seraient deux vérités.
//
// L'IDENTITÉ D'AFFICHAGE D'UN MATCH (heure, mode, carte) vient de l'historique
// DÉJÀ construit par la page : la ré-interroger aurait fait deux libellés
// possibles du même match. Un match absent de l'historique garde son heure (le
// canonical la porte) et perd ses libellés — l'écran montre alors l'heure seule,
// jamais un « inconnu ».
package teammates

import (
	"context"

	"levelup/go-api/internal/analysis/squadformes"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/legacymatch"
	"levelup/go-api/internal/observability/timing"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service/squadagg"
)

// WithSquadFormes injecte les deux sources du bloc et la source des catalogues du titre (ceux
// que lit l'Emprise se lisent à la requête). Câblé gated par les mêmes
// capabilities que les blocs qu'il prolonge (film.usage_summary pour l'usage,
// les stats d'objectif pour les colonnes) ; nil ⇒ bloc servi avec Available=false
// et raison machine, ou sans ses cartes d'objectif.
func (s *TeammatesService) WithSquadFormes(
	usage port.SessionUsageRepository, objectives port.SquadFormesObjectiveRepository, labels port.ReplayLabelSource,
) *TeammatesService {
	s.formesUsageRepo = usage
	s.formesObjectiveRepo = objectives
	s.labels = labels
	return s
}

// loadSquadFormes publie le bloc sur le périmètre D2 de la page. lectures : les lectures
// communes du résumé d'usage, déjà faites (nil ⇒ le bloc les fait).
func (s *TeammatesService) loadSquadFormes(
	ctx context.Context, playerXUID string, filteredMatches []legacymatch.SynthesisMatchRow,
	p porteeUsage, lectures *squadagg.LecturesUsage,
) *domain.SquadFormesBlock {
	defer timing.FromContext(ctx).Section("squad_formes")()
	return squadagg.BuildSquadFormesBlock(ctx, squadagg.SquadFormesQuery{
		Repo:            s.formesUsageRepo,
		Lectures:        lectures,
		Objectives:      s.formesObjectiveRepo,
		PlayerXUID:      playerXUID,
		MainGamertag:    s.gamertag,
		Metas:           formesMatchMetas(filteredMatches, p.history, s.modesEcartes(p.pairNames)),
		SelectedMembers: p.membres,
		// Un membre inscrit sans avoir joué (teammates_matchs_sans_jeu.go) : ce match n'entre pas
		// dans ses éliminations liées à l'objectif.
		NotPlayed: func(matchID, xuid string) bool { return !s.sansJeu.aJoue(matchID, xuid) },
	})
}

// formesMatchMetas — le scope dans l'ordre de la page, chaque match nommé par
// l'historique quand celui-ci le porte, et marqué quand le titre écarte son mode des parts
// de rôle (ecarte, le MÊME prédicat et la MÊME source que l'historique d'objectif).
func formesMatchMetas(
	rows []legacymatch.SynthesisMatchRow, history []domain.SquadMatchHistoryRow,
	ecarte func(matchID, pairName string) bool,
) []squadformes.MatchMeta {
	byID := make(map[string]*domain.SquadMatchHistoryRow, len(history))
	for i := range history {
		byID[history[i].MatchID] = &history[i]
	}
	out := make([]squadformes.MatchMeta, 0, len(rows))
	for _, r := range rows {
		meta := squadformes.MatchMeta{
			MatchID:   r.MatchID,
			StartTime: r.StartTime.UTC().Format("2006-01-02T15:04:05Z"),
		}
		meta.ObjectiveExcluded = ecarte(r.MatchID, "")
		if h := byID[r.MatchID]; h != nil {
			meta.ModeLabel, meta.MapLabel = h.ModeUI, h.MapUI
			if h.StartTime != "" {
				meta.StartTime = h.StartTime
			}
		}
		out = append(out, meta)
	}
	return out
}
