package mapcatalog

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestEcrireJSONAtomiqueReessaieUnRenommageRefuse — sous Windows, un fichier que quelqu'un tient ouvert (un lecteur du
// catalogue, un analyseur) ne se remplace pas : le renommage est refusé le temps de cette lecture. L'écriture attend la
// fin de la lecture au lieu d'échouer.
func TestEcrireJSONAtomiqueReessaieUnRenommageRefuse(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "catalogue.json")
	if err := os.WriteFile(chemin, []byte(`{"v":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	lecteur, err := os.Open(chemin)
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(150 * time.Millisecond)
		_ = lecteur.Close()
	}()
	if err := ecrireJSONAtomique(map[string]int{"v": 2}, chemin); err != nil {
		t.Fatalf("l'écriture doit attendre la fin de la lecture : %v", err)
	}
	got, err := os.ReadFile(chemin)
	if err != nil || string(got) != "{\n  \"v\": 2\n}" {
		t.Errorf("contenu = %q, %v", got, err)
	}
}
