package replaybuild

// artifact_empreintes_partagees_test.go : deux versions de couches du décodeur écrivent le MÊME
// match dans le même dossier partagé et cohabitent sans s'écraser ; sans réglage, le chemin est
// celui d'avant.

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"levelup/go-api/internal/domain/title"
)

func TestEmpreintesDeCouches_CohabitentSansSEcraser(t *testing.T) {
	data, partage := t.TempDir(), t.TempDir()
	const matchID = "000d5950"
	resolveur := func(empreinte string) *title.PathResolver {
		return title.NewPathResolverRoots(title.Roots{Resources: data, Data: data, ReplayArtifacts: partage, ReplayLayers: empreinte})
	}
	ancienne, courante := resolveur("couches-aaaaaaaaaaaa"), resolveur("couches-bbbbbbbbbbbb")

	blobAncien := docJSON(t, matchID, false)
	blobCourant := docJSON(t, matchID, true)
	if bytes.Equal(blobAncien, blobCourant) {
		t.Fatal("les deux blobs doivent différer pour que le test prouve quelque chose")
	}
	for _, c := range []struct {
		pr   *title.PathResolver
		blob []byte
	}{{ancienne, blobAncien}, {courante, blobCourant}} {
		if _, err := StoreArtifactAt(context.Background(), c.pr.ReplayArtifactPath(title.DefaultSlug, matchID), title.DefaultSlug, matchID, c.blob); err != nil {
			t.Fatalf("StoreArtifactAt: %v", err)
		}
	}

	for _, c := range []struct {
		pr   *title.PathResolver
		blob []byte
	}{{ancienne, blobAncien}, {courante, blobCourant}} {
		got, err := os.ReadFile(c.pr.ReplayArtifactPath(title.DefaultSlug, matchID))
		if err != nil {
			t.Fatalf("lecture: %v", err)
		}
		if len(got) == 0 {
			t.Fatal("artefact vide")
		}
		if _, ok := ArtifactDigest(c.pr.ReplayArtifactPath(title.DefaultSlug, matchID)); !ok {
			t.Fatalf("digest illisible pour %s", c.pr.ReplayLayersDir())
		}
	}
	dA, _ := ArtifactDigest(ancienne.ReplayArtifactPath(title.DefaultSlug, matchID))
	dC, _ := ArtifactDigest(courante.ReplayArtifactPath(title.DefaultSlug, matchID))
	if dA.Players != 0 || dC.Players == 0 {
		t.Fatalf("les artefacts se sont écrasés : joueurs ancienne=%d courante=%d (attendu 0 et >0)", dA.Players, dC.Players)
	}
	if filepath.Dir(ancienne.ReplayArtifactPath(title.DefaultSlug, matchID)) == filepath.Dir(courante.ReplayArtifactPath(title.DefaultSlug, matchID)) {
		t.Fatal("les deux empreintes doivent écrire dans deux dossiers")
	}
}

func TestReglageVide_CheminInchange(t *testing.T) {
	data := t.TempDir()
	pr := title.NewPathResolverRoots(title.Roots{Resources: data, Data: data})
	const matchID = "000d5950"
	stored, err := StoreArtifactAt(context.Background(), pr.ReplayArtifactPath(title.DefaultSlug, matchID), title.DefaultSlug, matchID, docJSON(t, matchID, true))
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(data, "cache", "replays", title.DefaultSlug, title.ReplayArtifactFileName(matchID))
	if stored.Path != want {
		t.Fatalf("chemin = %q, attendu %q (disposition d'avant le réglage)", stored.Path, want)
	}
}
