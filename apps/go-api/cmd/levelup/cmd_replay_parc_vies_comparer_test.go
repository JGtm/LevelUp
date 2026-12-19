package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ecrireUnePasse dépose, dans une racine de passe, films.tsv (id, _, _, issue) et un fichier
// d'identités par film (slot, début, fin, équipe, identité).
func ecrireUnePasse(t *testing.T, issues map[string]string, identites map[string]string) string {
	t.Helper()
	racine := t.TempDir()
	if err := os.MkdirAll(filepath.Join(racine, "identites"), 0o755); err != nil {
		t.Fatal(err)
	}
	var films strings.Builder
	for id, issue := range issues {
		films.WriteString(id + "\tx\ty\t" + issue + "\n")
	}
	if err := os.WriteFile(filepath.Join(racine, "films.tsv"), []byte(films.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	for id, contenu := range identites {
		if err := os.WriteFile(filepath.Join(racine, "identites", id+".tsv"), []byte(contenu), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return racine
}

// TestComparerParcVies : le bilan chiffre les films comparés, nomme les vies gagnées ou
// perdues, signale le changement d'issue d'un film non comparable, et refuse une passe sans
// fichier d'identités.
func TestComparerParcVies(t *testing.T) {
	avant := ecrireUnePasse(t,
		map[string]string{"f1": "ok", "f2": "ok", "f3": "ok"},
		map[string]string{"f1": "1\t0\t10\t0\t\n", "f2": "1\t0\t10\t0\tAlice\n"})
	apres := ecrireUnePasse(t,
		map[string]string{"f1": "ok", "f2": "ok", "f3": "erreur"},
		map[string]string{"f1": "1\t0\t10\t0\tBob\n", "f2": "1\t0\t10\t0\t\n"})
	var w bytes.Buffer
	if err := comparerParcVies(&w, avant, apres); err != nil {
		t.Fatal(err)
	}
	out := w.String()
	for _, attendu := range []string{
		"films compares 2 ; sans identite 1 -> 1 ; nommees 1 ; perdues 1 ;",
		"f1\tnommee 1:0-10 -> \"Bob\" (equipe 0)",
		"f2\tPERDUE 1:0-10 \"Alice\"",
		"f3\tissue \"ok\" -> \"erreur\"",
	} {
		if !strings.Contains(out, attendu) {
			t.Errorf("ligne attendue absente %q :\n%s", attendu, out)
		}
	}

	// Un film « ok » dont le fichier d'identités manque : refus.
	cassee := ecrireUnePasse(t, map[string]string{"f1": "ok"}, nil)
	if err := comparerParcVies(&w, cassee, cassee); err == nil || !strings.Contains(err.Error(), "identites") {
		t.Errorf("refus attendu pour un fichier d'identités absent, got %v", err)
	}
}
