package replaybuild

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	titlePkg "levelup/go-api/internal/domain/title"
)

func ecrireFichier(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestPurgeMatchFiles — la purge retire l'artefact, sa marque, son raster (courant et ancien), ses temps forts, jamais ceux d'un
// autre match ; `dryRun` liste sans supprimer ; un match sans fichier n'est pas une erreur.
func TestPurgeMatchFiles(t *testing.T) {
	root := t.TempDir()
	pr := titlePkg.NewPathResolver(root)
	slug := titlePkg.DefaultSlug
	const cible = "edc5daf6-0df8-4eb0-b578-b8eb892ce184"
	const autre = "39910eb1-8c01-4e26-bc60-965cb2dcc789"
	art := pr.ReplayArtifactPath(slug, cible)
	ecrireFichier(t, art)
	ecrireFichier(t, DerivationsMarkPath(art))
	ecrireFichier(t, pr.TacticalRasterPath(slug, cible))
	ecrireFichier(t, pr.TacticalRasterLegacyPath(slug, cible)) // fichier tactique d'une version ancienne
	ecrireFichier(t, pr.HighlightsPath(slug, cible))           // fichier de temps forts
	ecrireFichier(t, pr.ReplayArtifactPath(slug, autre))

	vus, err := PurgeMatchFiles(context.Background(), pr, slug, cible, true)
	if err != nil || len(vus) != 5 {
		t.Fatalf("dry-run : %v, %v (attendu 5 chemins)", vus, err)
	}
	if _, err := os.Stat(art); err != nil {
		t.Fatalf("dry-run ne doit rien supprimer : %v", err)
	}

	supprimes, err := PurgeMatchFiles(context.Background(), pr, slug, cible, false)
	if err != nil || len(supprimes) != 5 {
		t.Fatalf("purge : %v, %v (attendu 5 chemins)", supprimes, err)
	}
	for _, p := range supprimes {
		if _, err := os.Stat(p); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s devait etre supprime", p)
		}
	}
	if _, err := os.Stat(pr.ReplayArtifactPath(slug, autre)); err != nil {
		t.Errorf("l'artefact d'un autre match ne doit pas etre touche : %v", err)
	}
	if rien, err := PurgeMatchFiles(context.Background(), pr, slug, cible, false); err != nil || len(rien) != 0 {
		t.Errorf("seconde purge : %v, %v (attendu vide)", rien, err)
	}
}

// TestPurgeMatchFiles_RetireLeBrutDuMatch : le fichier brut `{short8}.json` d'une version ancienne part avec les
// autres fichiers du match (et figure dans la liste du dry-run) ; celui d'un autre match reste.
func TestPurgeMatchFiles_RetireLeBrutDuMatch(t *testing.T) {
	pr := titlePkg.NewPathResolver(t.TempDir())
	slug := titlePkg.DefaultSlug
	const cible = "edc5daf6-0df8-4eb0-b578-b8eb892ce184"
	const autre = "39910eb1-8c01-4e26-bc60-965cb2dcc789"
	brut := titlePkg.ReplayArtifactLegacyOf(pr.ReplayArtifactPath(slug, cible))
	brutAutre := titlePkg.ReplayArtifactLegacyOf(pr.ReplayArtifactPath(slug, autre))
	ecrireFichier(t, pr.ReplayArtifactPath(slug, cible))
	ecrireFichier(t, brut)
	ecrireFichier(t, brutAutre)

	vus, err := PurgeMatchFiles(context.Background(), pr, slug, cible, true)
	if err != nil || len(vus) != 2 {
		t.Fatalf("dry-run : %v, %v (attendu l'artefact et le brut)", vus, err)
	}
	if _, err := os.Stat(brut); err != nil {
		t.Fatalf("dry-run ne doit rien supprimer : %v", err)
	}
	if _, err := PurgeMatchFiles(context.Background(), pr, slug, cible, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(brut); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("le brut du match devait être retiré : %v", err)
	}
	if _, err := os.Stat(brutAutre); err != nil {
		t.Errorf("le brut d'un autre match ne doit pas être touché : %v", err)
	}
}

// TestPurgeMatchFiles_RetraitDuBrutEnEchecJournaliseSansFaireEchouer : un brut dont le retrait échoue est journalisé en WARN ; les autres fichiers sont retirés et la purge ne rend pas d'erreur.
func TestPurgeMatchFiles_RetraitDuBrutEnEchecJournaliseSansFaireEchouer(t *testing.T) {
	pr := titlePkg.NewPathResolver(t.TempDir())
	slug := titlePkg.DefaultSlug
	const cible = "edc5daf6-0df8-4eb0-b578-b8eb892ce184"
	art := pr.ReplayArtifactPath(slug, cible)
	brut := titlePkg.ReplayArtifactLegacyOf(art)
	ecrireFichier(t, art)
	ecrireFichier(t, brut)
	ancienRetrait := retirerFichier
	retirerFichier = func(path string) error {
		if path == brut {
			return errors.New("retrait refusé")
		}
		return ancienRetrait(path)
	}
	t.Cleanup(func() { retirerFichier = ancienRetrait })

	var logs bytes.Buffer
	ancien := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(ancien) })

	touches, err := PurgeMatchFiles(context.Background(), pr, slug, cible, false)
	if err != nil {
		t.Fatalf("un brut non retiré ne doit pas faire échouer la purge : %v", err)
	}
	if len(touches) != 1 || touches[0] != art {
		t.Errorf("seul l'artefact est rendu comme retiré : %v", touches)
	}
	if _, err := os.Stat(brut); err != nil {
		t.Errorf("le brut non retiré doit rester : %v", err)
	}
	if _, err := os.Stat(art); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("l'artefact devait être retiré : %v", err)
	}
	if !strings.Contains(logs.String(), "level=WARN") || !strings.Contains(logs.String(), "non retiré") {
		t.Errorf("le retrait en échec n'est pas journalisé : %s", logs.String())
	}
}
