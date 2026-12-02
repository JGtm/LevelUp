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

// GameInstallSystem lit le système de l'ordinateur pour GameInstallService : c'est la seule porte vers la
// brique des images de carte, que le serveur hébergé ne doit pas lier (licence, voir
// cmd/server/licence_gplv3_test.go). L'implémentation vit dans `internal/scene3d` : réelle avec
// l'étiquette `scene3d`, bouchon sans elle.
type GameInstallSystem interface {
	// Candidates rend les dossiers que le système désigne pour la boutique (domain.GameStoreSteam ou
	// domain.GameStoreXbox), vérifiés ou non. Bouchon : liste vide.
	Candidates(store string) ([]string, error)
	// ValidateDeploy dit si le chemin est une racine `deploy` ; sinon l'erreur enveloppe
	// domain.ErrGameInstallInvalid. Bouchon : domain.ErrGameInstallUnavailable.
	ValidateDeploy(path string) error
}
