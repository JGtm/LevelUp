package port

import (
	"context"

	"levelup/go-api/internal/domain"
)

// GameInstallService cherche et vérifie l'installation locale de Halo Infinite. Il ne
// modifie rien : le choix de l'utilisateur est enregistré par le réglage `replay_3d`.
type GameInstallService interface {
	// Search rend les racines `deploy` valides de la boutique ("steam" ou "xbox"). Une boutique
	// inconnue rend domain.ErrGameInstallUnknownStore ; une erreur de lecture du système est
	// journalisée et n'empêche pas de rendre les installations déjà trouvées.
	Search(ctx context.Context, store string) (domain.GameInstallSearchResult, error)
	// ValidateDeploy dit si le chemin est une racine `deploy` de Halo Infinite ; sinon l'erreur
	// enveloppe domain.ErrGameInstallInvalid.
	ValidateDeploy(path string) error
}
