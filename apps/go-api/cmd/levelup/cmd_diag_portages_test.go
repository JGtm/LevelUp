package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

func TestMatchsDemandes_JointArgumentEtFichier(t *testing.T) {
	f := filepath.Join(t.TempDir(), "liste.txt")
	if err := os.WriteFile(f, []byte("bbbbbbbb\n\n  cccccccc \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := matchsDemandes(optionsDiagPortages{matchs: "aaaaaaaa", fichier: f})
	if err != nil {
		t.Fatal(err)
	}
	if ids := decouperMatchs(got); strings.Join(ids, ",") != "aaaaaaaa,bbbbbbbb,cccccccc" {
		t.Fatalf("ids = %v", ids)
	}
}

func TestViesDuPlacement_GroupeParJoueur(t *testing.T) {
	got := viesDuPlacement([]replay.PlacementVie{
		{XUID: 1, DebutMS: 0, FinMS: 10, PorteurMS: 4, NonSitueMS: 2},
		{XUID: 1, DebutMS: 20, FinMS: 30},
		{XUID: 2, DebutMS: 0, FinMS: 5},
	})
	if len(got[1]) != 2 || len(got[2]) != 1 || got[1][0].PorteurMS != 4 || got[1][0].NonSitueMS != 2 {
		t.Fatalf("vies = %+v", got)
	}
}
