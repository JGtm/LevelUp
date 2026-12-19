package title

// roots.go — les TROIS RACINES du programme (ADR 0008, amendement « two roots »).
//
//   - Resources : ce qui accompagne le programme, en lecture seule par convention (config/,
//     static/, build web, référentiel du rejeu data/titles/{slug}/reference/, metadata-prebuilt.zip).
//   - Data : tout ce que le programme crée ou modifie (bases, sessions, auth, caches, sauvegardes,
//     overlays générés).
//   - Logs : les journaux.
//
// Par défaut Data vaut <Resources>/data et Logs <Resources>/logs : c'est la disposition d'un
// checkout, byte-identique à celle d'avant les trois racines. La résolution depuis
// l'environnement se fait UNE fois, dans internal/config (qui importe ce paquet, pas l'inverse) ;
// ce paquet ne lit aucune variable d'environnement.

import (
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
)

// Roots réunit les trois racines résolues.
type Roots struct {
	Resources string
	Data      string
	Logs      string
	// DataSet : la racine de données a été posée explicitement (LEVELUP_DATA_DIR). Seul effet :
	// db_profiles.json, app_settings.json et .env.local vivent en tête de Data au lieu de la
	// tête de Resources (amendement A-3).
	DataSet bool
	// FilmArchive : dossier de l'archive des films (setting `film_archive_dir`, lot L14), chemin
	// absolu ; vide = <Data>/cache, la disposition d'avant le réglage. Cf. FilmArchiveDir.
	FilmArchive string
	// Replay3D : dossier des fichiers 3D du rejeu (réglage `replay_3d.dossier`), chemin absolu ; vide =
	// <Data>/cache/replay3d. Cf. Replay3DRoot.
	Replay3D string
	// ReplayArtifacts : dossier PARTAGÉ des rejeux 2D (réglage `replay_artifacts_dir`), chemin absolu ;
	// vide = <Data>/cache/replays, la disposition d'avant le réglage. Cf. ReplayArtifactsDir.
	ReplayArtifacts string
	// ReplayLayers : nom du dossier d'empreinte des couches du décodeur courant (`replayshare.Fingerprint`),
	// posé par internal/config ; ce paquet ne connaît pas le décodeur. Sans effet quand ReplayArtifacts est vide.
	ReplayLayers string
}

// DefaultRoots rend les racines d'un checkout enraciné en resources.
func DefaultRoots(resources string) Roots {
	return Roots{
		Resources: resources,
		Data:      filepath.Join(resources, "data"),
		Logs:      filepath.Join(resources, "logs"),
	}
}

// StateFilesDir rend le dossier de db_profiles.json, app_settings.json et .env.local : la tête
// de Data quand la racine de données est explicite, la tête de Resources sinon.
func (r Roots) StateFilesDir() string {
	if r.DataSet {
		return r.Data
	}
	return r.Resources
}

// withDefaults complète les racines vides à partir de Resources.
func (r Roots) withDefaults() Roots {
	def := DefaultRoots(r.Resources)
	if r.Data == "" {
		r.Data = def.Data
	}
	if r.Logs == "" {
		r.Logs = def.Logs
	}
	return r
}

// SameRoot dit si a et b désignent le même dossier (comparaison lexicale après nettoyage,
// insensible à la casse sous Windows).
func SameRoot(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// NewPathResolverRoots crée un PathResolver à racines explicites. Les racines Data et Logs
// vides se complètent à partir de Resources.
func NewPathResolverRoots(roots Roots, registry ...*Registry) *PathResolver {
	return newPathResolver(roots.withDefaults(), registry)
}

// Roots rend les trois racines du résolveur.
func (p *PathResolver) Roots() Roots { return p.roots }

// ResourcesRoot rend la racine des ressources livrées avec le programme.
func (p *PathResolver) ResourcesRoot() string { return p.roots.Resources }

// Replay3DRoot rend le dossier des fichiers 3D du rejeu (cf. la méthode de [Roots]).
func (p *PathResolver) Replay3DRoot() string { return p.roots.Replay3DRoot() }

// Replay3DStateDir rend le dossier d'état du rejeu 3D PROPRE à ce serveur : sa file de préparation et son index,
// qui ne se partagent pas avec un autre serveur ouvert sur le même dossier des fichiers 3D (cf. la méthode de [Roots]).
func (p *PathResolver) Replay3DStateDir() string { return p.roots.Replay3DStateDir() }

// FilmArchiveDir rend la racine de l'ARCHIVE DES FILMS : le dossier qui contient `film_chunks/` ET
// `film_manifests/` (l'unité d'archive est le film, ADR 0045 D-12). Le réglage `film_archive_dir`
// la pose ; sans lui c'est la racine du cache applicatif (<Data>/cache), exactement le chemin
// d'avant le réglage. Les faits décodés (`film_facts`) et les artefacts de rejeu restent sous
// CacheRootDir : ils se refont du film, l'archive ne se refait pas.
//
// Le résolveur ne sait rien de `libs/film/filmcache` : la disposition interne de l'archive (les
// deux sous-dossiers) n'est déclarée que là, et cette méthode ne rend que sa racine.
func (p *PathResolver) FilmArchiveDir() string { return p.roots.FilmArchiveDir() }

// FilmArchiveDir rend la racine de l'archive des films de ces racines (cf. la méthode du résolveur).
func (r Roots) FilmArchiveDir() string {
	if o := filmArchiveRuntime.Load(); o != nil {
		if *o == "" {
			return r.DefaultFilmArchiveDir()
		}
		return *o
	}
	if r.FilmArchive != "" {
		return r.FilmArchive
	}
	return r.DefaultFilmArchiveDir()
}

// Replay3DRoot rend le dossier des fichiers 3D de ces racines : le réglage `replay_3d.dossier`, pris à chaud
// par [SetReplay3DRuntime] ou lu au démarrage, sinon [Roots.DefaultReplay3DRoot].
func (r Roots) Replay3DRoot() string {
	if o := replay3DRuntime.Load(); o != nil {
		if *o == "" {
			return r.DefaultReplay3DRoot()
		}
		return *o
	}
	if r.Replay3D != "" {
		return r.Replay3D
	}
	return r.DefaultReplay3DRoot()
}

// DefaultReplay3DRoot rend l'emplacement des fichiers 3D sans réglage : <Data>/cache/replay3d.
func (r Roots) DefaultReplay3DRoot() string { return filepath.Join(r.Data, "cache", "replay3d") }

// Replay3DStateDir rend le dossier d'état du rejeu 3D de ces racines : <Data>/replay3d-state. Il vit sous la racine
// de données du serveur, jamais dans le dossier des fichiers 3D, que deux serveurs peuvent partager : la file des
// demandes et l'index des matchs sont ceux de CE serveur.
func (r Roots) Replay3DStateDir() string { return filepath.Join(r.Data, "replay3d-state") }

// replay3DRuntime : le dossier des fichiers 3D posé À CHAUD par les réglages, même mécanisme que
// filmArchiveRuntime. Vide (pointeur non nul, chaîne vide) = emplacement par défaut.
var replay3DRuntime atomic.Pointer[string]

// SetReplay3DRuntime pose le dossier des fichiers 3D pour la vie du processus ("" = défaut). Le réglage
// `replay_3d.dossier` est enregistré par l'appelant : au démarrage suivant, c'est lui qui fait foi.
func SetReplay3DRuntime(dir string) { replay3DRuntime.Store(&dir) }

// ResetReplay3DRuntime retire la valeur posée à chaud (tests).
func ResetReplay3DRuntime() { replay3DRuntime.Store(nil) }

// filmArchiveRuntime : le dossier de l'archive posé À CHAUD par les réglages (lot L14, revue
// adversariale). Une archive VIDE peut changer d'emplacement sans redémarrage — c'est le cas de
// l'assistant de premier lancement, avant la première synchronisation : sans cela, les films de
// cette synchronisation iraient dans l'ancien dossier et ne seraient plus trouvés au démarrage
// suivant. Même mécanisme que les racines du processus : une variable de processus que lit chaque
// résolveur, ancienne comme nouvelle. Vide (pointeur non nul, chaîne vide) = emplacement par défaut.
var filmArchiveRuntime atomic.Pointer[string]

// SetFilmArchiveRuntime pose le dossier de l'archive pour la vie du processus ("" = défaut). Le
// réglage `film_archive_dir` est enregistré par l'appelant : au démarrage suivant, c'est lui qui
// fait foi et cette valeur lui est égale.
func SetFilmArchiveRuntime(dir string) { filmArchiveRuntime.Store(&dir) }

// ResetFilmArchiveRuntime retire la valeur posée à chaud (tests).
func ResetFilmArchiveRuntime() { filmArchiveRuntime.Store(nil) }

// DefaultFilmArchiveDir rend l'emplacement de l'archive sans réglage : la racine du cache
// applicatif, là où `film_chunks/` et `film_manifests/` ont toujours vécu.
func (r Roots) DefaultFilmArchiveDir() string { return filepath.Join(r.Data, "cache") }

// ReplayArtifactsDir rend le dossier des rejeux 2D d'un titre. Sans réglage `replay_artifacts_dir`
// c'est <Data>/cache/replays/<titre>, exactement le chemin d'avant le réglage. Avec le réglage, les
// rejeux se rangent sous <dossier>/<titre>/<empreinte des couches> : deux versions du décodeur
// qui partagent le dossier ne s'écrasent pas.
func (r Roots) ReplayArtifactsDir(titleSlug string) string {
	if r.ReplayArtifacts == "" {
		return filepath.Join(r.Data, "cache", "replays", titleSlug)
	}
	return filepath.Join(r.ReplayArtifacts, titleSlug, r.replayLayersDir())
}

// replayLayersDir rend le dossier d'empreinte ; une empreinte non posée (racines montées sans
// internal/config) donne un dossier nommé qui ne se confond avec aucune empreinte réelle.
func (r Roots) replayLayersDir() string {
	if r.ReplayLayers == "" {
		return "couches-inconnues"
	}
	return r.ReplayLayers
}

// ReplayArtifactsSharedRoot rend le dossier partagé des rejeux 2D, "" quand le réglage est vide.
func (p *PathResolver) ReplayArtifactsSharedRoot() string { return p.roots.ReplayArtifacts }

// ReplayLayersDir rend le nom du dossier d'empreinte courant (cf. [Roots.ReplayLayers]).
func (p *PathResolver) ReplayLayersDir() string { return p.roots.replayLayersDir() }

// DataRoot rend la racine des données écrites par le programme.
func (p *PathResolver) DataRoot() string { return p.roots.Data }

// LogsRoot rend la racine des journaux.
func (p *PathResolver) LogsRoot() string { return p.roots.Logs }

// processRoots : les racines du processus, installées par internal/config à sa résolution.
//
// PONT TRANSITOIRE. Une centaine de services reçoivent une racine nue (`repoRoot string`) et
// bâtissent eux-mêmes leur PathResolver ; tant qu'ils ne reçoivent pas le résolveur, une
// racine de données distincte ne leur parviendrait pas. NewPathResolver(racine) rend donc les
// racines du processus quand `racine` est la racine de ressources installée, et DefaultRoots
// sinon. Retrait : quand l'allowlist du garde-rail archlint/repo_root_readers_test.go est vide.
var processRoots atomic.Pointer[Roots]

// InstallProcessRoots enregistre les racines du processus (appelé par internal/config).
func InstallProcessRoots(r Roots) {
	r = r.withDefaults()
	processRoots.Store(&r)
}

// ResetProcessRoots retire les racines du processus (tests).
func ResetProcessRoots() { processRoots.Store(nil) }

// rootsFor rend les racines d'un NewPathResolver(repoRoot) : celles du processus si repoRoot en
// est la racine de ressources, la disposition par défaut sinon.
func rootsFor(repoRoot string) Roots {
	if p := processRoots.Load(); p != nil && SameRoot(p.Resources, repoRoot) {
		return *p
	}
	return DefaultRoots(repoRoot)
}

// --- Ressources et overlays : où vit chaque famille (amendement A-2) ---

// referenceDir rend le dossier de RÉFÉRENCE d'un titre (catalogues de cartes, profils de film,
// énergie des équipements) : une ressource livrée avec le programme, lue seulement. Sa forme
// relative `data/titles/{slug}/reference` est conservée sous la racine de ressources pour
// qu'un arbre livré et un checkout se ressemblent ; il n'est PAS sous Data.
func (p *PathResolver) referenceDir(titleSlug string) string {
	return filepath.Join(p.roots.Resources, "data", "titles", titleSlug, "reference")
}

// generatedReferenceDir rend le dossier des overlays que le RUNTIME écrit à côté du référentiel
// (cartes rattrapées au fetch d'un film) : de la donnée, donc sous Data, même s'il porte la
// forme `reference/generated` du référentiel qu'il complète.
func (p *PathResolver) generatedReferenceDir(titleSlug string) string {
	return filepath.Join(p.TitleDataDir(titleSlug), "reference", "generated")
}

// PrebuiltMetadataZipPath rend l'archive de la base metadata pré-construite d'un titre, livrée
// avec le programme et extraite vers MetadataDBPath au premier démarrage. Ressource.
// Ex: data/titles/halo_infinite/warehouse/metadata-prebuilt.zip (sous la racine de ressources)
func (p *PathResolver) PrebuiltMetadataZipPath(titleSlug string) string {
	return filepath.Join(p.roots.Resources, "data", "titles", titleSlug, "warehouse", "metadata-prebuilt.zip")
}
