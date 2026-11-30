//go:build !scene3d

package scene3d

import (
	"context"
	"errors"
	"testing"
)

func TestSansEtiquetteLaSceneEstIndisponible(t *testing.T) {
	if Compiled {
		t.Fatal("Compiled doit être faux sans l'étiquette scene3d")
	}
	h, err := Open(context.Background(), Config{DataDir: t.TempDir()})
	if !errors.Is(err, ErrUnavailable) || h != nil {
		t.Fatalf("Open sans l'étiquette : attendu ErrUnavailable et un hôte nil, obtenu %v, %v", h, err)
	}
	h.Close(0)
}
