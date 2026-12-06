package config

// config_roots.go — la résolution UNIQUE des trois racines (ADR 0008, amendement « two roots »).
//
// Les racines se lisent dans l'ENVIRONNEMENT seul : un `.env.local` ne peut pas poser la racine
// dont il est lu (loadEnvLocal ignore ces quatre clés). Tout le reste du programme reçoit les
// racines par AppConfig.Roots / AppConfig.PathResolver, ou par le pont de
// title.InstallProcessRoots pour les services qui ne reçoivent qu'une racine nue.

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	title "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/replayshare"
)

// Variables d'environnement des racines. LEVELUP_REPO_ROOT reste le nom compatible de
// LEVELUP_RESOURCES_DIR, qui l'emporte quand les deux sont posées.
const (
	EnvResourcesDir = "LEVELUP_RESOURCES_DIR"
	EnvRepoRoot     = "LEVELUP_REPO_ROOT"
	EnvDataDir      = "LEVELUP_DATA_DIR"
	EnvLogsDir      = "LEVELUP_LOGS_DIR"
)

// rootEnvKeys : les clés qu'un `.env.local` n'a pas le droit de poser.
var rootEnvKeys = map[string]bool{
	EnvResourcesDir: true, EnvRepoRoot: true, EnvDataDir: true, EnvLogsDir: true,
}

// ResolveRoots lit l'environnement et rend les trois racines :
//   - Resources : LEVELUP_RESOURCES_DIR, puis LEVELUP_REPO_ROOT, puis la détection (autoDetectRepoRoot) ;
//   - Data : LEVELUP_DATA_DIR, défaut <Resources>/data ;
//   - Logs : LEVELUP_LOGS_DIR, défaut <Resources>/logs ;
//   - FilmArchive : app_settings.json:film_archive_dir (chemin absolu), défaut <Data>/cache ;
//   - Replay3D : app_settings.json:replay_3d.dossier (chemin absolu), défaut <Data>/cache/replay3d.
//   - ReplayArtifacts : app_settings.json:replay_artifacts_dir (chemin absolu), défaut <Data>/cache/replays ; avec le réglage,
//     les rejeux se rangent sous <dossier>/<titre>/<empreinte des couches> (ReplayLayers).
func ResolveRoots() title.Roots {
	resources := getEnvOrDefault(EnvResourcesDir, getEnvOrDefault(EnvRepoRoot, ""))
	if resources == "" {
		resources = autoDetectRepoRoot()
	}
	return RootsAt(resources)
}

// RootsAt rend les racines d'un parc dont la racine des ressources est donnée (outil de ligne de commande qui reçoit
// un `-repo-root`) : mêmes surcharges d'environnement et mêmes réglages que [ResolveRoots], lus dans les réglages de ce
// parc. L'archive des films de l'outil est donc celle que le serveur du parc lit.
func RootsAt(resources string) title.Roots {
	roots := title.DefaultRoots(resources)
	if v := os.Getenv(EnvDataDir); v != "" {
		roots.Data, roots.DataSet = v, true
	}
	if v := os.Getenv(EnvLogsDir); v != "" {
		roots.Logs = v
	}
	settingsPath := os.Getenv("LEVELUP_APP_SETTINGS") // même surcharge que loadStatePaths
	if settingsPath == "" {
		settingsPath = filepath.Join(roots.StateFilesDir(), "app_settings.json")
	}
	keys := settingsKeys(settingsPath)
	roots.FilmArchive = filmArchiveFromSettings(settingsPath, keys)
	roots.Replay3D = replay3DDirFromSettings(settingsPath, keys)
	roots.ReplayArtifacts = replayArtifactsFromSettings(settingsPath, keys)
	roots.ReplayLayers = replayshare.Fingerprint()
	return roots
}

// SettingFilmArchiveDir : la clé de app_settings.json qui pose l'emplacement de l'archive des
// films (setting du lot L14). Les racines sont résolues avant que le store des réglages n'existe :
// la clé se lit ici dans le JSON brut, une seule fois.
const SettingFilmArchiveDir = "film_archive_dir"

// settingsKeys lit les clés de premier niveau de app_settings.json, une seule fois pour toutes les
// racines qui en dépendent. Un fichier absent donne nil sans bruit ; un fichier illisible ou invalide
// donne nil avec un avertissement : un réglage corrompu ne doit déplacer aucune racine.
func settingsKeys(path string) map[string]json.RawMessage {
	raw, err := os.ReadFile(path) //nolint:gosec // chemin d'état du programme
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		slog.Warn("racines: app_settings.json illisible, emplacements par défaut", "file", path, "err", err)
		return nil
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(raw, &keys); err != nil {
		slog.Warn("racines: app_settings.json invalide, emplacements par défaut", "file", path, "err", err)
		return nil
	}
	return keys
}

// absoluteDir rend le dossier absolu désigné par value (la valeur JSON d'une clé), "" si la clé est
// absente, vide, illisible ou non absolue : un chemin relatif serait résolu depuis le dossier courant,
// jamais voulu. Le cas non absolu est journalisé sous le nom du réglage.
func absoluteDir(path, name string, value json.RawMessage, present bool) string {
	var dir string
	if !present || json.Unmarshal(value, &dir) != nil {
		return ""
	}
	dir = strings.TrimSpace(dir)
	if dir != "" && !filepath.IsAbs(dir) {
		slog.Warn(name+": chemin non absolu ignoré, emplacement par défaut", "file", path, name, dir)
		return ""
	}
	return dir
}

// filmArchiveFromSettings rend `film_archive_dir` (chemin absolu), "" sans la clé (disposition par défaut).
func filmArchiveFromSettings(path string, keys map[string]json.RawMessage) string {
	v, ok := keys[SettingFilmArchiveDir]
	return absoluteDir(path, SettingFilmArchiveDir, v, ok)
}

// SettingReplay3D : la clé de app_settings.json qui porte le réglage « Rejeu 3D » ; son champ `dossier`
// pose le dossier des fichiers 3D.
const SettingReplay3D = "replay_3d"

// replay3DDirFromSettings rend `replay_3d.dossier` (chemin absolu), "" sans la clé ou si l'objet est illisible.
func replay3DDirFromSettings(path string, keys map[string]json.RawMessage) string {
	v, ok := keys[SettingReplay3D]
	if !ok {
		return ""
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(v, &obj); err != nil {
		slog.Warn("replay_3d: réglage illisible, fichiers 3D à l'emplacement par défaut", "file", path, "err", err)
		return ""
	}
	d, ok := obj["dossier"]
	return absoluteDir(path, SettingReplay3D+".dossier", d, ok)
}

// Roots rend les trois racines de la configuration. Une AppConfig construite à la main (tests)
// ou dont RepoRoot a été réaffecté après le chargement retombe sur la disposition par défaut
// de RepoRoot.
func (c *AppConfig) Roots() title.Roots {
	if c.roots.Resources != "" && title.SameRoot(c.roots.Resources, c.RepoRoot) {
		return c.roots
	}
	return title.DefaultRoots(c.RepoRoot)
}

// PathResolver rend le résolveur de chemins des trois racines de la configuration.
func (c *AppConfig) PathResolver(registry ...*title.Registry) *title.PathResolver {
	return title.NewPathResolverRoots(c.Roots(), registry...)
}

// skipRootEnvKey dit si loadEnvLocal doit ignorer key ; il journalise l'ignorance.
func skipRootEnvKey(path, key string) bool {
	if !rootEnvKeys[key] {
		return false
	}
	slog.Warn("env_local: variable de racine ignorée (l'environnement du processus seul pose les racines)",
		"file", path, "key", key)
	return true
}

// InstallProcessRootsFromEnv résout les racines depuis l'environnement (ResolveRoots) et les
// installe comme racines du processus, pour un processus qui n'appelle pas Load : l'enfant de
// cuisson (-film-child), intercepté avant toute configuration. Sans cet appel, l'enfant bâtirait
// ses chemins sous la disposition par défaut de la racine de ressources et écrirait ses faits de
// film sous ResourcesRoot au lieu de DataRoot (amendement ADR 0008, A-5 et A-6).
func InstallProcessRootsFromEnv() title.Roots {
	roots := ResolveRoots()
	title.InstallProcessRoots(roots)
	return roots
}

// SettingReplayArtifactsDir : la clé de app_settings.json qui pose le dossier partagé des rejeux 2D
// (relue ici, dans le JSON brut, comme `film_archive_dir` : les racines précèdent le store des réglages).
const SettingReplayArtifactsDir = "replay_artifacts_dir"

// replayArtifactsFromSettings rend `replay_artifacts_dir` (chemin absolu), "" sans la clé (disposition par défaut).
func replayArtifactsFromSettings(path string, keys map[string]json.RawMessage) string {
	v, ok := keys[SettingReplayArtifactsDir]
	return absoluteDir(path, SettingReplayArtifactsDir, v, ok)
}
