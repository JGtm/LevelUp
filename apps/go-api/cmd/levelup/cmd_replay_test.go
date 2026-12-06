package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"levelup/go-api/internal/domain/title"
)

func replayPruneFixture(t *testing.T) (pr *title.PathResolver, root, current, old string) {
	t.Helper()
	data := t.TempDir()
	root = filepath.Join(t.TempDir(), "rejeux")
	current, old = "couches-00000000000a", "couches-00000000000b"
	for _, d := range []string{current, old} {
		dir := filepath.Join(root, "halo_infinite", d)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "000d5950.json.gz"), make([]byte, 2048), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	pr = title.NewPathResolverRoots(title.Roots{Resources: data, Data: data, ReplayArtifacts: root, ReplayLayers: current})
	return pr, root, current, old
}

func TestReplayPrune_SimulationNeSupprimeRien(t *testing.T) {
	pr, root, current, old := replayPruneFixture(t)
	var out bytes.Buffer
	if err := replayPrune(context.Background(), pr, []string{}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), old) || !strings.Contains(out.String(), "partiraient") {
		t.Fatalf("la simulation doit lister l'ancienne empreinte et la place rendue :\n%s", out.String())
	}
	for _, d := range []string{current, old} {
		if _, err := os.Stat(filepath.Join(root, "halo_infinite", d, "000d5950.json.gz")); err != nil {
			t.Fatalf("la simulation ne doit rien supprimer (%s) : %v", d, err)
		}
	}
}

func TestReplayPrune_ApplySupprimeLesAnciennesEtGardeLaCourante(t *testing.T) {
	pr, root, current, old := replayPruneFixture(t)
	var out bytes.Buffer
	if err := replayPrune(context.Background(), pr, []string{"--apply"}, &out); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "halo_infinite", old)); err == nil {
		t.Fatal("l'ancienne empreinte devait être supprimée")
	}
	if _, err := os.Stat(filepath.Join(root, "halo_infinite", current, "000d5950.json.gz")); err != nil {
		t.Fatalf("l'empreinte courante doit rester : %v", err)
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
