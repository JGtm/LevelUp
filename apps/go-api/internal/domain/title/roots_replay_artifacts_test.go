package title

// roots_replay_artifacts_test.go : le dossier partagé des rejeux 2D. Réglage vide = chemins
// d'avant le réglage ; réglage posé = <dossier>/<titre>/<empreinte des couches>.

import (
	"path/filepath"
	"testing"
)

func TestReplayArtifactsDir_ReglageVideCheminsInchanges(t *testing.T) {
	pr := NewPathResolverRoots(Roots{Resources: "/res", Data: "/donnees", ReplayLayers: "couches-0123456789ab"})
	want := filepath.Join("/donnees", "cache", "replays", "halo_infinite")
	if got := pr.ReplayArtifactsDir("halo_infinite"); got != want {
		t.Fatalf("ReplayArtifactsDir = %q, attendu %q (l'empreinte ne doit pas compter sans réglage)", got, want)
	}
	if got, want := pr.ReplayArtifactPath("halo_infinite", "000d5950"), filepath.Join(want, ReplayArtifactFileName("000d5950")); got != want {
		t.Fatalf("ReplayArtifactPath = %q, attendu %q", got, want)
	}
	if pr.ReplayArtifactsSharedRoot() != "" {
		t.Fatalf("racine partagée = %q, attendue vide", pr.ReplayArtifactsSharedRoot())
	}
}

func TestReplayArtifactsDir_ReglagePoseRangeParTitreEtEmpreinte(t *testing.T) {
	partage := filepath.Join("/disque", "rejeux")
	a := NewPathResolverRoots(Roots{Resources: "/res", Data: "/donnees", ReplayArtifacts: partage, ReplayLayers: "couches-aaaaaaaaaaaa"})
	b := NewPathResolverRoots(Roots{Resources: "/res", Data: "/donnees", ReplayArtifacts: partage, ReplayLayers: "couches-bbbbbbbbbbbb"})
	if got, want := a.ReplayArtifactsDir("halo_5"), filepath.Join(partage, "halo_5", "couches-aaaaaaaaaaaa"); got != want {
		t.Fatalf("ReplayArtifactsDir = %q, attendu %q", got, want)
	}
	if a.ReplayArtifactPath("halo_5", "000d5950") == b.ReplayArtifactPath("halo_5", "000d5950") {
		t.Fatal("deux empreintes doivent donner deux chemins distincts pour le même match")
	}
	if a.ReplayArtifactsSharedRoot() != partage || a.ReplayLayersDir() != "couches-aaaaaaaaaaaa" {
		t.Fatalf("accesseurs: racine %q, empreinte %q", a.ReplayArtifactsSharedRoot(), a.ReplayLayersDir())
	}
}
