package main

import (
	"strings"
	"testing"
	"time"

	"levelup/go-api/internal/sync/kickoff"
)

// Le payload d'un match donne la durée, l'heure de fin et le temps de jeu de chaque joueur, par les extracteurs
// de la synchronisation.
func TestRereadFromPayload_LitDureeFinEtTempsDeJeu(t *testing.T) {
	payload := map[string]any{
		"MatchId": "5da6fd30-f29e-4713-93a6-73d69d87626e",
		"MatchInfo": map[string]any{
			"StartTime": "2026-11-18T12:00:00.000Z",
			"EndTime":   "2026-11-18T12:11:47.000Z",
			"Duration":  "PT11M17.4S",
		},
		"Players": []any{
			map[string]any{
				"PlayerId":          "xuid(2533274800000001)",
				"ParticipationInfo": map[string]any{"TimePlayed": "PT11M2S"},
			},
			map[string]any{"PlayerId": "xuid(2533274800000002)"}, // sans temps de jeu : absent du résultat
		},
	}
	r, err := rereadFromPayload(payload)
	if err != nil {
		t.Fatalf("rereadFromPayload: %v", err)
	}
	if r.DurationSeconds == nil || *r.DurationSeconds != 677 {
		t.Fatalf("durée = %v, attendu 677", r.DurationSeconds)
	}
	if r.EndTime == nil || !r.EndTime.Equal(time.Date(2026, 11, 18, 12, 11, 47, 0, time.UTC)) {
		t.Fatalf("fin = %v", r.EndTime)
	}
	if len(r.TimePlayed) != 1 || r.TimePlayed["2533274800000001"] != 662 {
		t.Fatalf("temps de jeu = %v, attendu un joueur à 662", r.TimePlayed)
	}
}

// Un payload sans identifiant de match ne se lit pas.
func TestRereadFromPayload_PayloadIllisible(t *testing.T) {
	if _, err := rereadFromPayload(map[string]any{}); err == nil {
		t.Fatal("payload vide accepté")
	}
}

// La synthèse range la suite à jouer (Mainmise) pour les matchs écrits, et rien en simulation.
func TestSyntheseDurations_DonneLaSuite(t *testing.T) {
	d := 700
	rep := kickoff.RepairReport{Written: 1, Lines: []kickoff.RepairLine{
		{Suspect: kickoff.Suspect{MatchID: "m-ecrit", DurationSeconds: 60}, Issue: kickoff.IssueWritten, DurationAfter: &d, PlayersChanged: 8},
		{Suspect: kickoff.Suspect{MatchID: "m-refuse", DurationSeconds: 60}, Issue: kickoff.IssueIncoherent},
	}}
	out := syntheseDurations(rep, durationsOptions{titleSlug: "halo_infinite"}, time.Second)
	if !strings.Contains(out, "backfill-lead-share --force --match m-ecrit") || strings.Contains(out, "m-refuse,") {
		t.Fatalf("synthèse = %s", out)
	}
	// La fenêtre d'engagement d'un match réparé a changé avec sa durée : le recalcul forcé fait partie de la suite.
	if !strings.Contains(out, "levelup backfill --all --engagement-scores --force") {
		t.Fatalf("la suite ne donne pas le recalcul des scores d'engagement : %s", out)
	}
	sim := syntheseDurations(rep, durationsOptions{titleSlug: "halo_infinite", dryRun: true}, time.Second)
	if strings.Contains(sim, "backfill-lead-share") || strings.Contains(sim, "--engagement-scores") {
		t.Fatalf("la simulation ne propose pas de suite : %s", sim)
	}
}
