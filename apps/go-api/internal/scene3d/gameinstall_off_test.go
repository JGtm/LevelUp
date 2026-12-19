//go:build !scene3d

package scene3d

import (
	"errors"
	"testing"

	"levelup/go-api/internal/domain"
)

func TestSansEtiquetteLaLectureDeLInstallationEstIndisponible(t *testing.T) {
	g := NewGameInstall()
	got, err := g.Candidates(domain.GameStoreSteam)
	if err != nil || len(got) != 0 {
		t.Errorf("Candidates = %v, %v ; attendu aucune installation, sans erreur", got, err)
	}
	if err := g.ValidateDeploy(t.TempDir()); !errors.Is(err, domain.ErrGameInstallUnavailable) {
		t.Errorf("ValidateDeploy = %v, attendu domain.ErrGameInstallUnavailable", err)
	}
}
