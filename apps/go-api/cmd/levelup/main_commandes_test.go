package main

import (
	"regexp"
	"strings"
	"testing"
)

// TestUsageDecritChaqueCommande tient la table des sous-commandes et l'aide d'accord :
// toute commande exécutable est décrite dans l'aide, toute commande décrite existe.
func TestUsageDecritChaqueCommande(t *testing.T) {
	table := commandes()
	_, section, ok := strings.Cut(usageText, "Commandes:\n")
	if !ok {
		t.Fatal("section « Commandes: » absente de l'aide")
	}
	section, _, _ = strings.Cut(section, "Options globales:")
	decrites := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^  ([a-z0-9][a-z0-9-]*)(?:\s|$)`).FindAllStringSubmatch(section, -1) {
		decrites[m[1]] = true
	}
	for nom := range table {
		if !decrites[nom] {
			t.Errorf("commande %q exécutable mais absente de l'aide", nom)
		}
	}
	for nom := range decrites {
		if table[nom] == nil {
			t.Errorf("commande %q décrite dans l'aide mais absente de la table", nom)
		}
	}
	if len(table) < 60 {
		t.Errorf("table des commandes : %d entrées, au moins 60 attendues", len(table))
	}
}
