package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/service/highlights/calibrage"
)

const (
	calMatch = "0edb8512-1111-4222-8333-444455556666"
	calXUID  = "2533274800000001"
	calMom   = "aabbccdd00112233"
)

func calOptions(t *testing.T, dryRun bool) calibrateOptions {
	t.Helper()
	dir := t.TempDir()
	truth := filepath.Join(dir, "verite_terrain.json")
	if err := os.WriteFile(truth, []byte("{\n \"note\": \"n\",\n \"votes\": []\n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return calibrateOptions{dryRun: dryRun, truthPath: truth, tablePath: filepath.Join(dir, "data", "correspondance.json")}
}

func calReader(context.Context) ([]domain.MomentVote, error) {
	return []domain.MomentVote{{VoterSlug: "x", MatchID: calMatch, MomentID: calMom, XUID: calXUID, Vote: domain.MomentVoteNul,
		HasWindow: true, WindowStartMs: 0, WindowEndMs: 0}}, nil
}

func calOffset(string) (int64, error) { return 1_000, nil }

func TestVerserRejets_SimulationNEcritRien(t *testing.T) {
	o := calOptions(t, true)
	before, _ := os.ReadFile(o.truthPath)
	var out bytes.Buffer
	if err := verserRejets(context.Background(), o, calReader, calOffset, &out); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(o.truthPath)
	if !bytes.Equal(before, after) {
		t.Error("la simulation ne doit pas toucher à la vérité terrain")
	}
	if _, err := os.Stat(o.tablePath); err == nil {
		t.Error("la simulation ne doit pas écrire la table de correspondance")
	}
	if !strings.Contains(out.String(), "SIMULATION") || !strings.Contains(out.String(), "1 negatif") {
		t.Errorf("sortie : %s", out.String())
	}
}

func TestVerserRejets_ApplicationEstIdempotenteEtSansIdentifiantReel(t *testing.T) {
	o := calOptions(t, false)
	var out bytes.Buffer
	for i := 0; i < 2; i++ {
		out.Reset()
		if err := verserRejets(context.Background(), o, calReader, calOffset, &out); err != nil {
			t.Fatal(err)
		}
		for _, real := range []string{calMatch, calMatch[:8], calXUID, calMom} {
			if strings.Contains(out.String(), real) {
				t.Errorf("la sortie de la commande porte l'identifiant réel %q", real)
			}
		}
	}
	if !strings.Contains(out.String(), "deja verses : 1") {
		t.Errorf("la seconde exécution ne verse rien de plus : %s", out.String())
	}
	truth, _ := os.ReadFile(o.truthPath)
	if strings.Count(string(truth), `"cle"`) != 1 || strings.Contains(string(truth), calXUID) || strings.Contains(string(truth), calMom) {
		t.Errorf("vérité terrain : %s", truth)
	}
	tb, err := calibrage.LoadTable(o.tablePath)
	if err != nil || tb.Matchs["M01"] != calMatch || tb.Joueurs["J01"] != calXUID {
		t.Errorf("table locale : %+v, %v", tb, err)
	}
}

func TestVerserRejets_ReprendLeFichierDesIdentifiantsDesTests(t *testing.T) {
	o := calOptions(t, false)
	o.idsLocauxPath = filepath.Join(t.TempDir(), "ids.local.json")
	if err := os.WriteFile(o.idsLocauxPath, []byte(`{"M05":"7a7a7a7a-1111-4222-8333-444455556666"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := verserRejets(context.Background(), o, calReader, calOffset, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	tb, _ := calibrage.LoadTable(o.tablePath)
	if tb.Matchs["M05"] == "" || tb.Matchs["M06"] != calMatch {
		t.Errorf("le nouveau match suit le plus grand numéro déjà connu : %+v", tb.Matchs)
	}
}
