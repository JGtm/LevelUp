package main

import (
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
// Un XSTS valide passe d'abord. Sinon, un compte rafraîchissable n'est retenu que s'il a consenti à la
// mise en commun (ADR 0038) : le tracker interroge la présence de tous les joueurs suivis avec ses
// jetons. Sans ce second cas, un poste dont le XSTS rangé a expiré (le cas ordinaire au démarrage de
// l'application de bureau, qui n'a pas de watcher_tokens.json) ne démarrait jamais le suivi.
func adoptTracker(all map[string]*auth.UserTokens) (*auth.StoredTokens, trackerAdoption) {
	xuids := make([]string, 0, len(all))
	for xuid := range all {
		xuids = append(xuids, xuid)
	}
	sort.Strings(xuids)

	for _, xuid := range xuids {
		ut := all[xuid]
		if ut == nil || !ut.IsXSTSValid(0) {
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
