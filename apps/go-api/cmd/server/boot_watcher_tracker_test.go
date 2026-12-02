package main

import (
	"testing"
	"time"

	"levelup/go-api/internal/platform/auth"
)

func TestAdoptTracker(t *testing.T) {
	now := time.Now()
	consent := &auth.PoolSharing{Granted: true, DecidedAt: now}
	refuse := &auth.PoolSharing{Granted: false, DecidedAt: now}
	valide := func(xuid, gt string) *auth.UserTokens {
		return &auth.UserTokens{XUID: xuid, Gamertag: gt, XSTSToken: "x", XSTSUserHash: "h",
			XSTSExpiresAt: now.Add(time.Hour)}
	}
	perime := func(xuid, gt, rt string, ps *auth.PoolSharing) *auth.UserTokens {
		return &auth.UserTokens{XUID: xuid, Gamertag: gt, XSTSToken: "x", XSTSExpiresAt: now.Add(-time.Hour),
			OAuthRefreshToken: rt, PoolSharing: ps}
	}

	cas := []struct {
		nom      string
		all      map[string]*auth.UserTokens
		wantHow  trackerAdoption
		wantXUID string
	}{
		{"magasin vide", nil, trackerNone, ""},
		{"XSTS valide prioritaire sur un compte rafraîchissable", map[string]*auth.UserTokens{
			"1": perime("1", "a", "rt", consent), "2": valide("2", "b")}, trackerValidXSTS, "2"},
		{"XSTS périmé et refresh token consentant : identité reprise", map[string]*auth.UserTokens{
			"1": perime("1", "a", "rt", consent)}, trackerRefreshable, "1"},
		{"sans consentement : rien", map[string]*auth.UserTokens{
			"1": perime("1", "a", "rt", refuse), "2": perime("2", "b", "rt", nil)}, trackerNone, ""},
		{"sans refresh token : rien", map[string]*auth.UserTokens{
			"1": perime("1", "a", "", consent)}, trackerNone, ""},
		{"choix stable : plus petit xuid", map[string]*auth.UserTokens{
			"9": perime("9", "z", "rt", consent), "3": perime("3", "c", "rt", consent)}, trackerRefreshable, "3"},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			got, how := adoptTracker(c.all)
			if how != c.wantHow {
				t.Fatalf("adoption = %d, attendu %d", how, c.wantHow)
			}
			if c.wantHow == trackerNone {
				if got != nil {
					t.Fatalf("aucun tracker attendu, reçu %+v", got)
				}
				return
			}
			if got.XSTSXUID != c.wantXUID || got.XSTSGamertag == "" {
				t.Fatalf("tracker = %q/%q, attendu le xuid %q", got.XSTSXUID, got.XSTSGamertag, c.wantXUID)
			}
			if c.wantHow == trackerRefreshable && (got.XSTSToken != "" || got.AccessToken != "") {
				t.Fatal("un tracker à rafraîchir ne porte aucun jeton")
			}
		})
	}
}
