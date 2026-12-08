package main

import (
	"strings"
	"testing"

	"levelup/go-api/internal/config"
)

// TestRunBackfill_ValidationDesOptions fige les refus de `levelup backfill` qui précèdent tout
// accès aux bases : combinaisons d'options invalides, aucune passe choisie, --dry-run hors
// --shared-csr.
func TestRunBackfill_ValidationDesOptions(t *testing.T) {
	cas := []struct {
		nom  string
		args []string
		avec string
	}{
		{"gamertag et all", []string{"--gamertag", "X", "--all", "--lusr"}, "mutuellement exclusifs"},
		{"ni gamertag ni all", []string{"--lusr"}, "--gamertag est obligatoire"},
		{"gamertag blanc", []string{"--gamertag", "  ", "--lusr"}, "--gamertag est obligatoire"},
		{"aucune passe", []string{"--all"}, "aucun backfill selectionne"},
		{"dry-run sans shared-csr", []string{"--all", "--lusr", "--dry-run"}, "--dry-run n'est supporté qu'avec --shared-csr"},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			err := runBackfill(&config.AppConfig{}, c.args)
			if err == nil || !strings.Contains(err.Error(), c.avec) {
				t.Errorf("erreur attendue contenant %q, got %v", c.avec, err)
			}
		})
	}
}
