package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"levelup/go-api/internal/ops"
)

// listeFichiers découpe la valeur de -regen : des chemins de média séparés par des virgules, sans blancs ni vides.
func listeFichiers(v string) []string {
	var out []string
	for _, f := range strings.Split(v, ",") {
		if f = strings.TrimSpace(f); f != "" {
			out = append(out, f)
		}
	}
	return out
}

// regenerer lance la régénération et rend le code de sortie du processus.
func regenerer(dbPath, base, slug string, fichiers []string, dryRun bool) int {
	st, err := ops.RegenerateHLS(context.Background(), ops.RegenerateHLSParams{
		DBPath: dbPath, CapturesBase: base, OnlySlug: slug, Files: fichiers, DryRun: dryRun,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "regen:", err)
		return 1
	}
	fmt.Printf("Résultats:\n  régénérés      : %d\n  source absente : %d\n  échecs         : %d\n", st.Transcoded, st.Missing, st.Failed)
	if dryRun {
		fmt.Println("\n(dry-run : aucune écriture)")
	}
	if st.Failed > 0 {
		return 1
	}
	return 0
}
