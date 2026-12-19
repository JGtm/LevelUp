// diag-precision-film compare la précision de tir lue dans les documents de
// rejeu (sortie du décodeur de film) à celle de l'API Halo, par joueur et par
// arme. Lecture seule : dossier de rejeux et base DuckDB ne sont jamais écrits.
//
// Usage :
//
//	diag-precision-film -replays <dossier> -shared <copie.duckdb> -out <dossier>
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
)

func main() {
	replays := flag.String("replays", "", "dossier des documents de rejeu <id8>.json.gz (lecture seule)")
	shared := flag.String("shared", "", "base DuckDB des matchs (lecture seule ; de préférence une copie)")
	out := flag.String("out", "", "dossier de sortie des TSV et du résumé")
	flag.Parse()
	if *replays == "" || *shared == "" || *out == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*replays, *shared, *out); err != nil {
		slog.Error("diag-precision-film", "err", err)
		os.Exit(1)
	}
}

func run(replays, shared, out string) error {
	api, modes, err := loadDB(shared)
	if err != nil {
		return err
	}
	p, err := loadParc(replays)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	rep := newReport(p, api, modes)
	if err := rep.writeJoueurs(out + "/joueurs.tsv"); err != nil {
		return err
	}
	if err := rep.writeArmes(out + "/armes.tsv"); err != nil {
		return err
	}
	txt := rep.resume()
	if err := os.WriteFile(out+"/resume.txt", []byte(txt), 0o644); err != nil {
		return err
	}
	fmt.Print(txt)
	return nil
}
