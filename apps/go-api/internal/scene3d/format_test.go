package scene3d

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"levelup/go-api/internal/domain"
)

func TestReadFormat_AbsentIllisibleEtLu(t *testing.T) {
	dir := t.TempDir()
	if _, found, err := ReadFormat(dir); found || err != nil {
		t.Fatalf("dossier sans tampon : found=%v err=%v", found, err)
	}
	for _, bad := range []string{"pas du json", `{}`, `{"build_format":0,"variant_revision":0}`} {
		if err := os.WriteFile(filepath.Join(dir, FormatFileName), []byte(bad), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, found, err := ReadFormat(dir); found || !errors.Is(err, ErrFormatStampInvalid) {
			t.Errorf("tampon %q : found=%v err=%v, attendu ErrFormatStampInvalid", bad, found, err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, FormatFileName), []byte(`{"build_format":7,"variant_revision":3}`), 0o644); err != nil {
		t.Fatal(err)
	}
	f, found, err := ReadFormat(dir)
	if err != nil || !found || f != (domain.Replay3DFormat{Build: 7, Variant: 3}) {
		t.Errorf("lecture = %+v, %v, %v", f, found, err)
	}
}

// Le tampon monte et ne descend jamais : écrit quand il manque, est illisible ou plus ancien ; intact sinon.
func TestRaiseFormat_MonteEtNeDescendJamais(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	v73 := domain.Replay3DFormat{Build: 7, Variant: 3}

	steps := []struct {
		nom   string
		pose  domain.Replay3DFormat
		wrote bool
		want  domain.Replay3DFormat
	}{
		{"absent", v73, true, v73},
		{"égal", v73, false, v73},
		{"plus ancien", domain.Replay3DFormat{Build: 6, Variant: 9}, false, v73},
		{"révision plus ancienne", domain.Replay3DFormat{Build: 7, Variant: 2}, false, v73},
		{"révision plus récente", domain.Replay3DFormat{Build: 7, Variant: 4}, true, domain.Replay3DFormat{Build: 7, Variant: 4}},
		{"format plus récent", domain.Replay3DFormat{Build: 8, Variant: 1}, true, domain.Replay3DFormat{Build: 8, Variant: 1}},
	}
	for _, s := range steps {
		wrote, err := RaiseFormat(ctx, dir, s.pose)
		if err != nil || wrote != s.wrote {
			t.Fatalf("%s : wrote=%v err=%v, attendu wrote=%v", s.nom, wrote, err, s.wrote)
		}
		if got, _, _ := ReadFormat(dir); got != s.want {
			t.Fatalf("%s : tampon = %+v, attendu %+v", s.nom, got, s.want)
		}
	}

	// Un tampon illisible est remplacé.
	if err := os.WriteFile(filepath.Join(dir, FormatFileName), []byte("abîmé"), 0o644); err != nil {
		t.Fatal(err)
	}
	if wrote, err := RaiseFormat(ctx, dir, v73); err != nil || !wrote {
		t.Fatalf("tampon illisible : wrote=%v err=%v", wrote, err)
	}
	if got, found, _ := ReadFormat(dir); !found || got != v73 {
		t.Errorf("tampon repris = %+v (%v)", got, found)
	}
}

// Plusieurs serveurs qui montent le tampon en même temps : le plus récent l'emporte, quel que soit l'ordre.
func TestRaiseFormat_ConcurrentLePlusRecentGagne(t *testing.T) {
	dir := t.TempDir()
	var wg sync.WaitGroup
	for v := 1; v <= 12; v++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := RaiseFormat(context.Background(), dir, domain.Replay3DFormat{Build: 7, Variant: v}); err != nil {
				t.Errorf("variante %d : %v", v, err)
			}
		}()
	}
	wg.Wait()
	if got, _, err := ReadFormat(dir); err != nil || got.Variant != 12 {
		t.Errorf("tampon = %+v, %v ; attendu la révision 12", got, err)
	}
}
