package main

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// TestParseSeedDemoOptions fige les défauts et la lecture des options de `seed-demo`.
func TestParseSeedDemoOptions(t *testing.T) {
	o, err := parseSeedDemoOptions(nil)
	if err != nil {
		t.Fatal(err)
	}
	if o.gamertag != "JGtm" || o.outDir != "data/demo" || o.serviceTag != "SPTA" || o.synthetic || o.noMedia {
		t.Errorf("défauts inattendus : %+v", o)
	}
	o, err = parseSeedDemoOptions([]string{"--gamertag", "X", "--titles", "a, b", "--no-media", "--synthetic", "--max-matches", "7"})
	if err != nil {
		t.Fatal(err)
	}
	if o.gamertag != "X" || o.titles != "a, b" || !o.noMedia || !o.synthetic || o.maxMatches != 7 {
		t.Errorf("options lues inattendues : %+v", o)
	}
}

// TestSeedDemoSlugsEtSpecs : le CSV de --titles est découpé et nettoyé (sans profils lus),
// et chaque titre porte le gamertag, les bornes et le choix média.
func TestSeedDemoSlugsEtSpecs(t *testing.T) {
	o := seedDemoOptions{gamertag: "X", titles: " halo_infinite, ,halo_5 ", maxMatches: 5, maxMedia: 3, noMedia: true}
	slugs, err := seedDemoSlugs(o, "inexistant.json")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"halo_infinite", "halo_5"}; !reflect.DeepEqual(slugs, want) {
		t.Fatalf("titres = %v, attendu %v", slugs, want)
	}
	specs := seedDemoTitleSpecs(o, slugs)
	if len(specs) != 2 || specs[1].Slug != "halo_5" || specs[1].Gamertag != "X" ||
		specs[1].MaxMatches != 5 || specs[1].MaxMedia != 3 || specs[1].IncludeMedia {
		t.Errorf("spécifications inattendues : %+v", specs)
	}
	if _, err := seedDemoSlugs(seedDemoOptions{gamertag: "X"}, filepath.Join(t.TempDir(), "absent.json")); err == nil ||
		!strings.Contains(err.Error(), "seed-demo: titres pour") {
		t.Errorf("profils illisibles : erreur nommant la commande attendue, got %v", err)
	}
}
