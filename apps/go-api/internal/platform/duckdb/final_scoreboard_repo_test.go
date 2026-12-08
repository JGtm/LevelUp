package duckdb

// final_scoreboard_repo_test.go — LES TABLEAUX FINAUX D'UNE PAGE SE LISENT EN UNE REQUÊTE, et chaque
// tableau porte les mêmes lignes que celui de la page du match (Q12, fantômes écartés), réduites aux
// colonnes du badge.

import (
	"context"
	"reflect"
	"testing"

	"levelup/go-api/internal/domain"
)

func poserParticipantFinal(t *testing.T, pdb *PlayerDB, match, xuid string, rank, kills int, present bool) {
	t.Helper()
	tacExec(t, pdb, `INSERT INTO match_participants
		(match_id, xuid, team_id, rank, outcome, kills, deaths, assists, personal_score, present_at_completion)
		VALUES (?, ?, 0, ?, 2, ?, 3, 1, ?, ?)`, match, xuid, rank, kills, float64(kills*100), present)
}

func TestFinalScoreboards_UneRequeteEgaleAuTableauDuMatch(t *testing.T) {
	b := newBaseNotee(t)
	ctx := context.Background()
	poserParticipantFinal(t, b.pdb, "f1", "A", 1, 12, true)
	poserParticipantFinal(t, b.pdb, "f1", "B", 2, 5, true)
	poserParticipantFinal(t, b.pdb, "f1", "bid(1)", 3, 2, true)
	poserParticipantFinal(t, b.pdb, "f1", "C", 4, 1, true)
	// Fantôme présent à la fin : absent du tableau, donc absent de la taille du lobby.
	tacExec(t, b.pdb, `INSERT INTO match_participants
		(match_id, xuid, team_id, kills, deaths, assists, personal_score, present_at_completion)
		VALUES ('f1', 'G', 1, 0, 0, 0, 0, true)`)
	tacExec(t, b.pdb, `INSERT INTO medals_earned (match_id, xuid, medal_name_id, count) VALUES ('f1', 'A', 1512363953, 2)`)
	poserParticipantFinal(t, b.pdb, "f2", "A", 2, 4, true)
	poserParticipantFinal(t, b.pdb, "f3", "A", 1, 9, true) // hors de la page

	repo := NewFinalScoreboardRepo(b.pdb)
	b.carnet.vider()
	got, err := repo.LoadFinalScoreboards(ctx, []string{"f1", "f2", "absent"})
	if err != nil {
		t.Fatalf("LoadFinalScoreboards: %v", err)
	}
	if n := len(b.carnet.vider()); n != 1 {
		t.Fatalf("%d requêtes, attendu une seule", n)
	}
	if len(got) != 2 {
		t.Fatalf("matchs rendus %v, attendu f1 et f2", got)
	}
	if got["f1"].LobbySize != len(got["f1"].Rows) || got["f2"].LobbySize != 1 {
		t.Fatalf("tailles de lobby %d et %d, attendu le nombre de lignes du tableau (%d, sans le fantôme) et 1",
			got["f1"].LobbySize, got["f2"].LobbySize, len(got["f1"].Rows))
	}

	seul, err := LireTableauFinal(ctx, b.brute, "halo_infinite", "f1")
	if err != nil {
		t.Fatalf("LireTableauFinal: %v", err)
	}
	if len(got["f1"].Rows) != len(seul) {
		t.Fatalf("%d lignes, attendu %d (celles de la page du match)", len(got["f1"].Rows), len(seul))
	}
	for i := range seul {
		// Seules les colonnes du badge sont lues : le reste de la ligne est vide.
		reduit := domain.ScoreboardRaw{XUID: seul[i].XUID, RankInTeam: seul[i].RankInTeam,
			Kills: seul[i].Kills, Deaths: seul[i].Deaths, Assists: seul[i].Assists, KDA: seul[i].KDA,
			Accuracy: seul[i].Accuracy, PersonalScore: seul[i].PersonalScore, DamageDealt: seul[i].DamageDealt,
			DamageTaken: seul[i].DamageTaken, HeadshotKills: seul[i].HeadshotKills,
			MaxKillingSpree: seul[i].MaxKillingSpree, AssassinationKills: seul[i].AssassinationKills,
			GroundPoundKills: seul[i].GroundPoundKills, ShoulderBashKills: seul[i].ShoulderBashKills,
			PerfectKills: seul[i].PerfectKills}
		if !reflect.DeepEqual(got["f1"].Rows[i], reduit) {
			t.Fatalf("ligne %d du lot différente de la page du match :\n%+v\n%+v", i, got["f1"].Rows[i], reduit)
		}
	}
	if len(seul) != 4 || seul[0].PerfectKills != 2 {
		t.Fatalf("tableau %+v : 4 lignes sans le fantôme, deux frags parfaits pour A attendus", seul)
	}
}

func TestFinalScoreboards_ListeVideSansRequete(t *testing.T) {
	b := newBaseNotee(t)
	got, err := NewFinalScoreboardRepo(b.pdb).LoadFinalScoreboards(context.Background(), nil)
	if err != nil || len(got) != 0 || len(b.carnet.vider()) != 0 {
		t.Fatalf("liste vide : %v, %v, attendu carte vide sans requête", got, err)
	}
}

// Un joueur parti avant la fin garde sa ligne au tableau final : la taille du lobby (celle de
// l'Explorateur, reprise par la page Sessions) compte les présents ET les partants, bots compris. Avant
// l'unification, la page Sessions comptait les seuls présents à la fin : 3 ici, contre 5 lignes.
func TestFinalScoreboards_LaTailleDuLobbyCompteLesPartants(t *testing.T) {
	b := newBaseNotee(t)
	poserParticipantFinal(t, b.pdb, "p1", "A", 1, 12, true)
	poserParticipantFinal(t, b.pdb, "p1", "B", 2, 5, true)
	poserParticipantFinal(t, b.pdb, "p1", "bid(1)", 3, 2, true)
	poserParticipantFinal(t, b.pdb, "p1", "partant", 4, 3, false)
	poserParticipantFinal(t, b.pdb, "p1", "partante", 5, 1, false)

	got, err := NewFinalScoreboardRepo(b.pdb).LoadFinalScoreboards(context.Background(), []string{"p1"})
	if err != nil {
		t.Fatalf("LoadFinalScoreboards: %v", err)
	}
	if n := got["p1"].LobbySize; n != 5 || len(got["p1"].Rows) != 5 {
		t.Fatalf("taille %d pour %d lignes, attendu 5 (3 présents + 2 partants, bot compris)", n, len(got["p1"].Rows))
	}
}
