package main

import (
	"errors"
	"log/slog"
	"sort"

	"levelup/go-api/internal/platform/auth"
)

// trackerAdoption dit comment le suivi de présence a choisi son compte « tracker » dans le magasin
// multi-utilisateur quand son propre état (watcher_tokens.json) est vide.
type trackerAdoption int

const (
	// trackerNone : aucun compte utilisable, le suivi ne démarre pas.
	trackerNone trackerAdoption = iota
	// trackerValidXSTS : un compte porte un XSTS encore valide, repris tel quel.
	trackerValidXSTS
	// trackerRefreshable : aucun XSTS valide, mais un compte a un refresh token et a consenti à la mise
	// en commun ; seule son identité est reprise, le rafraîchissement du démarrage obtient le reste.
	trackerRefreshable
)

// adoptTracker choisit le compte qui sert de tracker au suivi de présence, dans l'ordre des xuid pour
// qu'un même magasin donne toujours le même choix.
//
// Invariant : aucun compte n'est choisi sans consentement enregistré et non retiré à la mise en commun
// (ADR 0038, amendement du 2026-12-06) : le tracker interroge la présence de tous les joueurs suivis
// avec le jeton de ce compte. Un XSTS valide passe d'abord, puis un compte rafraîchissable. Sans ce
// second cas, un poste dont le XSTS rangé a expiré (le cas ordinaire au démarrage de l'application de
// bureau, qui n'a pas de watcher_tokens.json) ne démarrait jamais le suivi.
func adoptTracker(all map[string]*auth.UserTokens) (*auth.StoredTokens, trackerAdoption) {
	xuids := make([]string, 0, len(all))
	for xuid := range all {
		xuids = append(xuids, xuid)
	}
	sort.Strings(xuids)

	for _, xuid := range xuids {
		ut := all[xuid]
		if ut == nil || !ut.SharesWithPool() || !ut.IsXSTSValid(0) {
			continue
		}
		return &auth.StoredTokens{
			XSTSToken:      ut.XSTSToken,
			XSTSUserHash:   ut.XSTSUserHash,
			XSTSGamertag:   ut.Gamertag,
			XSTSXUID:       ut.XUID,
			XSTSExpiresAt:  ut.XSTSExpiresAt,
			AccessToken:    ut.AccessToken,
			OAuthExpiresAt: ut.OAuthExpiresAt,
		}, trackerValidXSTS
	}
	for _, xuid := range xuids {
		ut := all[xuid]
		if ut == nil || ut.OAuthRefreshToken == "" || ut.Gamertag == "" || !ut.SharesWithPool() {
			continue
		}
		return &auth.StoredTokens{XSTSGamertag: ut.Gamertag, XSTSXUID: ut.XUID}, trackerRefreshable
	}
	return nil, trackerNone
}

// trackerConsent dit si l'état rangé du tracker désigne un compte qui consent encore.
//
// Invariants :
//   - le compte se désigne par le xuid de l'état, jamais par gamertag (deux fichiers de jetons
//     peuvent partager un gamertag) ; un état sans xuid ne désigne aucun compte ;
//   - le consentement est lu dans le fichier de jetons du compte au moment de l'appel, jamais dans
//     une copie gardée par l'état : un retrait entre deux démarrages est vu ;
//   - sans fichier ou sans décision, la réponse est non (aucune décision vaut refus, ADR 0038) ;
//     un fichier qui ne se lit pas rend une ERREUR, jamais un non : l'appelant ne doit pas y voir un
//     refus (il n'efface pas l'état).
func trackerConsent(state *auth.StoredTokens, multi *auth.MultiUserTokenStore) (bool, error) {
	if state == nil || state.XSTSXUID == "" {
		return false, nil
	}
	granted, err := multi.PoolConsent(state.XSTSXUID)
	if errors.Is(err, auth.ErrUserTokensNotFound) {
		return false, nil
	}
	return granted, err
}

// logNoTracker dit pourquoi aucun compte n'a été repris comme tracker : un compte connecté qui n'a
// pas d'accord de mise en commun n'est pas un jeton expiré, et le journal les distingue.
func logNoTracker(all map[string]*auth.UserTokens) {
	for _, ut := range all {
		if ut != nil && ut.OAuthRefreshToken != "" && !ut.SharesWithPool() {
			slog.Warn("watcher: accord de mise en commun manquant, aucun compte connecté n'a donné son accord, daemon désactivé",
				"hint", "l'accord se donne dans les réglages (onglet Synchronisation), effet au prochain démarrage du serveur")
			return
		}
	}
	slog.Info("watcher: aucun compte connecté utilisable comme tracker, daemon désactivé",
		"hint", "connecter un compte Xbox (SSO) ou `go run ./cmd/token-capture/ <GT>`")
}
