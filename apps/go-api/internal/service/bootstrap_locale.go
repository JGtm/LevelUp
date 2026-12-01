package service

import (
	"context"
	"log/slog"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
)

// demoDefaultLocale est la langue de la vitrine quand LEVELUP_DEMO_LOCALE est vide (audience
// internationale de la démo publique).
const demoDefaultLocale = "en"

// resolveBootstrapLocale rend la langue que le bootstrap sert à l'interface.
//
//   - Démo : la langue de la vitrine (demoLocale, « en » si vide), quoi que dise le compte ou
//     l'instance ; le visiteur la change à l'écran seulement, rien n'est rangé côté serveur.
//   - Instance à comptes (useAccounts) : la langue du compte connecté quand elle figure dans la liste
//     des langues (i18n.Lookup) ; un compte qui n'a jamais choisi (accountLocale vide) ou dont la
//     langue n'existe plus suit l'instance.
//   - Sinon : le réglage d'instance (instanceLang).
//
// Fonction pure : le profil de déploiement et la lecture du compte se décident chez l'appelant.
func resolveBootstrapLocale(useAccounts, demo bool, demoLocale, accountLocale, instanceLang string) string {
	if demo {
		if demoLocale == "" {
			return demoDefaultLocale
		}
		return demoLocale
	}
	if useAccounts {
		if l, ok := i18n.Lookup(accountLocale); ok {
			return string(l)
		}
	}
	return instanceLang
}

// currentUserLocale rend la langue enregistrée sur le compte connecté (domain.User.Locale), vide tant
// qu'il n'en a pas choisi. Best-effort, sur le modèle de currentUserHasPassword : pas de session, pas
// d'identifiant, pas de lookup ou compte introuvable donnent "" (la langue de l'instance prend alors le
// relais) ; l'échec de lecture est journalisé, jamais propagé.
func (s *BootstrapService) currentUserLocale(ctx context.Context, sess *domain.SessionData) string {
	if s.userLookup == nil || sess == nil || sess.Username == nil || *sess.Username == "" {
		return ""
	}
	user, err := s.userLookup.Get(*sess.Username)
	if err != nil {
		slog.DebugContext(ctx, "bootstrap: langue du compte illisible, langue d'instance servie",
			"username", *sess.Username, "err", err)
		return ""
	}
	if user == nil {
		return ""
	}
	return user.Locale
}
