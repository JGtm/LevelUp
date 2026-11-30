//go:build !scene3d

package scene3d

// gameinstall_off.go : sans l'étiquette `scene3d` (serveur hébergé), le serveur ne lit pas l'installation du
// jeu et ne lie pas la brique des images de carte. La capacité `UseGameInstall` est celle du bureau seul,
// donc aucune route ni aucun réglage n'arrive jusqu'ici en production.

import (
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// GameInstall est le bouchon de la lecture de l'installation du jeu.
type GameInstall struct{}

var _ port.GameInstallSystem = GameInstall{}

// NewGameInstall rend le bouchon.
func NewGameInstall() GameInstall { return GameInstall{} }

// Candidates ne trouve rien : liste vide, sans erreur.
func (GameInstall) Candidates(string) ([]string, error) { return nil, nil }

// ValidateDeploy refuse tout chemin par domain.ErrGameInstallUnavailable.
func (GameInstall) ValidateDeploy(string) error { return domain.ErrGameInstallUnavailable }
