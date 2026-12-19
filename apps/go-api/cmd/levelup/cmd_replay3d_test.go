package main

// cmd_replay3d_test.go — `levelup replay3d move` : déplacement complet, reprise, refus scène ouverte (vrai verrou de
// présence), cible non vide, adoption et retour au dossier par défaut. Chaque test travaille sur des dossiers
// temporaires : jamais sur un dossier de données réel.

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"levelup/go-api/internal/config"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/platform/filelock"
	settings_platform "levelup/go-api/internal/platform/settings"
	"levelup/go-api/internal/replay3dmove"
	"levelup/go-api/internal/scene3d"
)

func configReplay3D(t *testing.T) *config.AppConfig {
	t.Helper()
	dir := t.TempDir()
	t.Cleanup(titlePkg.ResetReplay3DRuntime)
	return &config.AppConfig{RepoRoot: dir, AppSettingsPath: filepath.Join(dir, "app_settings.json")}
}

func poserFichier3D(t *testing.T, racine, rel, contenu string) {
	t.Helper()
	p := filepath.Join(racine, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(contenu), 0o644); err != nil {
		t.Fatal(err)
	}
}

// remplirDossier3D pose un dossier 3D reconnaissable (cartes, matchs, tampon) et l'ancienne file à sa racine.
func remplirDossier3D(t *testing.T, racine string) {
	t.Helper()
	poserFichier3D(t, racine, "maps/a.glb", strings.Repeat("carte", 50))
	poserFichier3D(t, racine, "matches/m1/match.json", "{}")
	poserFichier3D(t, racine, "weapons/w.bin", "arme")
	poserFichier3D(t, racine, "levelup-format.json", `{"build_format":7,"variant_revision":3}`)
	poserFichier3D(t, racine, "levelup-queue.json", "{}")
}

func dossierRegle(t *testing.T, cfg *config.AppConfig) string {
	t.Helper()
	cur, err := settings_platform.NewStore(cfg.AppSettingsPath).Load()
	if err != nil {
		t.Fatal(err)
	}
	return cur.Replay3D.Dir
}

func presenceTenue(t *testing.T, dossier string) *filelock.Lock {
	t.Helper()
	lock, err := filelock.TryLock(filepath.Join(dossier, ".verrous", "presence-"+strings.Repeat("ab", 16)+".lock"))
	if err != nil {
		// Le dossier des verrous n'existe pas encore : on le crée, comme le ferait l'hôte.
		if mkErr := os.MkdirAll(filepath.Join(dossier, ".verrous"), 0o755); mkErr != nil {
			t.Fatal(mkErr)
		}
		lock, err = filelock.TryLock(filepath.Join(dossier, ".verrous", "presence-"+strings.Repeat("ab", 16)+".lock"))
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { _ = lock.Unlock() })
	// Garde de nommage : si le verrou de présence de la scène change de nom, ce test le dit au lieu de passer à vide.
	if tenue, err := scene3d.HostPresent(dossier); err != nil || !tenue {
		t.Fatalf("le verrou posé par le test n'est pas vu comme une scène ouverte (%v, %v) : nommage de la présence changé ?", tenue, err)
	}
	return lock
}

func TestReplay3DMove_RangeLesFichiersEtEnregistreLeDossier(t *testing.T) {
	cfg := configReplay3D(t)
	source := cfg.PathResolver().Replay3DRoot()
	remplirDossier3D(t, source)
	etat := cfg.PathResolver().Replay3DStateDir()
	poserFichier3D(t, etat, "levelup-queue.json", `{"file":"du serveur"}`)
	cible := filepath.Join(t.TempDir(), "commun")

	var out bytes.Buffer
	if err := runReplay3DTo(cfg, []string{subcmdReplay3DMove, "--to", cible}, &out); err != nil {
		t.Fatalf("replay3d move : %v\n%s", err, out.String())
	}
	for _, rel := range []string{"maps/a.glb", "matches/m1/match.json", "weapons/w.bin", "levelup-format.json"} {
		if _, err := os.Stat(filepath.Join(cible, filepath.FromSlash(rel))); err != nil {
			t.Errorf("%s absent de la cible : %v", rel, err)
		}
		if _, err := os.Stat(filepath.Join(source, filepath.FromSlash(rel))); err == nil {
			t.Errorf("%s est resté à l'origine", rel)
		}
	}
	if _, err := os.Stat(filepath.Join(cible, "levelup-queue.json")); err == nil {
		t.Error("l'ancienne file ne doit pas voyager")
	}
	if !strings.Contains(out.String(), "levelup-queue.json") {
		t.Errorf("l'ancienne file laissée à l'origine doit être signalée :\n%s", out.String())
	}
	if got := dossierRegle(t, cfg); got != cible {
		t.Fatalf("replay_3d.dossier = %q, attendu %q", got, cible)
	}
	if brut, err := os.ReadFile(filepath.Join(etat, "levelup-queue.json")); err != nil || !strings.Contains(string(brut), "du serveur") {
		t.Errorf("la file du serveur dans son dossier d'état ne doit pas bouger : %v %s", err, brut)
	}
	for _, e := range mustReadDir(t, etat) {
		if e != "levelup-queue.json" {
			t.Errorf("le dossier d'état a reçu %q", e)
		}
	}
}

func mustReadDir(t *testing.T, d string) []string {
	t.Helper()
	entrees, err := os.ReadDir(d)
	if err != nil {
		t.Fatal(err)
	}
	var noms []string
	for _, e := range entrees {
		noms = append(noms, e.Name())
	}
	return noms
}

func TestReplay3DMove_VersLEmplacementParDefaut(t *testing.T) {
	cfg := configReplay3D(t)
	custom := filepath.Join(t.TempDir(), "commun")
	titlePkg.SetReplay3DRuntime(custom) // les fichiers vivent ailleurs que par défaut
	remplirDossier3D(t, custom)
	store := settings_platform.NewStore(cfg.AppSettingsPath)
	cur, _ := store.Load()
	cur.Replay3D.Dir = custom
	if err := store.Save(cur); err != nil {
		t.Fatal(err)
	}
	defaut := cfg.PathResolver().Roots().DefaultReplay3DRoot()

	var out bytes.Buffer
	if err := runReplay3DTo(cfg, []string{subcmdReplay3DMove, "--default"}, &out); err != nil {
		t.Fatalf("replay3d move --default : %v\n%s", err, out.String())
	}
	if _, err := os.Stat(filepath.Join(defaut, "maps", "a.glb")); err != nil {
		t.Fatalf("carte absente du dossier par défaut : %v", err)
	}
	if got := dossierRegle(t, cfg); got != "" {
		t.Fatalf("replay_3d.dossier = %q, attendu vide", got)
	}
}

func TestReplay3DMove_RefuseUneSceneOuverteALOrigineEtALaCible(t *testing.T) {
	for _, ouverte := range []string{"origine", "cible"} {
		t.Run(ouverte, func(t *testing.T) {
			cfg := configReplay3D(t)
			source := cfg.PathResolver().Replay3DRoot()
			remplirDossier3D(t, source)
			cible := filepath.Join(t.TempDir(), "commun")
			if ouverte == "origine" {
				presenceTenue(t, source)
			} else {
				presenceTenue(t, cible)
			}
			err := runReplay3DTo(cfg, []string{subcmdReplay3DMove, "--to", cible}, &bytes.Buffer{})
			if !errors.Is(err, replay3dmove.ErrSceneOuverte) {
				t.Fatalf("erreur = %v, attendu ErrSceneOuverte", err)
			}
			if _, serr := os.Stat(filepath.Join(source, "maps", "a.glb")); serr != nil {
				t.Error("un déplacement refusé a touché à l'origine")
			}
			if _, serr := os.Stat(cfg.AppSettingsPath); serr == nil {
				t.Error("un déplacement refusé a écrit le réglage")
			}
		})
	}
}

func TestReplay3DMove_RefuseUneCibleNonVide(t *testing.T) {
	cfg := configReplay3D(t)
	source := cfg.PathResolver().Replay3DRoot()
	remplirDossier3D(t, source)
	plein := t.TempDir()
	poserFichier3D(t, plein, "autre.txt", "x")
	err := runReplay3DTo(cfg, []string{subcmdReplay3DMove, "--to", plein}, &bytes.Buffer{})
	if !errors.Is(err, replay3dmove.ErrCibleNonVide) {
		t.Fatalf("erreur = %v, attendu ErrCibleNonVide", err)
	}
	if _, serr := os.Stat(cfg.AppSettingsPath); serr == nil {
		t.Fatal("un déplacement refusé a écrit le réglage")
	}
}

// Un déplacement interrompu laisse son marqueur et une partie des fichiers : --resume l'achève, et sans --resume la
// cible est refusée comme non vide.
func TestReplay3DMove_ReprendUnDeplacementInterrompu(t *testing.T) {
	cfg := configReplay3D(t)
	source := cfg.PathResolver().Replay3DRoot()
	remplirDossier3D(t, source)
	cible := filepath.Join(t.TempDir(), "commun")
	poserFichier3D(t, cible, "weapons/w.bin", "arme") // déjà copié par le passage interrompu
	poserFichier3D(t, cible, ".deplacement-3d-en-cours", source)

	if err := runReplay3DTo(cfg, []string{subcmdReplay3DMove, "--to", cible}, &bytes.Buffer{}); !errors.Is(err, replay3dmove.ErrCibleNonVide) {
		t.Fatalf("sans --resume : %v, attendu ErrCibleNonVide", err)
	}
	var out bytes.Buffer
	if err := runReplay3DTo(cfg, []string{subcmdReplay3DMove, "--to", cible, "--resume"}, &out); err != nil {
		t.Fatalf("--resume : %v\n%s", err, out.String())
	}
	if _, err := os.Stat(filepath.Join(cible, "maps", "a.glb")); err != nil {
		t.Errorf("carte absente après la reprise : %v", err)
	}
	if _, err := os.Stat(filepath.Join(cible, ".deplacement-3d-en-cours")); err == nil {
		t.Error("marqueur resté après la reprise")
	}
	if got := dossierRegle(t, cfg); got != cible {
		t.Fatalf("replay_3d.dossier = %q, attendu %q", got, cible)
	}
}

func TestReplay3DMove_AdopteUnDossier3DExistantSansRienCopier(t *testing.T) {
	cfg := configReplay3D(t)
	source := cfg.PathResolver().Replay3DRoot()
	remplirDossier3D(t, source)
	commun := filepath.Join(t.TempDir(), "commun")
	remplirDossier3D(t, commun)
	var out bytes.Buffer
	if err := runReplay3DTo(cfg, []string{subcmdReplay3DMove, "--adopt", commun}, &out); err != nil {
		t.Fatalf("--adopt : %v\n%s", err, out.String())
	}
	if got := dossierRegle(t, cfg); got != commun {
		t.Fatalf("replay_3d.dossier = %q, attendu %q", got, commun)
	}
	for _, d := range []string{source, commun} {
		if _, err := os.Stat(filepath.Join(d, "maps", "a.glb")); err != nil {
			t.Errorf("une adoption ne touche à aucun dossier : %s a perdu sa carte", d)
		}
	}
}

// Adoption : le dossier commun peut être ouvert par l'autre serveur (verrou de présence tenu sur la cible), mais pas
// le dossier que ce serveur quitte.
func TestReplay3DMove_AdopterToleraLaCibleOuverteMaisPasLOrigine(t *testing.T) {
	cfg := configReplay3D(t)
	source := cfg.PathResolver().Replay3DRoot()
	remplirDossier3D(t, source)
	commun := filepath.Join(t.TempDir(), "commun")
	remplirDossier3D(t, commun)

	presenceTenue(t, source)
	err := runReplay3DTo(cfg, []string{subcmdReplay3DMove, "--adopt", commun}, &bytes.Buffer{})
	if !errors.Is(err, replay3dmove.ErrSceneOuverte) {
		t.Fatalf("origine ouverte : %v, attendu ErrSceneOuverte", err)
	}
	if _, serr := os.Stat(cfg.AppSettingsPath); serr == nil {
		t.Fatal("une adoption refusée a écrit le réglage")
	}
}

func TestReplay3DMove_AdopterAvecUneSceneOuverteSurLaCible(t *testing.T) {
	cfg := configReplay3D(t)
	remplirDossier3D(t, cfg.PathResolver().Replay3DRoot())
	commun := filepath.Join(t.TempDir(), "commun")
	remplirDossier3D(t, commun)

	presenceTenue(t, commun)
	var out bytes.Buffer
	if err := runReplay3DTo(cfg, []string{subcmdReplay3DMove, "--adopt", commun}, &out); err != nil {
		t.Fatalf("--adopt avec la cible ouverte par l'autre serveur : %v\n%s", err, out.String())
	}
	if got := dossierRegle(t, cfg); got != commun {
		t.Fatalf("replay_3d.dossier = %q, attendu %q", got, commun)
	}
}

func TestReplay3DMove_RefuseAdopterUnDossierQuelconque(t *testing.T) {
	cfg := configReplay3D(t)
	quelconque := t.TempDir()
	poserFichier3D(t, quelconque, "documents/notes.txt", "x")
	err := runReplay3DTo(cfg, []string{subcmdReplay3DMove, "--adopt", quelconque}, &bytes.Buffer{})
	if !errors.Is(err, replay3dmove.ErrDossierInconnu) {
		t.Fatalf("erreur = %v, attendu ErrDossierInconnu", err)
	}
	if _, serr := os.Stat(cfg.AppSettingsPath); serr == nil {
		t.Fatal("une adoption refusée a écrit le réglage")
	}
}

func TestReplay3DMove_Drapeaux(t *testing.T) {
	cfg := configReplay3D(t)
	if err := runReplay3DTo(cfg, nil, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "usage") {
		t.Fatalf("sans argument : %v", err)
	}
	if err := runReplay3DTo(cfg, []string{"purge"}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "inconnue") {
		t.Fatalf("sous-commande inconnue : %v", err)
	}
	for nom, args := range map[string][]string{
		"aucune cible":                 {subcmdReplay3DMove},
		"to et default":                {subcmdReplay3DMove, "--to", "X:\\a", "--default"},
		"to et adopt":                  {subcmdReplay3DMove, "--to", "X:\\a", "--adopt", "X:\\b"},
		"resume avec adopt":            {subcmdReplay3DMove, "--adopt", "X:\\b", "--resume"},
		"cible relative":               {subcmdReplay3DMove, "--to", "relatif"},
		"cible dans le dossier d'état": {subcmdReplay3DMove, "--to", filepath.Join(cfg.PathResolver().Replay3DStateDir(), "3d")},
	} {
		if err := runReplay3DTo(cfg, args, &bytes.Buffer{}); err == nil {
			t.Errorf("%s : refus attendu", nom)
		}
	}
}

// Le réglage s'écrit par le magasin des réglages (verrou, clés inconnues préservées) et ne fige pas l'ancien défaut
// d'archive sur un profil qui n'archive pas par défaut.
func TestReplay3DMove_ReglageParLeMagasinEtSansFigerLesDefauts(t *testing.T) {
	cfg := configReplay3D(t)
	cfg.Capabilities.ArchiveFilmsByDefault = false
	if err := os.WriteFile(cfg.AppSettingsPath, []byte(`{"show_records": true, "cle_inconnue": 42}`), 0o600); err != nil {
		t.Fatal(err)
	}
	remplirDossier3D(t, cfg.PathResolver().Replay3DRoot())
	cible := filepath.Join(t.TempDir(), "commun")
	if err := runReplay3DTo(cfg, []string{subcmdReplay3DMove, "--to", cible}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	octets, err := os.ReadFile(cfg.AppSettingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(octets, &raw); err != nil {
		t.Fatal(err)
	}
	if got, _ := raw["archive_films"].(bool); got {
		t.Errorf("archive_films figé à true (fichier : %s)", octets)
	}
	if raw["cle_inconnue"] != float64(42) {
		t.Errorf("une clé inconnue a été perdue (fichier : %s)", octets)
	}
	if r, _ := raw["replay_3d"].(map[string]any); r["dossier"] != cible {
		t.Errorf("replay_3d.dossier = %v (fichier : %s)", r["dossier"], octets)
	}
}
