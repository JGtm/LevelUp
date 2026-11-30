// Package gameinstall cherche l'installation locale de Halo Infinite et vérifie qu'un dossier en
// est bien la racine `deploy`. La lecture du système (registre Windows, bibliothèques Steam,
// lecteurs fixes) passe par le port port.GameInstallSystem, que le câblage branche : ce service
// l'orchestre, filtre ce qu'il propose par sa vérification et journalise. Il ne modifie rien, et il
// n'importe aucune brique (celle des images de carte lie du code GPLv3).
package gameinstall

import (
	"context"
	"fmt"
	"log/slog"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// Service implémente port.GameInstallService.
type Service struct {
	system port.GameInstallSystem
}

// New rend le service branché sur la lecture du système.
func New(system port.GameInstallSystem) *Service {
	return &Service{system: system}
}

// Search rend les racines `deploy` valides de la boutique. Une erreur de lecture du système est
// journalisée puis ignorée : les candidats déjà trouvés sont vérifiés et rendus, une liste vide
// veut dire « rien trouvé », pas « erreur ».
func (s *Service) Search(ctx context.Context, store string) (domain.GameInstallSearchResult, error) {
	if err := checkStore(store); err != nil {
		return domain.GameInstallSearchResult{}, err
	}
	candidates, err := s.system.Candidates(store)
	if err != nil {
		slog.WarnContext(ctx, "game install search: lecture du système incomplète",
			"store", store, "found_before_error", len(candidates), "err", err)
	}
	valid := make([]string, 0, len(candidates))
	for _, c := range candidates {
		if verr := s.system.ValidateDeploy(c); verr != nil {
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
	return s.system.ValidateDeploy(path)
}

// checkStore refuse une boutique que l'API ne connaît pas.
func checkStore(store string) error {
	switch store {
	case domain.GameStoreSteam, domain.GameStoreXbox:
		return nil
	default:
		return fmt.Errorf("%w : %q", domain.ErrGameInstallUnknownStore, store)
	}
}
