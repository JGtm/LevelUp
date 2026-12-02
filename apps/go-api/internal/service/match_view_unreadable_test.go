package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"levelup/go-api/internal/domain"
)

// Les quatre sources principales (tableau des scores, événements, stats du joueur, médailles)
// en échec : GetMatchView rend une erreur qui enveloppe la cause (errors.Is), jamais une vue
// vide sous un bandeau « une partie du match ».
func TestMatchView_QuatreSourcesEnEchec_ErreurQuiEnveloppeLaCause(t *testing.T) {
	baseOccupee := errors.New("base occupée")
	repo := repoVueComplete()
	repo.statsErr = fmt.Errorf("stats: %w", baseOccupee)
	repo.boardErr = fmt.Errorf("scores: %w", baseOccupee)
	repo.eventsErr = fmt.Errorf("événements: %w", baseOccupee)
	repo.medalsErr = fmt.Errorf("médailles: %w", baseOccupee)

	resp, err := NewMatchViewService(repo, "xuid1").GetMatchView(context.Background(), "m1")
	if err == nil {
		t.Fatalf("une erreur est attendue, vue rendue avec raisons %v", resp.PartialReasons)
	}
	if !errors.Is(err, baseOccupee) {
		t.Errorf("l'erreur doit envelopper la cause (%%w) : %v", err)
	}
	if resp.Header.MatchID != "" || len(resp.PartialReasons) != 0 {
		t.Errorf("aucune vue ne doit accompagner l'erreur : %+v", resp.PartialReasons)
	}
}

// Une seule source qui répond (même à vide) suffit à servir la vue : trois sources en échec
// donnent un 200 partiel avec les trois raisons « indisponible ».
func TestMatchView_TroisSourcesEnEchec_VuePartielleAvecTroisRaisons(t *testing.T) {
	repo := repoVueComplete()
	repo.statsErr = errors.New("lecteur HS")
	repo.eventsErr = errors.New("lecteur HS")
	repo.medalsErr = errors.New("lecteur HS")

	resp, err := NewMatchViewService(repo, "xuid1").GetMatchView(context.Background(), "m1")
	if err != nil {
		t.Fatalf("la vue partielle doit être servie : %v", err)
	}
	want := []string{"player_stats_unavailable", "events_unavailable", "medals_unavailable"}
	for _, r := range want {
		if !slices.Contains(resp.PartialReasons, r) {
			t.Errorf("raison %q attendue, obtenu %v", r, resp.PartialReasons)
		}
	}
	if len(resp.TeamTab.Scoreboard) == 0 {
		t.Errorf("le tableau des scores, seule source lue, doit être servi")
	}
}

// Une source qui répond à vide n'est pas un échec : trois sources en échec et la quatrième
// vide servent la vue ; aucune panne et des sources vides aussi.
func TestMatchView_SourceVideNEstPasUnEchec(t *testing.T) {
	repo := repoVueComplete()
	repo.statsErr = errors.New("lecteur HS")
	repo.eventsErr = errors.New("lecteur HS")
	repo.medalsErr = errors.New("lecteur HS")
	repo.board = nil // la quatrième répond, mais vide

	if _, err := NewMatchViewService(repo, "xuid1").GetMatchView(context.Background(), "m1"); err != nil {
		t.Fatalf("une source qui répond à vide doit suffire : %v", err)
	}
}

// Aucune panne : la vue est complète, sans erreur ni raison.
func TestMatchView_AucuneSourceEnEchec_VueComplete(t *testing.T) {
	resp, err := NewMatchViewService(repoVueComplete(), "xuid1").GetMatchView(context.Background(), "m1")
	if err != nil || resp.IsPartial || len(resp.PartialReasons) != 0 {
		t.Fatalf("vue complète attendue : err=%v raisons=%v", err, resp.PartialReasons)
	}
}

// Les échecs d'une section secondaire (*domain.SectionDegradedError) ne sont pas ceux d'une
// source principale : ils ne font jamais une vue illisible.
func TestMatchView_SectionDegradeeNeFaitPasUneVueIllisible(t *testing.T) {
	repo := repoVueComplete()
	repo.boardErr = &domain.SectionDegradedError{Section: "scoreboard_objectives", Err: errors.New("Q12b HS")}
	repo.statsErr = errors.New("lecteur HS")
	repo.eventsErr = errors.New("lecteur HS")
	repo.medalsErr = errors.New("lecteur HS")
	if _, err := NewMatchViewService(repo, "xuid1").GetMatchView(context.Background(), "m1"); err != nil {
		t.Fatalf("le tableau des scores servi (section dégradée) doit suffire : %v", err)
	}
}
