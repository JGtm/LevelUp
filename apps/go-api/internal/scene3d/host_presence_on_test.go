//go:build scene3d

package scene3d

import (
	"context"
	"testing"
	"time"
)

// L'hôte réel tient sa présence de l'ouverture à la fermeture, et un second Open refusé ne la défait pas.
func TestAvecEtiquetteLHoteTientSaPresence(t *testing.T) {
	dir := t.TempDir()
	if held, err := HostPresent(dir); err != nil || held {
		t.Fatalf("avant Open : HostPresent = %v, %v", held, err)
	}
	h, err := Open(context.Background(), Config{DataDir: dir})
	if err != nil {
		t.Fatalf("Open : %v", err)
	}
	if held, err := HostPresent(dir); err != nil || !held {
		t.Fatalf("hôte ouvert : HostPresent = %v, %v ; attendu vrai", held, err)
	}
	if _, err := Open(context.Background(), Config{DataDir: dir}); err == nil {
		t.Fatal("un second Open doit être refusé")
	}
	if held, _ := HostPresent(dir); !held {
		t.Fatal("le Open refusé ne doit pas retirer la présence du premier hôte")
	}
	h.Close(time.Second)
	if held, err := HostPresent(dir); err != nil || held {
		t.Fatalf("après Close : HostPresent = %v, %v ; attendu faux", held, err)
	}
}
