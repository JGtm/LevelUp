package service

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

const placementMe = "2533274000000001"

type finalScoreboardFake struct {
	out        map[string]port.FinalScoreboard
	err        error
	vus        []string
	nbLectures int
}

func (f *finalScoreboardFake) LoadFinalScoreboards(_ context.Context, ids []string) (map[string]port.FinalScoreboard, error) {
	f.nbLectures++
	f.vus = append(f.vus, ids...)
	return f.out, f.err
}

func ligneFinale(xuid string, rank, kills, deaths int, score float64) domain.ScoreboardRaw {
	return domain.ScoreboardRaw{XUID: xuid, RankInTeam: intPtr(rank), Kills: kills, Deaths: deaths, PersonalScore: &score}
}

// tableauFinal : le joueur de la page premier (MVP), B deuxième, C dernier (LVP).
func tableauFinal(meRank int) port.FinalScoreboard {
	return port.FinalScoreboard{LobbySize: 8, Rows: []domain.ScoreboardRaw{
		ligneFinale(placementMe, meRank, 20, 2, 3000),
		ligneFinale("B", 2, 10, 8, 1500),
		ligneFinale("C", 3, 1, 15, 200),
	}}
}

func TestPlacementOf_PlaceTailleEtTitre(t *testing.T) {
	got := placementOf(tableauFinal(1), placementMe)
	if got.LobbyRank == nil || *got.LobbyRank != 1 || got.LobbySize == nil || *got.LobbySize != 8 || got.FinalRole != domain.FinalRoleMVP {
		t.Fatalf("placement %+v, attendu 1/8 MVP", got)
	}
	if got := placementOf(tableauFinal(1), "C"); got.FinalRole != domain.FinalRoleLVP {
		t.Fatalf("C : %+v, attendu LVP", got)
	}
	if got := placementOf(tableauFinal(1), "B"); got.FinalRole != "" || *got.LobbyRank != 2 {
		t.Fatalf("B : %+v, attendu 2e sans titre", got)
	}
}

func TestPlacementOf_Absences(t *testing.T) {
	if got := placementOf(tableauFinal(1), "inconnu"); got != (domain.MatchPlacementFields{}) {
		t.Fatalf("joueur absent du tableau : %+v, attendu rien", got)
	}
	fs := tableauFinal(1)
	fs.LobbySize = 0
	fs.Rows[0].RankInTeam = nil
	got := placementOf(fs, placementMe)
	if got.LobbyRank != nil || got.LobbySize != nil || got.FinalRole != domain.FinalRoleMVP {
		t.Fatalf("rang et taille non mesurés : %+v, attendu le titre seul", got)
	}
}

func TestAttachPlacements_UneLectureBorneeParLaPage(t *testing.T) {
	f := &finalScoreboardFake{out: map[string]port.FinalScoreboard{"p1": tableauFinal(1)}}
	s := (&MatchHistoryService{}).WithFinalScoreboards(f, placementMe)
	items := []domain.MatchHistoryRow{{MatchID: "p1"}, {MatchID: "p2"}}
	s.attachPlacements(context.Background(), items)
	if f.nbLectures != 1 || len(f.vus) != 2 {
		t.Fatalf("une lecture des seuls matchs de la page attendue : %d, %v", f.nbLectures, f.vus)
	}
	if items[0].FinalRole != domain.FinalRoleMVP || *items[0].LobbyRank != 1 {
		t.Fatalf("p1 : %+v", items[0].MatchPlacementFields)
	}
	if items[1].MatchPlacementFields != (domain.MatchPlacementFields{}) {
		t.Fatalf("p2 sans tableau : %+v, attendu rien", items[1].MatchPlacementFields)
	}
}

func TestAttachPlacements_Degradations(t *testing.T) {
	for nom, s := range map[string]*MatchHistoryService{
		"non câblé":        {},
		"lecture en échec": (&MatchHistoryService{}).WithFinalScoreboards(&finalScoreboardFake{err: errors.New("boom")}, placementMe),
		"sans xuid":        (&MatchHistoryService{}).WithFinalScoreboards(&finalScoreboardFake{}, ""),
	} {
		t.Run(nom, func(t *testing.T) {
			items := []domain.MatchHistoryRow{{MatchID: "p1"}}
			s.attachPlacements(context.Background(), items)
			if items[0].MatchPlacementFields != (domain.MatchPlacementFields{}) {
				t.Fatalf("rien attendu : %+v", items[0].MatchPlacementFields)
			}
		})
	}
	f := &finalScoreboardFake{}
	(&MatchHistoryService{}).WithFinalScoreboards(f, placementMe).attachPlacements(context.Background(), nil)
	if f.nbLectures != 0 {
		t.Fatal("page vide : aucune lecture attendue")
	}
}
