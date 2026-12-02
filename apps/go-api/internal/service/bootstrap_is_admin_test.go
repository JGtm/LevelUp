package service

// bootstrap_is_admin_test.go : is_admin du /bootstrap suit la règle de RequireAdmin. Une instance
// sans comptes (desktop, none) n'a qu'un utilisateur, que le serveur traite en administrateur ; une
// instance à comptes publie le rôle du compte ; la démo ne donne jamais la main.

import (
	"context"
	"testing"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
)

func bootstrapIsAdmin(t *testing.T, cfg *config.AppConfig, sess *domain.SessionData) bool {
	t.Helper()
	resp, err := NewBootstrapService(cfg, &mockBootRepo{}).Build(context.Background(), sess)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return resp.IsAdmin
}

func roleSession(r domain.UserRole) *domain.SessionData {
	role := string(r)
	return &domain.SessionData{Role: &role}
}

// Le bureau (authentification dérivée, aucun compte) : l'unique utilisateur administre, avec ou
// sans session.
func TestBuild_IsAdmin_DesktopSansComptes(t *testing.T) {
	cfg := chargerPourBootstrap(t, config.LaunchModeDesktop, "", "", "")
	if cfg.Capabilities.UseAccounts {
		t.Fatal("précondition : le bureau n'a pas de comptes")
	}
	if !bootstrapIsAdmin(t, cfg, nil) {
		t.Error("is_admin = false sans session sur le bureau, attendu true")
	}
	if !bootstrapIsAdmin(t, cfg, &domain.SessionData{}) {
		t.Error("is_admin = false avec session vide sur le bureau, attendu true")
	}
}

// Authentification coupée hors bureau (instance locale none) : même règle que RequireAdmin.
func TestBuild_IsAdmin_AuthNone(t *testing.T) {
	cfg := chargerPourBootstrap(t, config.LaunchModeDefault, "", "", "none")
	if !bootstrapIsAdmin(t, cfg, nil) {
		t.Error("is_admin = false en auth none, attendu true")
	}
}

// Instance à comptes : le rôle du compte décide, sans session ou sans rôle admin = faux.
func TestBuild_IsAdmin_InstanceACompte(t *testing.T) {
	for _, auth := range []string{"password", "xbox"} {
		t.Run(auth, func(t *testing.T) {
			cfg := chargerPourBootstrap(t, config.LaunchModeDefault, "", "", auth)
			if bootstrapIsAdmin(t, cfg, nil) {
				t.Error("is_admin = true sans session sur une instance à comptes")
			}
			if bootstrapIsAdmin(t, cfg, &domain.SessionData{}) {
				t.Error("is_admin = true pour une session sans rôle")
			}
			if bootstrapIsAdmin(t, cfg, roleSession(domain.RoleUser)) {
				t.Error("is_admin = true pour le rôle user")
			}
			if !bootstrapIsAdmin(t, cfg, roleSession(domain.RoleAdmin)) {
				t.Error("is_admin = false pour le rôle admin")
			}
		})
	}
}

// Démo : jamais administrateur, même sans comptes et même avec un rôle admin en session.
func TestBuild_IsAdmin_DemoJamais(t *testing.T) {
	for _, auth := range []string{"", "none"} {
		t.Run("auth="+auth, func(t *testing.T) {
			cfg := chargerPourBootstrap(t, config.LaunchModeDefault, "", "true", auth)
			if bootstrapIsAdmin(t, cfg, nil) {
				t.Error("is_admin = true en démo sans session")
			}
			if bootstrapIsAdmin(t, cfg, &domain.SessionData{}) {
				t.Error("is_admin = true en démo avec session vide")
			}
		})
	}
}
