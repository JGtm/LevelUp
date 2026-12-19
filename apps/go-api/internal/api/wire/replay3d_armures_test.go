package wire

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFilesFingerprintChangeAvecLeFichier(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.json"), filepath.Join(dir, "b.json")
	fp := filesFingerprint(a, b)
	absent := fp()
	if err := os.WriteFile(a, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	created := fp()
	if created == absent {
		t.Fatal("la création d'un fichier doit changer l'empreinte")
	}
	if fp() != created {
		t.Fatal("sans changement, l'empreinte est stable")
	}
	if err := os.WriteFile(a, []byte("xy"), 0o644); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(a, later, later); err != nil {
		t.Fatal(err)
	}
	if fp() == created {
		t.Fatal("la modification doit changer l'empreinte")
	}
}
