package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"levelup/go-api/internal/domain/title"
)

func replayPruneFixture(t *testing.T) (pr *title.PathResolver, root, current, old, newer string) {
	t.Helper()
	data := t.TempDir()
	root = filepath.Join(t.TempDir(), "rejeux")
	current, old, newer = "couches-00000000000a", "couches-00000000000b", "couches-00000000000c"
	base := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	for d, at := range map[string]time.Time{current: base, old: base.Add(-24 * time.Hour), newer: base.Add(24 * time.Hour)} {
		dir := filepath.Join(root, "halo_infinite", d)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		f := filepath.Join(dir, "000d5950.json.gz")
		if err := os.WriteFile(f, make([]byte, 2048), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(f, at, at); err != nil {
			t.Fatal(err)
		}
	}

	pr = title.NewPathResolverRoots(title.Roots{Resources: data, Data: data, ReplayArtifacts: root, ReplayLayers: current})
	return pr, root, current, old, newer
}

func TestReplayPrune_SimulationNeSupprimeRien(t *testing.T) {
	pr, root, current, old, newer := replayPruneFixture(t)
	var out bytes.Buffer
	if err := replayPrune(context.Background(), pr, []string{}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), old) || !strings.Contains(out.String(), "partiraient") {
		t.Fatalf("la simulation doit lister l'ancienne empreinte et la place rendue :\n%s", out.String())
	}
	if !strings.Contains(out.String(), "PLUS RECENTE") || !strings.Contains(out.String(), "autres que celle de ce serveur") {
		t.Fatalf("la sortie doit signaler l'empreinte plus recente :\n%s", out.String())
	}
	for _, d := range []string{current, old, newer} {
		if _, err := os.Stat(filepath.Join(root, "halo_infinite", d, "000d5950.json.gz")); err != nil {
			t.Fatalf("la simulation ne doit rien supprimer (%s) : %v", d, err)
		}
	}
}

func TestReplayPrune_ApplySupprimeLesAnciennesEtGardeLaCourante(t *testing.T) {
	pr, root, current, old, newer := replayPruneFixture(t)
	var out bytes.Buffer
	if err := replayPrune(context.Background(), pr, []string{"--apply"}, &out); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "halo_infinite", old)); err == nil {
		t.Fatal("l'ancienne empreinte devait être supprimée")
	}
	for _, d := range []string{current, newer} {
		if _, err := os.Stat(filepath.Join(root, "halo_infinite", d, "000d5950.json.gz")); err != nil {
			t.Fatalf("%s doit rester (courante, ou plus recente sans --include-newer) : %v", d, err)
		}
	}
}

func TestReplayPrune_IncludeNewerSupprimeAussiLaPlusRecente(t *testing.T) {
	pr, root, current, old, newer := replayPruneFixture(t)
	var out bytes.Buffer
	if err := replayPrune(context.Background(), pr, []string{"--apply", "--include-newer"}, &out); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{old, newer} {
		if _, err := os.Stat(filepath.Join(root, "halo_infinite", d)); err == nil {
			t.Fatalf("%s devait etre supprimee avec --include-newer", d)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "halo_infinite", current)); err != nil {
		t.Fatalf("la courante ne se supprime jamais : %v", err)
	}
}

func TestReplayPrune_SansDossierPartageNeFaitRien(t *testing.T) {
	data := t.TempDir()
	pr := title.NewPathResolverRoots(title.Roots{Resources: data, Data: data})
	var out bytes.Buffer
	if err := replayPrune(context.Background(), pr, []string{"--apply"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "rien a nettoyer") {
		t.Fatalf("sortie inattendue : %s", out.String())
	}
}
