package service

// match_history_duree_test.go — la colonne « Durée » de l'Explorateur est la durée de JEU du match (celle de
// l'en-tête de la page du match), jamais le temps joué par le joueur : un joueur arrivé après le coup d'envoi
// aurait sinon une durée plus courte que le match pour le même match.

import (
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
)

func TestEnrichRow_DureeEstLaDureeDeJeuDuMatch(t *testing.T) {
	tempsJoue, dureeDeJeu := 445, 464
	raw := domain.MatchHistoryRawRow{MatchID: "m1", TimePlayedSeconds: &tempsJoue, GameplaySeconds: &dureeDeJeu}
	got := enrichRow(raw, nil, rowFormatters{}, i18n.Default)
	if got.DurationSeconds == nil || *got.DurationSeconds != 464 {
		t.Fatalf("DurationSeconds = %v, attendu 464 (durée de jeu), pas le temps joué 445", got.DurationSeconds)
	}
}

func TestEnrichRow_SansDureeDeJeuLaDureeResteAbsente(t *testing.T) {
	tempsJoue := 445
	got := enrichRow(domain.MatchHistoryRawRow{MatchID: "m1", TimePlayedSeconds: &tempsJoue}, nil, rowFormatters{}, i18n.Default)
	if got.DurationSeconds != nil {
		t.Fatalf("DurationSeconds = %d, attendu nil : on n'invente pas une durée de match depuis le temps joué", *got.DurationSeconds)
	}
}
