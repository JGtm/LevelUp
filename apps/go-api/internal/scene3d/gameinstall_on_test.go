//go:build scene3d

package scene3d

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"levelup/go-api/internal/domain"
)

func TestAvecEtiquetteLaVerificationDuDeployPasseParLaBrique(t *testing.T) {
	g := NewGameInstall()
	root := filepath.Join(t.TempDir(), "deploy")
	if err := os.MkdirAll(filepath.Join(root, "pc", "levels", "multi"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := g.ValidateDeploy(root); err != nil {
		t.Errorf("faux arbre valide refusé : %v", err)
	}
	if err := g.ValidateDeploy(t.TempDir()); !errors.Is(err, domain.ErrGameInstallInvalid) {
		t.Errorf("dossier sans cartes : %v, attendu domain.ErrGameInstallInvalid", err)
	}
	if err := g.ValidateDeploy(filepath.Join(t.TempDir(), "nulle-part")); !errors.Is(err, domain.ErrGameInstallInvalid) {
		t.Errorf("dossier absent : %v, attendu domain.ErrGameInstallInvalid", err)
	}
}

func TestAvecEtiquetteUneBoutiqueInconnueEstRefusee(t *testing.T) {
	if _, err := NewGameInstall().Candidates("epic"); !errors.Is(err, domain.ErrGameInstallUnknownStore) {
		t.Errorf("boutique inconnue : %v, attendu domain.ErrGameInstallUnknownStore", err)
	}
}
