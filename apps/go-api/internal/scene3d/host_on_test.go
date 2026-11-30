//go:build scene3d

package scene3d

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestAvecEtiquetteLHoteSOuvreEtSeFerme(t *testing.T) {
	if !Compiled {
		t.Fatal("Compiled doit être vrai avec l'étiquette scene3d")
	}
	ctx := context.Background()
	dir := t.TempDir()
	h, err := Open(ctx, Config{DataDir: dir})
	if err != nil {
		t.Fatalf("Open : %v", err)
	}
	if _, err := Open(ctx, Config{DataDir: dir}); !errors.Is(err, ErrAlreadyOpen) {
		t.Errorf("second Open : attendu ErrAlreadyOpen, obtenu %v", err)
	}
	h.Close(time.Second)

	h, err = Open(ctx, Config{DataDir: dir})
	if err != nil {
		t.Fatalf("Open après Close : %v", err)
	}
	h.Close(time.Second)
}
