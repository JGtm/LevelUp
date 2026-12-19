package config

import (
	"path/filepath"
	"testing"

	"levelup/go-api/internal/platform/auth/tokencipher"
)

// restaurerChiffreur remet le chiffreur du processus à `plain` après un chargement desktop.
func restaurerChiffreur(t *testing.T) {
	t.Helper()
	t.Cleanup(func() { tokencipher.InstallProcess(tokencipher.Plain()) })
}

func TestLoadDesktopTool_ProfilBureauEtRacineDeDonnees(t *testing.T) {
	restaurerChiffreur(t)
	data := filepath.Join(t.TempDir(), "donnees")
	t.Setenv(EnvDataDir, data)
	t.Setenv("LEVELUP_DEMO_MODE", "")

	cfg, err := LoadDesktopTool()
	if err != nil {
		t.Fatalf("LoadDesktopTool: %v", err)
	}
	if cfg.Deployment != DeploymentDesktop {
		t.Errorf("profil = %q, attendu %q", cfg.Deployment, DeploymentDesktop)
	}
	if !cfg.Capabilities.TokenVault {
		t.Error("la capacité TokenVault manque : les jetons du bureau resteraient illisibles")
	}
	if got := cfg.Roots().Data; got != data {
		t.Errorf("racine de données = %q, attendu %q", got, data)
	}
}

func TestLoadDesktopTool_RacineParDefautSousLocalAppData(t *testing.T) {
	restaurerChiffreur(t)
	local := t.TempDir()
	t.Setenv(EnvDataDir, "")
	t.Setenv("LOCALAPPDATA", local)
	t.Setenv("LEVELUP_DEMO_MODE", "")

	cfg, err := LoadDesktopTool()
	if err != nil {
		t.Fatalf("LoadDesktopTool: %v", err)
	}
	if want := filepath.Join(local, DesktopDataDirName); cfg.Roots().Data != want {
		t.Errorf("racine de données = %q, attendu %q", cfg.Roots().Data, want)
	}
}

func TestLoadDesktopTool_SansRacineIntrouvable(t *testing.T) {
	restaurerChiffreur(t)
	t.Setenv(EnvDataDir, "")
	t.Setenv("LOCALAPPDATA", "")
	if _, err := LoadDesktopTool(); err == nil {
		t.Fatal("aucune erreur sans racine de données du bureau")
	}
}

// Sans --bureau, la CLI charge par Load : jamais le profil desktop ni le coffre.
func TestLoad_NeSelectionnePasLeProfilBureau(t *testing.T) {
	restaurerChiffreur(t)
	t.Setenv(EnvDataDir, filepath.Join(t.TempDir(), "donnees"))
	t.Setenv("LEVELUP_DEMO_MODE", "")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Deployment == DeploymentDesktop || cfg.Capabilities.TokenVault {
		t.Errorf("Load a pris le profil %q (TokenVault=%v)", cfg.Deployment, cfg.Capabilities.TokenVault)
	}
}
