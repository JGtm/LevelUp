package service

// bootstrap_capabilities_profile_test.go — /bootstrap publie les capacités du profil de
// déploiement (ADR 0044 D-3, lot L10.2) sans rien changer aux neuf capacités d'avant : pour
// chaque combinaison LEVELUP_ENV x LEVELUP_DEMO_MODE x LEVELUP_AUTH_MODE, elles valent ce que
// valait la formule d'avant le profil (témoin T3).

import (
	"fmt"
	"strings"
	"testing"

	"levelup/go-api/internal/authz"
	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
)

// capacitesAvantLeProfil : la formule d'avant L10, recopiée à la main (cfg.DemoMode, authz.Enforced).
func capacitesAvantLeProfil(demo bool, authMode string, mediaEnabled bool) domain.CapabilityMap {
	return domain.CapabilityMap{
		CanReadLocalData:    true,
		CanRunSync:          !demo,
		CanUseLiveHalo:      !demo,
		CanManageSettings:   true,
		CanResetMediaIndex:  true,
		CanViewMedia:        mediaEnabled,
		CanSelfProvision:    !authz.Enforced(demo, authMode),
		CanStartInitialSync: !demo,
		CanManageInstance:   true,
	}
}

func chargerPourBootstrap(t *testing.T, launchMode, env, demo, auth string) *config.AppConfig {
	t.Helper()
	t.Setenv("LEVELUP_REPO_ROOT", t.TempDir())
	t.Setenv("LEVELUP_ENV", env)
	t.Setenv("LEVELUP_DEMO_MODE", demo)
	t.Setenv("LEVELUP_AUTH_MODE", auth)
	t.Setenv("LEVELUP_API_HOST", "")
	cfg, err := config.LoadServer(launchMode)
	if err != nil {
		t.Fatalf("LoadServer : %v", err)
	}
	return cfg
}

// neufCapacites remet à zéro les capacités du profil pour comparer les neuf d'avant.
func neufCapacites(c domain.CapabilityMap) domain.CapabilityMap {
	return domain.CapabilityMap{
		CanReadLocalData: c.CanReadLocalData, CanRunSync: c.CanRunSync, CanUseLiveHalo: c.CanUseLiveHalo,
		CanManageSettings: c.CanManageSettings, CanResetMediaIndex: c.CanResetMediaIndex,
		CanViewMedia: c.CanViewMedia, CanSelfProvision: c.CanSelfProvision,
		CanStartInitialSync: c.CanStartInitialSync, CanManageInstance: c.CanManageInstance,
	}
}

func TestBuildCapabilities_CombinaisonsActuellesInchangees(t *testing.T) {
	for _, env := range []string{"", "development", "production"} {
		for _, demo := range []string{"", "true"} {
			for _, auth := range []string{"", "none", "password", "xbox"} {
				t.Run(fmt.Sprintf("env=%q/demo=%q/auth=%q", env, demo, auth), func(t *testing.T) {
					cfg := chargerPourBootstrap(t, config.LaunchModeDefault, env, demo, auth)
					caps := buildCapabilities(cfg, map[string]interface{}{}, false)
					want := capacitesAvantLeProfil(demo == "true", cfg.AuthMode, true)
					if got := neufCapacites(caps); got != want {
						t.Errorf("neuf capacités d'avant changées :\n got %+v\nwant %+v", got, want)
					}
					if caps.Deployment != string(cfg.Deployment) || caps.Deployment == "" {
						t.Errorf("deployment = %q, attendu le nom du profil %q", caps.Deployment, cfg.Deployment)
					}
					c := cfg.Capabilities
					if caps.CanUseAccounts != c.UseAccounts || caps.CanSignInWithXbox != c.SignInWithXbox ||
						caps.CanPoolTokens != c.PoolTokens || caps.CanEditSettings != c.EditSettings ||
						caps.CanUploadMedia != c.UploadMedia || caps.CanUseRestic != c.UseResticBackup ||
						caps.CanKeepMediaSources != c.KeepMediaSources ||
						caps.CanRevealFilesInExplorer != c.RevealFilesInExplorer ||
						caps.CanTrashMediaSources != c.TrashMediaSources ||
						caps.CanPickFolder != c.PickFolder ||
						caps.CanUseGameInstall != c.UseGameInstall {
						t.Errorf("capacités du profil non recopiées : %+v pour %+v", caps, c)
					}
				})
			}
		}
	}
}

// TestBuildCapabilities_Desktop : l'utilisateur seul garde la synchro, les profils et la
// création de profil (aucune propriété à appliquer) ; ni compte, ni mise en commun, ni sauvegarde.
func TestBuildCapabilities_Desktop(t *testing.T) {
	cfg := chargerPourBootstrap(t, config.LaunchModeDesktop, "production", "", "xbox")
	caps := buildCapabilities(cfg, map[string]interface{}{}, false)
	want := capacitesAvantLeProfil(false, "none", true)
	if got := neufCapacites(caps); got != want {
		t.Errorf("neuf capacités en desktop :\n got %+v\nwant %+v", got, want)
	}
	if caps.Deployment != "desktop" || caps.CanUseAccounts || caps.CanPoolTokens || caps.CanUseRestic ||
		caps.CanUseDiscord || !caps.CanUpdateApp || caps.CanOfferWindowsDownload || !caps.CanUseCompactChrome ||
		!caps.CanKeepMediaSources || !caps.CanRevealFilesInExplorer || !caps.CanTrashMediaSources || !caps.CanPickFolder || !caps.CanUseGameInstall {
		t.Errorf("capacités desktop inattendues : %+v", caps)
	}
}

// TestBootstrap_AuthModePublieSansDesktop : le contrat d'API garde none, password, xbox — le mode
// dérivé desktop se publie none.
func TestBootstrap_AuthModePublieSansDesktop(t *testing.T) {
	cfg := chargerPourBootstrap(t, config.LaunchModeDesktop, "", "", "")
	if got := cfg.PublishedAuthMode(); got != "none" || strings.Contains(got, "desktop") {
		t.Errorf("auth_mode publié = %q, attendu none", got)
	}
	cfg = chargerPourBootstrap(t, config.LaunchModeDefault, "", "", "xbox")
	if got := cfg.PublishedAuthMode(); got != "xbox" {
		t.Errorf("auth_mode publié = %q, attendu xbox", got)
	}
}

// TestBuildCapabilities_ChromeDeBureauSeulementEnDesktop : la capacité de chrome compact et la
// section app_info (version, racine des données) ne sortent que du profil desktop ; les trois
// autres profils ne publient ni l'une ni l'autre (une instance hébergée ne donne pas le chemin
// de ses données).
func TestBuildCapabilities_ChromeDeBureauSeulementEnDesktop(t *testing.T) {
	cas := []struct {
		nom        string
		launch     string
		env        string
		demo       string
		wantChrome bool
	}{
		{"hosted", config.LaunchModeDefault, "production", "", false},
		{"dev", config.LaunchModeDefault, "", "", false},
		{"demo", config.LaunchModeDefault, "", "true", false},
		{"desktop", config.LaunchModeDesktop, "", "", true},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			cfg := chargerPourBootstrap(t, c.launch, c.env, c.demo, "")
			cfg.AppVersion = "9.8.7"
			if got := buildCapabilities(cfg, map[string]interface{}{}, false).CanUseCompactChrome; got != c.wantChrome {
				t.Errorf("can_use_compact_chrome = %v, attendu %v", got, c.wantChrome)
			}
			info := buildAppInfo(cfg)
			if (info != nil) != c.wantChrome {
				t.Fatalf("app_info publié = %v, attendu %v", info != nil, c.wantChrome)
			}
			if info != nil && (info.Version != "9.8.7" || info.DataRoot != cfg.Roots().Data || info.DataRoot == "") {
				t.Errorf("app_info = %+v, attendu version 9.8.7 et la racine des données %q", info, cfg.Roots().Data)
			}
		})
	}
}

// TestBuildCapabilities_ConnexionNavigateurEtComparaisonDeComptes : la connexion par le navigateur
// n'est offerte que par le profil desktop ; la comparaison de comptes l'est partout SAUF en desktop
// (un seul compte suivi).
func TestBuildCapabilities_ConnexionNavigateurEtComparaisonDeComptes(t *testing.T) {
	cas := []struct {
		nom         string
		launch      string
		env         string
		demo        string
		wantBrowser bool
		wantCompare bool
	}{
		{"hosted", config.LaunchModeDefault, "production", "", false, true},
		{"dev", config.LaunchModeDefault, "", "", false, true},
		{"demo", config.LaunchModeDefault, "", "true", false, true},
		{"desktop", config.LaunchModeDesktop, "", "", true, false},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			cfg := chargerPourBootstrap(t, c.launch, c.env, c.demo, "")
			caps := buildCapabilities(cfg, map[string]interface{}{}, false)
			if caps.CanLoginViaBrowser != c.wantBrowser || caps.CanCompareAccounts != c.wantCompare {
				t.Errorf("can_login_via_browser = %v, can_compare_accounts = %v ; attendu %v, %v",
					caps.CanLoginViaBrowser, caps.CanCompareAccounts, c.wantBrowser, c.wantCompare)
			}
		})
	}
}

// TestBuildCapabilities_IntegrationDuPoste : détection du jeu, intégration de la coquille et tâche
// planifiée ne sont offertes que par le profil desktop (un navigateur n'a ni processus de jeu à
// sonder ni zone de notification).
func TestBuildCapabilities_IntegrationDuPoste(t *testing.T) {
	cas := []struct {
		nom    string
		launch string
		env    string
		demo   string
		want   bool
	}{
		{"hosted", config.LaunchModeDefault, "production", "", false},
		{"dev", config.LaunchModeDefault, "", "", false},
		{"demo", config.LaunchModeDefault, "", "true", false},
		{"desktop", config.LaunchModeDesktop, "", "", true},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			cfg := chargerPourBootstrap(t, c.launch, c.env, c.demo, "")
			caps := buildCapabilities(cfg, map[string]interface{}{}, false)
			if caps.CanWatchGameProcess != c.want || caps.CanIntegrateShell != c.want || caps.CanScheduleRefresh != c.want {
				t.Errorf("can_watch_game_process = %v, can_integrate_shell = %v, can_schedule_refresh = %v ; attendu %v",
					caps.CanWatchGameProcess, caps.CanIntegrateShell, caps.CanScheduleRefresh, c.want)
			}
		})
	}
}

// TestBuildCapabilities_CapacitesMediaSeulementEnDesktop : conserver les originaux, ouvrir
// l'explorateur et utiliser la Corbeille ne s'offrent que sur le profil desktop.
func TestBuildCapabilities_CapacitesMediaSeulementEnDesktop(t *testing.T) {
	cas := []struct {
		nom    string
		launch string
		env    string
		demo   string
		want   bool
	}{
		{"hosted", config.LaunchModeDefault, "production", "", false},
		{"dev", config.LaunchModeDefault, "", "", false},
		{"demo", config.LaunchModeDefault, "", "true", false},
		{"desktop", config.LaunchModeDesktop, "", "", true},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			caps := buildCapabilities(chargerPourBootstrap(t, c.launch, c.env, c.demo, ""), map[string]interface{}{}, false)
			if caps.CanKeepMediaSources != c.want || caps.CanRevealFilesInExplorer != c.want ||
				caps.CanTrashMediaSources != c.want {
				t.Errorf("capacités média = keep:%v reveal:%v trash:%v, attendu %v partout",
					caps.CanKeepMediaSources, caps.CanRevealFilesInExplorer, caps.CanTrashMediaSources, c.want)
			}
		})
	}
}

// TestBuildCapabilities_ChoixDeDossierSeulementEnDesktop : la boîte « Parcourir » demandée à la
// coquille n'existe que sur le profil desktop (un navigateur n'a pas ce pont).
func TestBuildCapabilities_ChoixDeDossierSeulementEnDesktop(t *testing.T) {
	cas := []struct {
		nom    string
		launch string
		env    string
		demo   string
		want   bool
	}{
		{"hosted", config.LaunchModeDefault, "production", "", false},
		{"dev", config.LaunchModeDefault, "", "", false},
		{"demo", config.LaunchModeDefault, "", "true", false},
		{"desktop", config.LaunchModeDesktop, "", "", true},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			caps := buildCapabilities(chargerPourBootstrap(t, c.launch, c.env, c.demo, ""), map[string]interface{}{}, false)
			if caps.CanPickFolder != c.want {
				t.Errorf("can_pick_folder = %v, attendu %v", caps.CanPickFolder, c.want)
			}
		})
	}
}

// TestBuildCapabilities_GenerationDeRejeuSelonPlacementEtTitre : la génération à la demande d'un rejeu s'offre
// sur le bureau et le poste de développement, et seulement quand le titre courant sait fabriquer un rejeu.
func TestBuildCapabilities_GenerationDeRejeuSelonPlacementEtTitre(t *testing.T) {
	cas := []struct {
		nom       string
		launch    string
		env       string
		demo      string
		avecRejeu bool
		want      bool
	}{
		{"hosted avec titre", config.LaunchModeDefault, "production", "", true, false},
		{"demo avec titre", config.LaunchModeDefault, "", "true", true, false},
		{"dev avec titre", config.LaunchModeDefault, "", "", true, true},
		{"desktop avec titre", config.LaunchModeDesktop, "", "", true, true},
		{"dev sans titre", config.LaunchModeDefault, "", "", false, false},
		{"desktop sans titre", config.LaunchModeDesktop, "", "", false, false},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			cfg := chargerPourBootstrap(t, c.launch, c.env, c.demo, "")
			caps := buildCapabilities(cfg, map[string]interface{}{}, c.avecRejeu)
			if caps.CanGenerateReplays != c.want {
				t.Errorf("can_generate_replays = %v, attendu %v", caps.CanGenerateReplays, c.want)
			}
		})
	}
}

// TestTitleHasReplay_SansPredicatFaux : sans prédicat injecté, aucun titre ne sait fabriquer un rejeu ; avec
// lui, la réponse suit le titre demandé.
func TestTitleHasReplay_SansPredicatFaux(t *testing.T) {
	s := &BootstrapService{}
	if s.titleHasReplay("a") {
		t.Error("sans prédicat, titleHasReplay doit être faux")
	}
	s.WithReplayArtifactTitleCheck(func(slug string) bool { return slug == "a" })
	if !s.titleHasReplay("a") || s.titleHasReplay("b") {
		t.Error("le prédicat injecté doit décider par titre")
	}
}

// TestBuildCapabilities_InstallationDuJeuSeulementEnDesktop : la recherche de l'installation locale de
// Halo Infinite n'est offerte que par le profil desktop (un serveur n'a pas le jeu installé).
func TestBuildCapabilities_InstallationDuJeuSeulementEnDesktop(t *testing.T) {
	cas := []struct {
		nom    string
		launch string
		env    string
		demo   string
		want   bool
	}{
		{"hosted", config.LaunchModeDefault, "production", "", false},
		{"dev", config.LaunchModeDefault, "", "", false},
		{"demo", config.LaunchModeDefault, "", "true", false},
		{"desktop", config.LaunchModeDesktop, "", "", true},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			caps := buildCapabilities(chargerPourBootstrap(t, c.launch, c.env, c.demo, ""), map[string]interface{}{}, false)
			if caps.CanUseGameInstall != c.want {
				t.Errorf("can_use_game_install = %v, attendu %v", caps.CanUseGameInstall, c.want)
			}
		})
	}
}

// TestReplay3DOffered_SansPredicatFaux : `can_view_replay_3d` est faux sans prédicat injecté (serveur hébergé :
// aucune scène), et suit le prédicat par titre quand il l'est.
func TestReplay3DOffered_SansPredicatFaux(t *testing.T) {
	s := &BootstrapService{}
	if s.replay3DOffered("a") {
		t.Error("sans prédicat, le rejeu 3D n'est pas offert")
	}
	s.WithReplay3DOffer(func(slug string) bool { return slug == "a" })
	if !s.replay3DOffered("a") || s.replay3DOffered("b") {
		t.Error("le prédicat injecté doit décider par titre")
	}
}

// TestClipsOffered : `can_render_clips` demande la capacité de profil (bureau seulement) ET le prédicat injecté (scène 3D
// ouverte, titre qui produit des temps forts). Sans l'un des deux, faux : l'interface n'offre aucune section « Clips ».
func TestClipsOffered(t *testing.T) {
	cas := []struct {
		nom      string
		launch   string
		env      string
		demo     string
		predicat func(string) bool
		want     bool
	}{
		{"bureau, scène ouverte, titre avec temps forts", config.LaunchModeDesktop, "", "", func(string) bool { return true }, true},
		{"bureau, scène fermée ou titre sans temps forts", config.LaunchModeDesktop, "", "", func(string) bool { return false }, false},
		{"bureau sans prédicat", config.LaunchModeDesktop, "", "", nil, false},
		{"hébergé, prédicat vrai", config.LaunchModeDefault, "production", "", func(string) bool { return true }, false},
		{"développement, prédicat vrai", config.LaunchModeDefault, "", "", func(string) bool { return true }, false},
		{"démo, prédicat vrai", config.LaunchModeDefault, "", "true", func(string) bool { return true }, false},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			s := NewBootstrapService(chargerPourBootstrap(t, c.launch, c.env, c.demo, ""), nil)
			if c.predicat != nil {
				s.WithClipsOffer(c.predicat)
			}
			if got := s.clipsOffered("halo_infinite"); got != c.want {
				t.Errorf("clipsOffered = %v, attendu %v", got, c.want)
			}
		})
	}
}

// Le prédicat de titre décide par titre : un titre sans temps forts (Halo 5) n'offre aucun clip.
func TestClipsOffered_ParTitre(t *testing.T) {
	s := NewBootstrapService(chargerPourBootstrap(t, config.LaunchModeDesktop, "", "", ""), nil).
		WithClipsOffer(func(slug string) bool { return slug == "halo_infinite" })
	if !s.clipsOffered("halo_infinite") || s.clipsOffered("halo_5") {
		t.Error("le prédicat injecté doit décider par titre")
	}
}

// TestGameInstallAsked : la question « Où est installé Halo Infinite ? » demande la capacité de profil (bureau) ET le
// prédicat de titre injecté (capacité `film.replay_3d`). Sans l'un des deux, faux : un titre sans rejeu 3D (Halo 5) ne
// porte pas la question, même au bureau.
func TestGameInstallAsked(t *testing.T) {
	cas := []struct {
		nom      string
		launch   string
		env      string
		predicat func(string) bool
		slug     string
		want     bool
	}{
		{"bureau, titre capable", config.LaunchModeDesktop, "", func(s string) bool { return s == "capable" }, "capable", true},
		{"bureau, titre sans rejeu 3D", config.LaunchModeDesktop, "", func(s string) bool { return s == "capable" }, "autre", false},
		{"bureau sans prédicat", config.LaunchModeDesktop, "", nil, "capable", false},
		{"hébergé, titre capable", config.LaunchModeDefault, "production", func(string) bool { return true }, "capable", false},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			s := NewBootstrapService(chargerPourBootstrap(t, c.launch, c.env, "", ""), nil)
			if c.predicat != nil {
				s.WithGameInstallTitle(c.predicat)
			}
			if got := s.gameInstallAsked(c.slug); got != c.want {
				t.Errorf("gameInstallAsked(%q) = %v, attendu %v", c.slug, got, c.want)
			}
		})
	}
}
