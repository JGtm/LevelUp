package main

import (
	"fmt"
	"strings"
	"testing"

	"levelup/go-api/internal/config"
)

// TestRunReplayEvents_GamertagObligatoire : sans --gamertag (ou avec un gamertag blanc), la
// commande refuse avant d'ouvrir la moindre base.
func TestRunReplayEvents_GamertagObligatoire(t *testing.T) {
	for _, args := range [][]string{nil, {"--gamertag", "   "}} {
		err := runReplayEvents(&config.AppConfig{}, args)
		if err == nil || !strings.Contains(err.Error(), "--gamertag obligatoire") {
			t.Errorf("args %v : refus attendu, got %v", args, err)
		}
	}
}

// TestPrintBrokenMatches : l'aperçu du dry-run liste 20 matchs au plus et chiffre le reste.
func TestPrintBrokenMatches(t *testing.T) {
	ids := make([]string, 25)
	for i := range ids {
		ids[i] = fmt.Sprintf("m%02d", i)
	}
	out := sortieDe(t, func() { printBrokenMatches(ids) })
	if !strings.Contains(out, "dry-run, liste seulement") || !strings.Contains(out, "m19") ||
		strings.Contains(out, "m20") || !strings.Contains(out, "(+ 5 autres)") {
		t.Errorf("aperçu inattendu :\n%s", out)
	}
	if out := sortieDe(t, func() { printBrokenMatches(ids[:3]) }); strings.Contains(out, "autres") {
		t.Errorf("pas de reste attendu :\n%s", out)
	}
}
