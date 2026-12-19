package service

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// La taille du lobby de la page Sessions est celle de l'Explorateur : le nombre de lignes du tableau
// final du match, partants compris. Un match à 4 lignes dont un joueur est parti avant la fin vaut 4
// (l'ancienne définition, les présents à la fin, rendait 3).
func tableauAvecPartant() port.FinalScoreboard {
	return port.FinalScoreboard{LobbySize: 4, Rows: []domain.ScoreboardRaw{
		ligneFinale(placementMe, 1, 20, 2, 3000),
		ligneFinale("B", 2, 10, 8, 1500),
		ligneFinale("bid(1)", 3, 4, 9, 600),
		ligneFinale("partant", 4, 1, 15, 200),
	}}
}

func TestAttachLobbySizes_LaTailleDuTableauFinalPartantsCompris(t *testing.T) {
	fake := &finalScoreboardFake{out: map[string]port.FinalScoreboard{"m1": tableauAvecPartant()}}
	svc := NewSessionPageService(nil).WithFinalScoreboards(fake)
	courant := []domain.SessionDetailMatchRow{{MatchID: "m1"}, {MatchID: "sans-tableau"}}
	compare := []domain.SessionDetailMatchRow{{MatchID: "m1"}}

	svc.attachLobbySizes(context.Background(), courant, compare)

	if courant[0].LobbySize == nil || *courant[0].LobbySize != 4 || compare[0].LobbySize == nil || *compare[0].LobbySize != 4 {
		t.Fatalf("tailles %v et %v, attendu 4 (lignes du tableau, partant compris)", courant[0].LobbySize, compare[0].LobbySize)
	}
	if courant[1].LobbySize != nil {
		t.Fatalf("match sans tableau : taille %d, attendu aucune", *courant[1].LobbySize)
	}
	if fake.nbLectures != 1 {
		t.Fatalf("%d lectures, attendu une seule pour les deux tableaux de la page", fake.nbLectures)
	}
}

func TestAttachLobbySizes_MemeTailleQueLExplorateur(t *testing.T) {
	fs := tableauAvecPartant()
	fake := &finalScoreboardFake{out: map[string]port.FinalScoreboard{"m1": fs}}
	rows := []domain.SessionDetailMatchRow{{MatchID: "m1"}}
	NewSessionPageService(nil).WithFinalScoreboards(fake).attachLobbySizes(context.Background(), rows)

	explorateur := placementOf(fs, placementMe).LobbySize
	if rows[0].LobbySize == nil || explorateur == nil || *rows[0].LobbySize != *explorateur {
		t.Fatalf("Sessions %v, Explorateur %v : une seule taille attendue", rows[0].LobbySize, explorateur)
	}
}

func TestAttachLobbySizes_SansLecteurOuEnEchecLaPageResteServie(t *testing.T) {
	rows := []domain.SessionDetailMatchRow{{MatchID: "m1"}}
	NewSessionPageService(nil).attachLobbySizes(context.Background(), rows)
	if rows[0].LobbySize != nil {
		t.Fatalf("sans lecteur : taille %d, attendu aucune", *rows[0].LobbySize)
	}
	fake := &finalScoreboardFake{err: errors.New("base illisible")}
	NewSessionPageService(nil).WithFinalScoreboards(fake).attachLobbySizes(context.Background(), rows)
	if rows[0].LobbySize != nil {
		t.Fatalf("lecture en échec : taille %d, attendu aucune", *rows[0].LobbySize)
	}
}
