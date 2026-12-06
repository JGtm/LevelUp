// Package handlers_test — settings_replay_3d_test.go : le réglage « Rejeu 3D » (clé `replay_3d` du PATCH) :
// refus hors capacité, états, plafond, chemins, installation du jeu vérifiée par le service, application à
// chaud du dossier, et GET /settings/replay-3d.
package handlers_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/platform/jobs"
	settings_platform "levelup/go-api/internal/platform/settings"
)

// fauxJeu valide les seuls dossiers de `valides` ; il rend la même erreur qu'un vrai dossier invalide.
type fauxJeu struct{ valides map[string]bool }

func (f fauxJeu) Search(_ context.Context, store string) (domain.GameInstallSearchResult, error) {
	return domain.GameInstallSearchResult{Store: store, Candidates: []string{}}, nil
}

func (f fauxJeu) ValidateDeploy(path string) error {
	if f.valides[path] {
		return nil
	}
	return fmt.Errorf("%w : %q", domain.ErrGameInstallInvalid, path)
}

var gameInstallCaps = config.DeploymentCapabilities{UseGameInstall: true, EditSettings: true}

// newReplay3DFixture : un routeur de réglages avec un faux service d'installation du jeu.
func newReplay3DFixture(t *testing.T, caps config.DeploymentCapabilities, valides ...string) (desktopFixture, string) {
	t.Helper()
	t.Cleanup(titlePkg.ResetReplay3DRuntime)
	titlePkg.ResetReplay3DRuntime()
	root := t.TempDir()
	cfg := &config.AppConfig{RepoRoot: root, DBProfilesPath: filepath.Join(root, "db_profiles.json")}
	cfg.Capabilities = caps
	store := settings_platform.NewStore(filepath.Join(root, "app_settings.json"))
	jeu := fauxJeu{valides: map[string]bool{}}
	for _, v := range valides {
		jeu.valides[v] = true
	}
	h := handlers.NewSettingsHandler(cfg, store, jobs.NewStore(filepath.Join(root, "jobs.json")), &mockMediaIndexer{}).
		WithGameInstall(jeu).WithSceneCompiled(true)
	r := chi.NewRouter()
	h.Mount(r)
	return desktopFixture{r: r, store: store}, root
}

func (f desktopFixture) status(t *testing.T) domain.Replay3DStatus {
	t.Helper()
	w := f.get(t, "/settings/replay-3d")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /settings/replay-3d : %d %s", w.Code, w.Body.String())
	}
	var st domain.Replay3DStatus
	if err := json.Unmarshal(w.Body.Bytes(), &st); err != nil {
		t.Fatalf("réponse illisible : %v : %s", err, w.Body.String())
	}
	return st
}

func TestReplay3D_EtatParDefaut(t *testing.T) {
	f, root := newReplay3DFixture(t, gameInstallCaps)
	st := f.status(t)
	if st.State != domain.Replay3DStateNotAsked || st.Deploy != "" || st.CacheCap != domain.Replay3DDefaultCapBytes || st.GameFound {
		t.Errorf("défauts = %+v", st)
	}
	if want := filepath.Join(root, "data", "cache", "replay3d"); st.DefaultDir != want || titlePkg.NewPathResolver(root).Replay3DRoot() != want {
		t.Errorf("dossier par défaut = %q, dossier effectif = %q, attendu %q", st.DefaultDir, titlePkg.NewPathResolver(root).Replay3DRoot(), want)
	}
	if !st.SceneCompiled {
		t.Errorf("scene_compilee = false, attendu le drapeau du câblage")
	}
}

func TestReplay3D_RefuseHorsCapacite(t *testing.T) {
	f, _ := newReplay3DFixture(t, config.DeploymentCapabilities{EditSettings: true})
	w := f.patch(t, map[string]any{"replay_3d": map[string]any{"etat": "refuse"}})
	if w.Code != http.StatusBadRequest || dataErrCode(t, w.Body.String()) != "replay_3d_not_offered" {
		t.Fatalf("hébergé : %d %s, attendu 400 replay_3d_not_offered", w.Code, w.Body.String())
	}
	if cfg, _ := f.store.Load(); cfg.Replay3D.State != domain.Replay3DStateNotAsked {
		t.Errorf("rien ne doit être écrit : %+v", cfg.Replay3D)
	}
}

func TestReplay3D_PasMaintenantEcritRefuseSansJeu(t *testing.T) {
	f, _ := newReplay3DFixture(t, gameInstallCaps)
	w := f.patch(t, map[string]any{"replay_3d": map[string]any{"etat": "refuse"}})
	if w.Code != http.StatusOK {
		t.Fatalf("« Pas maintenant » : %d %s", w.Code, w.Body.String())
	}
	if st := f.status(t); st.State != domain.Replay3DStateRefused {
		t.Errorf("état = %q, attendu refuse", st.State)
	}
}

func TestReplay3D_ActiveAvecUneInstallationValide(t *testing.T) {
	jeu := filepath.Join(t.TempDir(), "deploy")
	f, _ := newReplay3DFixture(t, gameInstallCaps, jeu)
	w := f.patch(t, map[string]any{"replay_3d": map[string]any{"etat": "actif", "deploy": jeu}})
	if w.Code != http.StatusOK {
		t.Fatalf("activation : %d %s", w.Code, w.Body.String())
	}
	st := f.status(t)
	if st.State != domain.Replay3DStateActive || st.Deploy != jeu || !st.GameFound {
		t.Errorf("état après activation = %+v", st)
	}
	// Une écriture partielle ne touche pas aux clés absentes.
	if w := f.patch(t, map[string]any{"replay_3d": map[string]any{"plafond_cache": 5 << 30}}); w.Code != http.StatusOK {
		t.Fatalf("plafond : %d %s", w.Code, w.Body.String())
	}
	if st := f.status(t); st.State != domain.Replay3DStateActive || st.Deploy != jeu || st.CacheCap != 5<<30 {
		t.Errorf("après le plafond = %+v : l'état et le jeu doivent rester", st)
	}
}

func TestReplay3D_Refus400(t *testing.T) {
	valide := filepath.Join(t.TempDir(), "deploy")
	f, _ := newReplay3DFixture(t, gameInstallCaps, valide)
	autre := filepath.Join(t.TempDir(), "autre")
	for _, c := range []struct {
		nom  string
		body map[string]any
		code string
	}{
		{"état inconnu", map[string]any{"etat": "peut-etre"}, "replay_3d_state_invalid"},
		{"plafond sous 1 Go", map[string]any{"plafond_cache": 1000}, "replay_3d_cap_invalid"},
		{"activer sans jeu", map[string]any{"etat": "actif"}, "replay_3d_deploy_required"},
		{"jeu relatif", map[string]any{"deploy": "relatif/deploy"}, "replay_3d_not_absolute"},
		{"dossier relatif", map[string]any{"dossier": "relatif/3d"}, "replay_3d_not_absolute"},
		{"dossier qui n'est pas le jeu", map[string]any{"deploy": autre}, "replay_3d_deploy_invalid"},
		{"activer avec un faux jeu", map[string]any{"etat": "actif", "deploy": autre}, "replay_3d_deploy_invalid"},
	} {
		w := f.patch(t, map[string]any{"replay_3d": c.body})
		if w.Code != http.StatusBadRequest || dataErrCode(t, w.Body.String()) != c.code {
			t.Errorf("%s : %d %s, attendu 400 %s", c.nom, w.Code, w.Body.String(), c.code)
		}
	}
	if st := f.status(t); st.State != domain.Replay3DStateNotAsked || st.Deploy != "" {
		t.Errorf("un refus n'écrit rien : %+v", st)
	}
}

func TestReplay3D_DossierPrisACHaud(t *testing.T) {
	f, root := newReplay3DFixture(t, gameInstallCaps)
	effectif := func() string { return titlePkg.NewPathResolver(root).Replay3DRoot() }
	cible := filepath.Join(t.TempDir(), "fichiers3d")
	if w := f.patch(t, map[string]any{"replay_3d": map[string]any{"dossier": cible}}); w.Code != http.StatusOK {
		t.Fatalf("dossier : %d %s", w.Code, w.Body.String())
	}
	if st := f.status(t); st.Dir != cible || effectif() != cible {
		t.Errorf("dossier = %q, effectif = %q, attendu %q (sans redémarrage)", st.Dir, effectif(), cible)
	}
	if w := f.patch(t, map[string]any{"replay_3d": map[string]any{"dossier": ""}}); w.Code != http.StatusOK {
		t.Fatalf("retour au défaut : %d %s", w.Code, w.Body.String())
	}
	if st := f.status(t); effectif() != st.DefaultDir {
		t.Errorf("effectif = %q, attendu le défaut %q", effectif(), st.DefaultDir)
	}
}

func TestReplay3D_JeuEnregistreDisparu(t *testing.T) {
	jeu := filepath.Join(t.TempDir(), "deploy")
	f, _ := newReplay3DFixture(t, gameInstallCaps) // le faux service ne connaît aucun dossier
	cfg, _ := f.store.Load()
	cfg.Replay3D.State, cfg.Replay3D.Deploy = domain.Replay3DStateActive, jeu
	if err := f.store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	if st := f.status(t); st.Deploy != jeu || st.GameFound {
		t.Errorf("jeu désinstallé : %+v, attendu jeu_trouve=false et le chemin conservé", st)
	}
}

// Sans service branché, un chemin du jeu ne peut pas être jugé : 503, rien n'est écrit.
func TestReplay3D_ServiceNonBranche(t *testing.T) {
	root := t.TempDir()
	cfg := &config.AppConfig{RepoRoot: root, DBProfilesPath: filepath.Join(root, "db_profiles.json")}
	cfg.Capabilities = gameInstallCaps
	store := settings_platform.NewStore(filepath.Join(root, "app_settings.json"))
	h := handlers.NewSettingsHandler(cfg, store, jobs.NewStore(filepath.Join(root, "jobs.json")), &mockMediaIndexer{})
	r := chi.NewRouter()
	h.Mount(r)
	f := desktopFixture{r: r, store: store}
	w := f.patch(t, map[string]any{"replay_3d": map[string]any{"deploy": filepath.Join(root, "deploy")}})
	if w.Code != http.StatusServiceUnavailable || dataErrCode(t, w.Body.String()) != "replay_3d_unavailable" {
		t.Errorf("%d %s, attendu 503 replay_3d_unavailable", w.Code, w.Body.String())
	}
}

// Un dossier 3D qui englobe les données du serveur ferait emporter les bases par le déplacement : le réglage le
// refuse, dans chaque langue, et n'écrit rien. Le dossier par défaut, sous les données, reste permis.
func TestReplay3D_RefuseUnDossierQuiEnglobeLesDonnees(t *testing.T) {
	f, root := newReplay3DFixture(t, gameInstallCaps)
	pr := titlePkg.NewPathResolver(root)
	for _, c := range []struct{ nom, dossier string }{
		{"le parent des données", root},
		{"la racine de données", pr.Roots().Data},
		{"le dossier d'état", pr.Replay3DStateDir()},
		{"au-dessus des données", filepath.Dir(root)},
	} {
		w := f.patch(t, map[string]any{"replay_3d": map[string]any{"dossier": c.dossier}})
		if w.Code != http.StatusBadRequest || dataErrCode(t, w.Body.String()) != "replay_3d_dir_protected" {
			t.Errorf("%s : %d %s, attendu 400 replay_3d_dir_protected", c.nom, w.Code, w.Body.String())
		}
	}
	if st := f.status(t); st.Dir != "" {
		t.Errorf("un refus n'écrit rien : dossier = %q", st.Dir)
	}
	defaut := pr.Roots().DefaultReplay3DRoot()
	if w := f.patch(t, map[string]any{"replay_3d": map[string]any{"dossier": defaut}}); w.Code != http.StatusOK {
		t.Errorf("le dossier par défaut doit rester permis : %d %s", w.Code, w.Body.String())
	}
}

// Hors bureau, la route des réglages 3D n'existe pas (comme les autres routes de la capacité UseGameInstall) et
// aucune réponse de réglages ne porte un chemin du serveur : ni le dossier enregistré, ni le dossier de jeu, ni la
// racine du dépôt.
func TestReplay3D_RouteAbsenteHorsBureauSansChemin(t *testing.T) {
	f, root := newReplay3DFixture(t, config.DeploymentCapabilities{EditSettings: true})
	secrets := []string{"D:/secret/dossier3d", "D:/secret/jeu", root, "replay3d"}
	if _, err := f.store.Update(func(s *settings_platform.AppSettings) error {
		s.Replay3D.Dir = secrets[0]
		s.Replay3D.Deploy = secrets[1]
		return nil
	}); err != nil {
		t.Fatalf("préparation du réglage : %v", err)
	}
	for _, path := range []string{"/settings/replay-3d", "/settings"} {
		w := f.get(t, path)
		if path == "/settings/replay-3d" && w.Code != http.StatusNotFound {
			t.Errorf("GET %s hors bureau = %d, attendu 404 (route absente) : %s", path, w.Code, w.Body.String())
		}
		for _, s := range secrets {
			if strings.Contains(w.Body.String(), s) {
				t.Errorf("GET %s hors bureau sert %q : %s", path, s, w.Body.String())
			}
		}
	}
}
