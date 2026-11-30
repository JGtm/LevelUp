// Package gameinstall cherche l'installation locale de Halo Infinite et vérifie qu'un dossier en
// est bien la racine `deploy`. La lecture du système (registre Windows, bibliothèques Steam,
// lecteurs fixes) vit dans la brique des images de carte ; ce service l'orchestre, filtre ce
// qu'elle propose par la vérification de la brique et journalise. Il ne modifie rien.
package gameinstall

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/JGtm/halo-infinite-map-images/himap"

	"levelup/go-api/internal/domain"
)

// Service implémente port.GameInstallService.
type Service struct {
	candidates func(himap.Boutique) ([]string, error)
	validate   func(string) error
}

// New rend le service branché sur le système réel.
func New() *Service {
	return &Service{candidates: himap.CandidatsInstallation, validate: himap.ValideDeploy}
}

// Search rend les racines `deploy` valides de la boutique. Une erreur de lecture du système est
// journalisée puis ignorée : les candidats déjà trouvés sont vérifiés et rendus, une liste vide
// veut dire « rien trouvé », pas « erreur ».
func (s *Service) Search(ctx context.Context, store string) (domain.GameInstallSearchResult, error) {
	shop, err := parseStore(store)
	if err != nil {
		return domain.GameInstallSearchResult{}, err
	}
	candidates, err := s.candidates(shop)
	if err != nil {
		slog.WarnContext(ctx, "game install search: lecture du système incomplète",
			"store", store, "found_before_error", len(candidates), "err", err)
	}
	valid := make([]string, 0, len(candidates))
	for _, c := range candidates {
		if verr := s.validate(c); verr != nil {
			slog.DebugContext(ctx, "game install search: candidat écarté", "store", store, "path", c, "err", verr)
			continue
		}
		valid = append(valid, c)
	}
	slog.InfoContext(ctx, "game install search", "store", store, "found", len(valid))
	return domain.GameInstallSearchResult{Store: store, Candidates: valid}, nil
}

// ValidateDeploy dit si path est une racine `deploy` ; sinon l'erreur enveloppe
// domain.ErrGameInstallInvalid et dit ce qui manque.
func (s *Service) ValidateDeploy(path string) error {
	err := s.validate(path)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, himap.ErrDeployInvalide):
		return fmt.Errorf("%w : %w", domain.ErrGameInstallInvalid, err)
	default:
		return err
	}
}

// parseStore traduit le nom d'une boutique de l'API en boutique de la brique.
func parseStore(store string) (himap.Boutique, error) {
	switch himap.Boutique(store) {
	case himap.BoutiqueSteam:
		return himap.BoutiqueSteam, nil
	case himap.BoutiqueXbox:
		return himap.BoutiqueXbox, nil
	default:
		return "", fmt.Errorf("%w : %q", domain.ErrGameInstallUnknownStore, store)
	}
}
