package handlers

import (
	"context"
	"errors"
	"strings"
	"testing"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/i18n"
	auth_platform "levelup/go-api/internal/platform/auth"
	settings_platform "levelup/go-api/internal/platform/settings"
	"levelup/go-api/internal/watcher"
)

// authRecorder note les appels à UpdateAuth ; les autres méthodes du contrôleur ne servent pas ici.
type authRecorder struct {
	watcher.DaemonController
	headers []string
}

func (r *authRecorder) UpdateAuth(h string) { r.headers = append(r.headers, h) }

func newAdoptFixture(t *testing.T) (*WatcherHandler, *auth_platform.MultiUserTokenStore, *authRecorder) {
	t.Helper()
	dir := t.TempDir()
	cfg := &config.AppConfig{RepoRoot: dir}
	rec := &authRecorder{}
	h := NewWatcherHandler(cfg, settings_platform.NewStore(dir+"/app_settings.json"), rec,
		nil, auth_platform.NewWatcherAttemptStore())
	return h, auth_platform.NewMultiUserTokenStore(cfg.WatcherTokensDir()), rec
}

func seedAdoptAccount(t *testing.T, multi *auth_platform.MultiUserTokenStore, xuid string, decision *bool) {
	t.Helper()
	if err := multi.Upsert(&auth_platform.UserTokens{XUID: xuid, Gamertag: "Joueur" + xuid, OAuthRefreshToken: "rt-" + xuid}); err != nil {
		t.Fatalf("seed %s: %v", xuid, err)
	}
	if decision != nil {
		if err := multi.SetPoolSharing(xuid, *decision, auth_platform.PoolSharingBasisUserChoice); err != nil {
			t.Fatalf("décision %s: %v", xuid, err)
		}
	}
}

func boolPtr(b bool) *bool { return &b }

// TestAdoptTrackerAccount : le flux Device Code n'adopte le compte authentifié comme tracker que
// sur un accord de mise en commun enregistré et non retiré (même règle que le démarrage). Sans
// accord : rien n'est écrit dans l'état du suivi, le démon n'est pas appelé, l'erreur est typée.
func TestAdoptTrackerAccount(t *testing.T) {
	xsts := &auth_platform.XSTSResult{Token: "x", UserHash: "h", Gamertag: "Joueur100", XUID: "100"}
	cas := []struct {
		nom      string
		seed     func(*testing.T, *auth_platform.MultiUserTokenStore)
		adoptee  bool
		wantUser string
	}{
		{"sans fichier de jetons", func(*testing.T, *auth_platform.MultiUserTokenStore) {}, false, ""},
		{"sans décision", func(t *testing.T, m *auth_platform.MultiUserTokenStore) { seedAdoptAccount(t, m, "100", nil) }, false, ""},
		{"accord retiré", func(t *testing.T, m *auth_platform.MultiUserTokenStore) {
			seedAdoptAccount(t, m, "100", boolPtr(false))
		}, false, ""},
		{"accord donné", func(t *testing.T, m *auth_platform.MultiUserTokenStore) { seedAdoptAccount(t, m, "100", boolPtr(true)) }, true, "100"},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			h, multi, rec := newAdoptFixture(t)
			c.seed(t, multi)

			err := h.adoptTrackerAccount(context.Background(), "acces", xsts)

			state, loadErr := h.tokenStore.Load()
			if loadErr != nil {
				t.Fatal(loadErr)
			}
			if c.adoptee {
				if err != nil {
					t.Fatalf("erreur inattendue : %v", err)
				}
				if state.XSTSXUID != c.wantUser || len(rec.headers) != 1 {
					t.Fatalf("compte non adopté : état %+v, appels au démon %d", state, len(rec.headers))
				}
				return
			}
			if !errors.Is(err, errPoolConsentRequired) {
				t.Fatalf("erreur = %v, attendu errPoolConsentRequired", err)
			}
			if state.XSTSXUID != "" || state.XSTSToken != "" || state.AccessToken != "" {
				t.Fatalf("l'état du suivi a été écrit sans accord : %+v", state)
			}
			if len(rec.headers) != 0 {
				t.Fatalf("UpdateAuth appelé sans accord (%d fois)", len(rec.headers))
			}
		})
	}
}

// TestHandleGetAuthStatus_RefusFauteDAccord : une tentative refusée faute d'accord porte son code et un
// message dans la langue de la requête, qui dit où donner l'accord.
func TestHandleGetAuthStatus_RefusFauteDAccord(t *testing.T) {
	h, _, _ := newAdoptFixture(t)
	attempt, _ := h.attempts.GetOrCreate()
	h.attempts.Update(attempt.AttemptID, func(a *auth_platform.WatcherAttempt) {
		a.Status = auth_platform.AttemptStatusFailed
		a.ErrorCode = errCodePoolConsentRequired
	})

	for loc, want := range map[i18n.Locale]string{
		"fr": "Synchronisation",
		"en": "Synchronization",
	} {
		out, err := h.handleGetAuthStatus(i18n.WithContext(context.Background(), loc), &watcherAuthStatusInput{AttemptID: attempt.AttemptID})
		if err != nil {
			t.Fatal(err)
		}
		if out.Body.ErrorCode != errCodePoolConsentRequired {
			t.Fatalf("[%s] code = %q", loc, out.Body.ErrorCode)
		}
		if !strings.Contains(out.Body.Message, want) {
			t.Fatalf("[%s] message = %q, attendu une mention de l'onglet %q", loc, out.Body.Message, want)
		}
	}
}
