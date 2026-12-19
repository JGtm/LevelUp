// Package service — session_page_match_duration.go : DURÉE DE JEU DES LIGNES DE MATCH de la page Sessions — la colonne
// « Durée » du tableau la lit, comme celle de l'Explorateur et l'en-tête de la page du match.
package service

import (
	"levelup/go-api/internal/analysis/timeline"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games/canonical"
)

// appliquerDureeDeJeu pose `gameplay_duration_seconds` sur les lignes de la session affichée et de la session
// comparée : la durée du match moins son coup d'envoi (timeline.ForMatch, la règle unique de l'en-tête du match).
// `duration_seconds` garde le temps joué du joueur, que lisent les cadences. Un match sans ligne canonique ou sans
// durée reste sans valeur.
func appliquerDureeDeJeu(resp *domain.SessionPageResponse, canon []canonical.PlayerMatchRow) {
	durees := timeline.GameplayDurationsMS(timeline.BuildTimelinesFromPlayerMatches(canon))
	for _, rows := range [][]domain.SessionDetailMatchRow{resp.Matches, resp.CompareMatches} {
		for i := range rows {
			ms, ok := durees[rows[i].MatchID]
			if !ok {
				continue
			}
			secs := int(ms / 1000)
			rows[i].GameplayDurationSeconds = &secs
		}
	}
}
