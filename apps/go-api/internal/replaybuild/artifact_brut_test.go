package replaybuild

// artifact_brut_test.go — LE FICHIER BRUT D'UNE VERSION ANCIENNE : quand l'artefact d'un match est réécrit, le
// `{short8}.json` voisin est retiré, une fois le `.json.gz` écrit ET relu, et lui seul.

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"levelup/go-api/internal/domain/title"
)

const autreCourtTest = "00aa11bb"

func cheminBrut(dir string) string {
	return filepath.Join(dir, courtTest+title.ReplayArtifactLegacyExt)
}

func existe(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// TestEcriture_RetireLeBrutDuMemeMatchSeulement : brut présent, rejeu refait -> brut retiré ; l'artefact, son
// en-tête, sa marque de dérivation et le brut d'un AUTRE match restent.
func TestEcriture_RetireLeBrutDuMemeMatchSeulement(t *testing.T) {
	dir := t.TempDir()
	blob := docJSON(t, matchTest, true)
	autreBrut := filepath.Join(dir, autreCourtTest+title.ReplayArtifactLegacyExt)
	marque := filepath.Join(dir, courtTest+title.ReplayDerivationsMarkSuffix)
	ecrireTest(t, cheminBrut(dir), []byte(`{"ancien":true}`))
	ecrireTest(t, autreBrut, []byte(`{"autre":true}`))
	ecrireTest(t, marque, []byte(`{}`))

	if _, err := StoreArtifactAt(context.Background(), cheminCanonique(dir), title.DefaultSlug, matchTest, blob); err != nil {
		t.Fatal(err)
	}
	if existe(cheminBrut(dir)) {
		t.Error("le brut du match réécrit est resté")
	}
	if !existe(cheminCanonique(dir)) {
		t.Error("l'artefact écrit a disparu")
	}
	if !existe(autreBrut) {
		t.Error("le brut d'un autre match a été retiré")
	}
	if !existe(marque) {
		t.Error("la marque de dérivation a été retirée")
	}
	if !existe(strings.TrimSuffix(cheminCanonique(dir), title.ReplayArtifactExt) + ".meta") {
		t.Error("l'en-tête de l'artefact a été retiré")
	}
}

// TestEcriture_SansBrutRienNeChange : aucun brut -> l'écriture réussit, le dossier ne porte que l'artefact, son
// en-tête et rien d'autre.
func TestEcriture_SansBrutRienNeChange(t *testing.T) {
	dir := t.TempDir()
	if _, err := StoreArtifactAt(context.Background(), cheminCanonique(dir), title.DefaultSlug, matchTest,
		docJSON(t, matchTest, true)); err != nil {
		t.Fatal(err)
	}
	entrees, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entrees {
		if e.Name() != courtTest+title.ReplayArtifactExt && e.Name() != courtTest+".meta" {
			t.Errorf("fichier inattendu : %s", e.Name())
		}
	}
}

// TestEcriture_EnEchecGardeLeBrut : l'écriture échoue (le chemin de l'artefact est un dossier) -> le brut reste.
func TestEcriture_EnEchecGardeLeBrut(t *testing.T) {
	dir := t.TempDir()
	ecrireTest(t, cheminBrut(dir), []byte(`{"ancien":true}`))
	if err := os.Mkdir(cheminCanonique(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	ecrireTest(t, filepath.Join(cheminCanonique(dir), "x"), []byte("x"))
	if _, err := StoreArtifactAt(context.Background(), cheminCanonique(dir), title.DefaultSlug, matchTest,
		docJSON(t, matchTest, true)); err == nil {
		t.Fatal("l'écriture sur un dossier aurait dû échouer")
	}
	if !existe(cheminBrut(dir)) {
		t.Error("une écriture en échec a retiré le brut")
	}
}

// TestEcriture_RefusDeRetrogradationGardeLeBrut : rien n'est écrit, donc rien n'est retiré.
func TestEcriture_RefusDeRetrogradationGardeLeBrut(t *testing.T) {
	dir := t.TempDir()
	if err := poserCompresseTest(cheminCanonique(dir), docJSON(t, matchTest, true)); err != nil {
		t.Fatal(err)
	}
	ecrireTest(t, cheminBrut(dir), []byte(`{"ancien":true}`))
	avant, err := os.ReadFile(cheminCanonique(dir))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := StoreArtifactAt(context.Background(), cheminCanonique(dir), title.DefaultSlug, matchTest,
		docJSON(t, matchTest, false)); err != nil {
		t.Fatal(err)
	}
	apres, _ := os.ReadFile(cheminCanonique(dir))
	if !bytes.Equal(avant, apres) {
		t.Fatal("le refus de rétrogradation a tout de même écrit")
	}
	if !existe(cheminBrut(dir)) {
		t.Error("un refus de rétrogradation a retiré le brut")
	}
}

// TestEcriture_RetraitEnEchecJournaliseSansFaireEchouer : le brut ne peut pas être retiré (un dossier non vide
// porte son nom) -> WARN, l'écriture, elle, réussit.
func TestEcriture_RetraitEnEchecJournaliseSansFaireEchouer(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(cheminBrut(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	ecrireTest(t, filepath.Join(cheminBrut(dir), "x"), []byte("x"))
	var logs bytes.Buffer
	ancien := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(ancien) })

	if _, err := StoreArtifactAt(context.Background(), cheminCanonique(dir), title.DefaultSlug, matchTest,
		docJSON(t, matchTest, true)); err != nil {
		t.Fatalf("un retrait en échec ne doit pas faire échouer l'écriture : %v", err)
	}
	if !existe(cheminCanonique(dir)) {
		t.Error("l'artefact n'est pas écrit")
	}
	if !strings.Contains(logs.String(), "level=WARN") || !strings.Contains(logs.String(), "non retiré") {
		t.Errorf("le retrait en échec n'est pas journalisé : %s", logs.String())
	}
}
