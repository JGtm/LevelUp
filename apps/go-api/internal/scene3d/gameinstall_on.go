//go:build scene3d

package scene3d

// gameinstall_on.go : la lecture de l'installation locale de Halo Infinite par la brique des images de
// carte. Elle est derrière l'étiquette `scene3d` parce que la brique lie du code GPLv3 (décodeur Oodle) :
// le serveur hébergé ne la porte jamais (cmd/server/licence_gplv3_test.go).

import (
	"errors"
	"fmt"

	"github.com/JGtm/halo-infinite-map-images/himap"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// GameInstall lit l'installation du jeu par la brique des images de carte.
type GameInstall struct{}

var _ port.GameInstallSystem = GameInstall{}

// NewGameInstall rend la lecture réelle du système.
func NewGameInstall() GameInstall { return GameInstall{} }

// Candidates rend les dossiers que la brique propose pour la boutique ; une boutique inconnue rend
// domain.ErrGameInstallUnknownStore.
func (GameInstall) Candidates(store string) ([]string, error) {
	var shop himap.Boutique
	switch store {
	case domain.GameStoreSteam:
		shop = himap.BoutiqueSteam
	case domain.GameStoreXbox:
		shop = himap.BoutiqueXbox
	default:
		return nil, fmt.Errorf("%w : %q", domain.ErrGameInstallUnknownStore, store)
	}
	return himap.CandidatsInstallation(shop)
}

// ValidateDeploy vérifie le dossier par la brique ; un refus de la brique enveloppe
// domain.ErrGameInstallInvalid.
func (GameInstall) ValidateDeploy(path string) error {
	err := himap.ValideDeploy(path)
	if errors.Is(err, himap.ErrDeployInvalide) {
		return fmt.Errorf("%w : %w", domain.ErrGameInstallInvalid, err)
	}
	return err
}
