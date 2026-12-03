package service

// session_page_match_duration_test.go — DURÉE DE JEU DES LIGNES DE MATCH de la page Sessions : la même que l'en-tête du
// match (durée du registre moins le coup d'envoi, timeline.ForMatch), distincte du temps joué que lisent les cadences.

import (
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games/canonical"
)

func ligneDuree(id string, dureeS int, t0Ms *int64) canonical.PlayerMatchRow {
	return canonical.PlayerMatchRow{Summary: canonical.MatchSummary{MatchID: id, DurationSeconds: &dureeS, T0Ms: t0Ms}}
}

func TestAppliquerDureeDeJeu(t *testing.T) {
	t0 := int64(33_093)
	tempsJoue := 445
	resp := domain.SessionPageResponse{
		Matches: []domain.SessionDetailMatchRow{
			{MatchID: "m1", DurationSeconds: &tempsJoue},
			{MatchID: "sans-t0"},
			{MatchID: "inconnu"},
		},
		CompareMatches: []domain.SessionDetailMatchRow{{MatchID: "m3"}},
	}
	canon := []canonical.PlayerMatchRow{
		ligneDuree("m1", 497, &t0),      // 497 s - 33,093 s = 463,9 s -> 463 (tronqué comme l'en-tête)
		ligneDuree("sans-t0", 500, nil), // coup d'envoi inconnu : la durée de jeu vaut la durée du match
		ligneDuree("m3", 300, &t0),
	}
	appliquerDureeDeJeu(&resp, canon)

	want := func(row domain.SessionDetailMatchRow, secs int) {
		t.Helper()
		if row.GameplayDurationSeconds == nil || *row.GameplayDurationSeconds != secs {
			t.Errorf("%s : durée de jeu = %v, attendu %d", row.MatchID, row.GameplayDurationSeconds, secs)
		}
	}
	want(resp.Matches[0], 463)
	want(resp.Matches[1], 500)
	want(resp.CompareMatches[0], 266)
	if resp.Matches[2].GameplayDurationSeconds != nil {
		t.Errorf("match sans ligne canonique : durée de jeu = %d, attendu rien d'inventé", *resp.Matches[2].GameplayDurationSeconds)
	}
	// Le temps joué (dénominateur des cadences) ne bouge pas.
	if resp.Matches[0].DurationSeconds == nil || *resp.Matches[0].DurationSeconds != 445 {
		t.Errorf("le temps joué doit rester 445, obtenu %v", resp.Matches[0].DurationSeconds)
	}
}
