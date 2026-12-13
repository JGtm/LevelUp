package mappings

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
)

// Registry est le registre title-aware des mappings TOML chargés au boot.
//
// Construction : NewRegistry() puis LoadFromConfigDir(repoRoot, slugs...).
// Lecture : Get(slug) → FieldMappingSet, GetAssets(slug) → AssetMappingSet,
// GetOutcomes(slug) → OutcomeMappingSet.
// Une erreur de chargement pour un titre n'invalide pas les autres.
type Registry struct {
	mu             sync.RWMutex
	fields         map[string]*FieldMappingSet
	assets         map[string]*AssetMappingSet
	outcomes       map[string]*OutcomeMappingSet
	capabilities   map[string]*CapabilityMappingSet
	endpoints      map[string]*EndpointSet
	playlistLabels map[string]*PlaylistLabelSet
	regulation     map[string]*RegulationSet
	mapVariants    map[string]*MapVariantSet
	weaponNames    map[string]*WeaponNameSet
}

// NewRegistry crée un registre vide.
func NewRegistry() *Registry {
	return &Registry{
		fields:         make(map[string]*FieldMappingSet),
		assets:         make(map[string]*AssetMappingSet),
		outcomes:       make(map[string]*OutcomeMappingSet),
		capabilities:   make(map[string]*CapabilityMappingSet),
		endpoints:      make(map[string]*EndpointSet),
		playlistLabels: make(map[string]*PlaylistLabelSet),
		regulation:     make(map[string]*RegulationSet),
		mapVariants:    make(map[string]*MapVariantSet),
		weaponNames:    make(map[string]*WeaponNameSet),
	}
}

// LoadFromConfigDir charge tous les TOML mappings disponibles pour chaque slug
// fourni. fields.toml est obligatoire ; assets.toml et outcomes.toml sont
// optionnels (leur absence est silencieuse, leur présence est validée
// strictement).
//
// Retourne la liste agrégée des erreurs (une par titre/fichier) et nil si
// tout charge correctement.
func (r *Registry) LoadFromConfigDir(repoRoot string, slugs []string, logger *slog.Logger) []error {
	if logger == nil {
		logger = slog.Default()
	}
	var errs []error
	for _, slug := range slugs {
		titleDir := filepath.Join(repoRoot, "config", "titles", slug)
		mappingsDir := filepath.Join(titleDir, "mappings")

		// fields.toml — obligatoire
		fieldsPath := filepath.Join(mappingsDir, "fields.toml")
		fset, err := LoadFieldsFromFile(fieldsPath)
		if err != nil {
			// Manifeste ABSENT ≠ manifeste INVALIDE, et seul le second est une
			// anomalie. L'absence est une dégradation ATTENDUE dans une racine
			// ISOLÉE sans config/titles/ : mode démo (cmd/openapi-gen, tests de
			// contrat, fixtures). Journaliser ce cas en ERROR faisait sortir un
			// `mappings_validation_failed` à chaque `make openapi-gen` alors que la
			// validation des mappings n'a aucun sens dans ce contexte (le contrat
			// se dérive des routes, pas des TOML). L'erreur reste retournée au
			// caller : c'est lui qui décide (le validateur boot PMT-12 fait
			// fail-fast sur un titre ACTIF mal configuré).
			if errors.Is(err, fs.ErrNotExist) {
				logger.Info("mappings_absent", "title_slug", slug, "path", fieldsPath,
					"detail", "config/titles/<slug>/mappings/fields.toml introuvable — titre non configuré dans cette racine")
			} else {
				logger.Error("mappings_validation_failed", "title_slug", slug, "path", fieldsPath, "err", err)
			}
			errs = append(errs, fmt.Errorf("load fields %s: %w", slug, err))
			continue
		}
		r.mu.Lock()
		r.fields[slug] = fset
		r.mu.Unlock()
		logger.Info("mappings_loaded",
			"title_slug", slug,
			"kind", "fields",
			"fields_count", len(fset.All()),
			"schema_version", fset.SchemaVersion(),
		)

		// assets.toml — optionnel
		assetsPath := filepath.Join(mappingsDir, "assets.toml")
		if aset, loadErr := loadAssetsIfExists(assetsPath); loadErr != nil {
			logger.Error("mappings_validation_failed", "title_slug", slug, "path", assetsPath, "err", loadErr)
			errs = append(errs, fmt.Errorf("load assets %s: %w", slug, loadErr))
		} else if aset != nil {
			r.mu.Lock()
			r.assets[slug] = aset
			r.mu.Unlock()
			logger.Info("mappings_loaded",
				"title_slug", slug,
				"kind", "assets",
				"kinds_count", len(aset.Kinds()),
				"schema_version", aset.SchemaVersion(),
			)
		}

		// outcomes.toml — optionnel
		outcomesPath := filepath.Join(mappingsDir, "outcomes.toml")
		if oset, loadErr := loadOutcomesIfExists(outcomesPath); loadErr != nil {
			logger.Error("mappings_validation_failed", "title_slug", slug, "path", outcomesPath, "err", loadErr)
			errs = append(errs, fmt.Errorf("load outcomes %s: %w", slug, loadErr))
		} else if oset != nil {
			r.mu.Lock()
			r.outcomes[slug] = oset
			r.mu.Unlock()
			logger.Info("mappings_loaded",
				"title_slug", slug,
				"kind", "outcomes",
				"outcomes_count", len(oset.All()),
				"schema_version", oset.SchemaVersion(),
			)
		}

		// capabilities.toml — optionnel (Phase 1.7a)
		capsPath := filepath.Join(mappingsDir, "capabilities.toml")
		if cset, loadErr := loadCapabilitiesIfExists(capsPath); loadErr != nil {
			logger.Error("mappings_validation_failed", "title_slug", slug, "path", capsPath, "err", loadErr)
			errs = append(errs, fmt.Errorf("load capabilities %s: %w", slug, loadErr))
		} else if cset != nil {
			r.mu.Lock()
			r.capabilities[slug] = cset
			r.mu.Unlock()
			logger.Info("mappings_loaded",
				"title_slug", slug,
				"kind", "capabilities",
				"capabilities_count", len(cset.Keys()),
				"schema_version", cset.SchemaVersion(),
			)
		}

		// playlist_labels.toml — optionnel : overrides d'affichage du libellé de
		// playlist (data-driven, ex. Halo 5 « Super Fiesta Fête » → « Super Fiesta »).
		playlistLabelsPath := filepath.Join(mappingsDir, "playlist_labels.toml")
		if plset, loadErr := loadPlaylistLabelsIfExists(playlistLabelsPath); loadErr != nil {
			logger.Error("mappings_validation_failed", "title_slug", slug, "path", playlistLabelsPath, "err", loadErr)
			errs = append(errs, fmt.Errorf("load playlist_labels %s: %w", slug, loadErr))
		} else if plset != nil {
			r.mu.Lock()
			r.playlistLabels[slug] = plset
			r.mu.Unlock()
			logger.Info("mappings_loaded",
				"title_slug", slug,
				"kind", "playlist_labels",
				"overrides_count", len(plset.OverridesMap()),
				"schema_version", plset.SchemaVersion(),
			)
		}

		// regulation.toml — optionnel : temps réglementaire par game_variant_name
		// (socle du flag « Prolongation »). Fichier absent → aucun set → aucun
		// flag pour ce titre (dégradation sûre, jamais d'erreur).
		regulationPath := RegulationPath(repoRoot, slug)
		if rset, loadErr := loadRegulationIfExists(regulationPath); loadErr != nil {
			logger.Error("mappings_validation_failed", "title_slug", slug, "path", regulationPath, "err", loadErr)
			errs = append(errs, fmt.Errorf("load regulation %s: %w", slug, loadErr))
		} else if rset != nil {
			r.mu.Lock()
			r.regulation[slug] = rset
			r.mu.Unlock()
			logger.Info("mappings_loaded",
				"title_slug", slug,
				"kind", "regulation",
				"variants_count", len(rset.SecondsMap()),
				"schema_version", rset.SchemaVersion(),
			)
		}

		// map_variants.toml — optionnel : suffixes de nom qui font d'une carte la
		// variante d'une autre (filtres de cartes). Absent → aucune variante.
		mapVariantsPath := filepath.Join(mappingsDir, "map_variants.toml")
		if mvset, loadErr := loadMapVariantsIfExists(mapVariantsPath); loadErr != nil {
			logger.Error("mappings_validation_failed", "title_slug", slug, "path", mapVariantsPath, "err", loadErr)
			errs = append(errs, fmt.Errorf("load map_variants %s: %w", slug, loadErr))
		} else if mvset != nil {
			r.mu.Lock()
			r.mapVariants[slug] = mvset
			r.mu.Unlock()
			logger.Info("mappings_loaded",
				"title_slug", slug,
				"kind", "map_variants",
				"suffixes_count", len(mvset.Suffixes()),
				"schema_version", mvset.SchemaVersion(),
			)
		}

		// weapon_names.toml — optionnel : noms d'armes et liste figée des armes sans tête.
		if err := r.loadWeaponNames(slug, mappingsDir, logger); err != nil {
			errs = append(errs, err)
		}

		// constants.toml — optionnel ; section [endpoints] (MT-01). Au niveau
		// du dossier titre (pas mappings/), aligné sur le constants.toml
		// documentaire existant.
		endpointsPath := filepath.Join(titleDir, "constants.toml")
		if eset, loadErr := loadEndpointsIfExists(endpointsPath); loadErr != nil {
			logger.Error("mappings_validation_failed", "title_slug", slug, "path", endpointsPath, "err", loadErr)
			errs = append(errs, fmt.Errorf("load endpoints %s: %w", slug, loadErr))
		} else if eset != nil {
			r.mu.Lock()
			r.endpoints[slug] = eset
			r.mu.Unlock()
			logger.Info("endpoints_loaded",
				"title", slug,
				"count", len(eset.Keys()),
				"schema_version", eset.SchemaVersion(),
			)
		}
	}
	return errs
}

// loadWeaponNames charge le fichier des noms d'armes d'un titre et le range ; absent, il ne range rien.
func (r *Registry) loadWeaponNames(slug, mappingsDir string, logger *slog.Logger) error {
	path := WeaponNamesPath(mappingsDir)
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	set, err := LoadWeaponNamesFromFile(path)
	if err != nil {
		logger.Error("mappings_validation_failed", "title_slug", slug, "path", path, "err", err)
		return fmt.Errorf("load weapon_names %s: %w", slug, err)
	}
	r.mu.Lock()
	r.weaponNames[slug] = set
	r.mu.Unlock()
	logger.Info("mappings_loaded",
		"title_slug", slug,
		"kind", "weapon_names",
		"weapons_count", len(set.names),
		"without_head_declared", set.WithoutHeadDeclared(),
		"schema_version", set.SchemaVersion(),
	)
	return nil
}

func loadAssetsIfExists(path string) (*AssetMappingSet, error) {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return LoadAssetsFromFile(path)
}

func loadOutcomesIfExists(path string) (*OutcomeMappingSet, error) {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return LoadOutcomesFromFile(path)
}

func loadCapabilitiesIfExists(path string) (*CapabilityMappingSet, error) {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return LoadCapabilitiesFromFile(path)
}

func loadEndpointsIfExists(path string) (*EndpointSet, error) {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return LoadEndpointsFromFile(path)
}

func loadPlaylistLabelsIfExists(path string) (*PlaylistLabelSet, error) {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return LoadPlaylistLabelsFromFile(path)
}

func loadMapVariantsIfExists(path string) (*MapVariantSet, error) {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return LoadMapVariantsFromFile(path)
}

func loadRegulationIfExists(path string) (*RegulationSet, error) {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return LoadRegulationFromFile(path)
}

// RegulationPath rend le chemin du regulation.toml d'un titre, celui que [Registry.LoadFromConfigDir]
// lit.
func RegulationPath(repoRoot, slug string) string {
	return filepath.Join(repoRoot, "config", "titles", slug, "mappings", "regulation.toml")
}

// LoadRegulationForTitle charge le regulation.toml d'UN titre par LE chargeur du registre (meme
// chemin, meme validation, meme absence silencieuse : fichier absent -> (nil, nil)).
//
// POUR UN PROCESSUS QUI N'A PAS LE REGISTRE EN MAIN : l'ecriture du placement des vies au sync
// (`killcollector.CaptureDepuisCatalogue`, plan Emprise vies lot V2b) lit la portee du radar
// dans la MEME table que la lecture (`server_apiv1` -> `LoadFromConfigDir` -> `GetRegulation`),
// sans charger les autres manifestes du titre.
func LoadRegulationForTitle(repoRoot, slug string) (*RegulationSet, error) {
	return loadRegulationIfExists(RegulationPath(repoRoot, slug))
}

// Get retourne le FieldMappingSet d'un titre s'il a été chargé.
func (r *Registry) Get(slug string) (*FieldMappingSet, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.fields[slug]
	return v, ok
}

// GetAssets retourne l'AssetMappingSet d'un titre s'il existe.
func (r *Registry) GetAssets(slug string) (*AssetMappingSet, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.assets[slug]
	return v, ok
}

// GetOutcomes retourne l'OutcomeMappingSet d'un titre s'il existe.
func (r *Registry) GetOutcomes(slug string) (*OutcomeMappingSet, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.outcomes[slug]
	return v, ok
}

// GetCapabilities retourne le CapabilityMappingSet d'un titre s'il existe (Phase 1.7a).
func (r *Registry) GetCapabilities(slug string) (*CapabilityMappingSet, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.capabilities[slug]
	return v, ok
}

// GetEndpoints retourne l'EndpointSet d'un titre s'il a été chargé (MT-01).
func (r *Registry) GetEndpoints(slug string) (*EndpointSet, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.endpoints[slug]
	return v, ok
}

// GetPlaylistLabels retourne le PlaylistLabelSet d'un titre s'il a été chargé.
func (r *Registry) GetPlaylistLabels(slug string) (*PlaylistLabelSet, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.playlistLabels[slug]
	return v, ok
}

// GetWeaponNames retourne le WeaponNameSet d'un titre s'il a été chargé (noms d'armes et liste figée des
// armes sans tête).
func (r *Registry) GetWeaponNames(slug string) (*WeaponNameSet, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.weaponNames[slug]
	return v, ok
}

// GetMapVariants retourne le MapVariantSet d'un titre s'il a été chargé (suffixes de nom
// qui font d'une carte la variante d'une autre).
func (r *Registry) GetMapVariants(slug string) (*MapVariantSet, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.mapVariants[slug]
	return v, ok
}

// GetRegulation retourne le RegulationSet d'un titre s'il a été chargé (temps
// réglementaire par game_variant_name, socle du flag « Prolongation »).
func (r *Registry) GetRegulation(slug string) (*RegulationSet, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.regulation[slug]
	return v, ok
}

// Slugs retourne la liste des slugs avec un FieldMappingSet chargé.
func (r *Registry) Slugs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.fields))
	for s := range r.fields {
		out = append(out, s)
	}
	return out
}
