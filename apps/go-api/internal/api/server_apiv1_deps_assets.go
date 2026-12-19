// server_apiv1_deps_assets.go — construction des dépendances du montage /api/v1 (suite) : recherche de
// gamertags, résolveur et handlers d'assets, catalogue des saisons, assets par titre, et routes racine
// (fichiers statiques, sondes de santé, /debug/vars).
package api

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/api/middleware"
	"levelup/go-api/internal/api/wire"
	"levelup/go-api/internal/assets"
	"levelup/go-api/internal/assets/static"
	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
	titlePkg "levelup/go-api/internal/domain/title"
	halo5 "levelup/go-api/internal/games/halo_5"
	halo_games "levelup/go-api/internal/games/halo_infinite"
	"levelup/go-api/internal/games/halo_infinite/haloadapter"
	"levelup/go-api/internal/games/mappings"
	"levelup/go-api/internal/observability"
	platform_duckdb "levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/playerresolve"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service"
	"levelup/go-api/internal/worldenrich"
)

// buildGamertagSearch construit la recherche de gamertags (locale, avec repli live hors démo) ; nil sans
// lecteur partagé.
func buildGamertagSearch(cfg *config.AppConfig, reg *wire.ServiceRegistry) port.GamertagSearchService {
	var gamertagSvc port.GamertagSearchService
	// Sprint B1 commit 11a : route via cfg.SharedProvider (sharedprovider.Provider)
	// au lieu d'un OpenReadOnly direct. Élimine le dernier handle RO non-coordonné
	// qui pinnait le fichier shared pendant les swaps RW du sync engine (bug
	// latent : le handle dédié à gamertag search bloquait Provider.AcquireWriter
	// avec "Unique file handle conflict" et faisait régresser le bug Joueur90002).
	if cfg.SharedProvider != nil {
		local := platform_duckdb.NewGamertagRepo(cfg.SharedProvider)
		// Fallback live (joueur JAMAIS croisé) : résolveur PeopleHub→profil Xbox
		// construit depuis le pool de tokens (db_profiles). OFF en démo/offline (pas
		// de tokens) → recherche purement locale. Instance partagée avec
		// Explorer/Compare via reg (cache mutualisé).
		var liveResolver service.GamertagXUIDResolver
		if !cfg.DemoMode {
			if dr, derr := worldenrich.BuildDirectoryResolver(cfg); derr != nil {
				slog.Warn("directory live resolver indisponible — recherche live désactivée", "err", derr)
			} else {
				liveResolver = dr
				reg.WithLiveGamertagResolver(dr)
			}
		}
		gamertagSvc = service.NewLiveFallbackGamertagSearch(local, liveResolver)
	} else {
		slog.Warn("shared DB unavailable for gamertag search — cfg.SharedProvider nil")
	}
	return gamertagSvc
}

// buildAssetHandler construit le résolveur d'assets et son handler HTTP, et pose le résolveur sur le
// registre ; arrête le serveur (os.Exit) si le résolveur ne se construit pas.
func buildAssetHandler(serverCtx context.Context, cfg *config.AppConfig, reg *wire.ServiceRegistry,
	titleRegistry *titlePkg.Registry,
) *handlers.AssetHandler {
	// AssetHandler — couche d'abstraction unifiée (local-first → API-fallback).
	// Le resolver est créé ici pour accéder à reg.AnyPlayerTokens.
	// Il est aussi passé au wire.ServiceRegistry pour que les HaloProviders délèguent
	// le cache/fetch des définitions BP/challenges au resolver (P4/P5).
	// Fournisseur des images de carte : UNE instance pour la vie du process. Son limiteur
	// sortant est partagé par tous les clones (WithTokens), jamais recréé par requête.
	mapImageProvider := haloadapter.NewHaloProvider()
	assetCfg := assets.AssetConfig{
		CacheRootDir:  cfg.PathResolver().CacheRootDir(),
		MetaDBPath:    metadataDBPathFor(cfg),
		TokenProvider: reg.AnyPlayerTokens,
		TitleKnown:    titleRegistry.Exists,
		// Grande image et vignette de carte (KindMapHero, KindMapThumb) : octets de l'image publiée par
		// Discovery UGC, gouvernés par la capability map.derived_images du titre ; la vignette part de
		// l'image locale curée (static/maps) quand elle existe.
		MapImageBytesFetcher: mapImageBytesFetcher(reg.AnyPlayerTokens, func(t *domain.HaloTokens) mapImageSource { return mapImageProvider.WithTokens(t) }, reg.CapabilitiesForTitle),
		StaticRoot:           static.AbsRoot(cfg.PathResolver().ResourcesRoot()),
		// Versions de carte jouées : lues dans la base partagée du titre demandé (lecteur
		// du provider), elles rendent l'image de carte d'un vrai match récupérable par tous.
		PlayedMapVersions: func(ctx context.Context, titleID string, visit func(mapID, versionID string)) error {
			return platform_duckdb.ForEachPlayedMapVersion(ctx, playerresolve.SharedReaderForTitle(cfg, titleID), visit)
		},
		// Résolution d'image de carte inconnue (KindMapImage) via DiscoveryUGC.
		// Injectée ici (et non dans internal/assets) pour éviter le cycle
		// assets→halo : réutilise haloadapter.FetchAsset (→ DiscoveryAsset.ImageURL).
		// Tokens Spartan+clearance via reg.AnyPlayerTokens. Résultat caché par le
		// resolver → fetch ~1×/carte inconnue.
		MapImageURLFetcher: func(ctx context.Context, titleID, mapID, versionID string) (string, error) {
			tokens, terr := reg.AnyPlayerTokens(ctx)
			if terr != nil {
				return "", terr
			}
			a, ferr := mapImageProvider.WithTokens(tokens).FetchAsset(
				ctx, haloadapter.AssetTypeMap, titleID, mapID, versionID, "en-US")
			if ferr != nil {
				return "", ferr
			}
			if a == nil {
				return "", nil
			}
			return a.ImageURL, nil
		},
	}
	assetResolver, err := assets.New(assetCfg)
	if err != nil {
		slog.ErrorContext(serverCtx, "assets resolver non disponible — arrêt du serveur", "err", err)
		os.Exit(1)
	}
	// Porte HTTP : seule une référence reconnue par le catalogue local peut déclencher un
	// appel sortant ; un kind sans catalogue n'est récupéré que pour un appelant connecté.
	assetHandler := handlers.NewAssetHandler(assetResolver.Gate()).
		WithTrust(func(r *http.Request) bool { return middleware.IsAuthenticated(r, cfg.DemoMode, cfg.AuthMode) })
	reg.WithAssetResolver(assetResolver)
	return assetHandler
}

// wireSeasonsCatalog câble le catalogue des saisons du titre par défaut (TOML, complété par la base
// metadata quand elle est disponible).
func wireSeasonsCatalog(cfg *config.AppConfig, reg *wire.ServiceRegistry, fieldMappingsRegistry *mappings.Registry) {
	// V2 saisons — résolveur unifié (TOML + DB live + lazy fetch via Waypoint).
	// Pattern symétrique à season_pass_service : DB d'abord, fetch + persist
	// si vide, merge avec le TOML (libellés FR + display_order). Le metaDB
	// reste ouvert pour la durée du process (OpenReadWriteShared = pool
	// reference-counted, le close de cmd/server décrémente).
	if seasonsAssets, ok := fieldMappingsRegistry.GetAssets(titlePkg.DefaultSlug); ok {
		// La DB metadata est OPTIONNELLE : si elle est indisponible (verrou RW pris
		// par un autre process) ou si EnsureSeasonTables échoue, on câble quand même
		// le catalogue en TOML-seul (repo=nil → Load court-circuite DB + provider).
		// Sinon les saisons du TOML sont perdues et le breakdown « matchs par saison »
		// (Explorer) disparaît silencieusement.
		//
		// NB : seasonsRepo est typé en interface (port.MetadataRepository), PAS en
		// *MetadataRepo concret — un pointeur concret nil emballé dans une interface
		// n'est pas == nil, ce qui ferait échouer le court-circuit repo==nil du
		// catalogue (piège classique Go).
		var seasonsRepo port.MetadataRepository // nil ⇒ catalogue TOML-seul
		seasonsMetaPath := metadataDBPathFor(cfg)
		if seasonsMetaDB, err := platform_duckdb.OpenReadWriteShared(seasonsMetaPath); err != nil {
			slog.Warn("seasons_catalog_meta_db_unavailable",
				"err", err, "fallback", "static_toml_only")
		} else {
			candidateRepo := platform_duckdb.NewMetadataRepoFromDB(seasonsMetaDB)
			// Tables idempotentes : la migration peut ne pas avoir tourné encore.
			if ensureErr := candidateRepo.EnsureSeasonTables(context.Background()); ensureErr != nil {
				// Handle ouvert mais inexploitable : le fermer pour ne pas fuiter le
				// refCount du pool (cf. INCIDENT_2026-05-21). Repli en TOML-seul.
				_ = seasonsMetaDB.Close()
				slog.Warn("seasons_catalog_ensure_tables_failed",
					"err", ensureErr, "fallback", "static_toml_only")
			} else {
				// Handle RW persistant sur metadata.duckdb : le SeasonsCatalog le
				// garde pour la vie du process. Tracker pour fermeture au shutdown
				// via reg.Close(), sinon fuite de refCount (cf. INCIDENT_2026-05-21).
				reg.TrackMetadataHandle(seasonsMetaDB)
				seasonsRepo = candidateRepo
			}
		}
		// Toujours câbler le catalogue : repo nil ⇒ TOML-seul. db_wired distingue le
		// mode complet (DB fraîche + lazy fetch) du mode dégradé (TOML-seul) en prod.
		catalog := service.NewSeasonsCatalog(seasonsAssets, seasonsRepo, haloadapter.DefaultHaloProvider, slog.Default())
		reg.WithSeasonsCatalog(catalog)
		slog.Info("seasons_catalog_ready",
			"title_slug", titlePkg.DefaultSlug,
			"toml_count", len(seasonsAssets.AllOfKind("season")),
			"db_wired", seasonsRepo != nil,
		)
	}
}

// buildTitleAssetHandlers construit le handler du tiroir d'assets et celui des pictogrammes d'arme, et
// câble les résolveurs d'assets et la taxonomie des médailles par titre.
func buildTitleAssetHandlers(cfg *config.AppConfig, tr titleRuntime, titleRegistry *titlePkg.Registry,
) (*handlers.AssetMetadataHandler, *handlers.KillSourceIconsHandler) {
	titleResolver := tr.resolver
	// Assets du titre additionnel (Halo 5) chargés UNE FOIS depuis sa metadata isolée —
	// réutilisés par l'AssetMetadataHandler ET l'adapter TitleAssetURLAdapter ci-dessous
	// (K1g : supprime le double chargement metadata h5 au boot). Best-effort : nil si pas de seed.
	h5Maps, h5Weapons, h5Medals := loadTitleAssetDrawerData(
		config.MetadataDBPath(cfg, halo5.TitleSlug), halo5.TitleSlug)

	// AssetMetadataHandler (drawer) — construit hors NewRouter (K2a). nil si metadata
	// indisponible après retries (non fatal).
	assetMetaHandler := buildAssetMetadataHandler(cfg, tr.hiAssetURL, titleRegistry, h5Maps, h5Weapons, h5Medals)
	killIconsHandler := handlers.NewKillSourceIconsHandler(
		service.NewKillSourceIconService(titleResolver.AssetURL, cfg.PathResolver()))

	// Résolveurs d'assets title-aware Halo 5 (badge CSR + AssetURLAdapter + sprites
	// médailles), extraits en helper (K2a). Best-effort : nil/vide → HINF inchangé.
	wireHalo5AssetAdapters(cfg, titleResolver, h5Maps, h5Weapons, h5Medals)

	// Taxonomie des médailles par titre (catégorie/super-section fines) : chaque titre
	// enregistre sa table sous son slug dans le registre du service. Halo Infinite via
	// SpartanRecord, Halo 5 via le référentiel wiki halo.fr. Les titres non enregistrés
	// utilisent la baseline medal_type. Data-driven — jamais de gating par slug.
	service.RegisterMedalCategoryResolver(halo_games.TitleSlug, halo_games.MedalCategoryResolver{})
	service.RegisterMedalCategoryResolver(halo5.TitleSlug, halo5.MedalCategoryResolver{})

	// Masquage des médailles H5 sans nom/icône exploitables (décision V72-33, cf.
	// halo_5.GhostMedalIDs) : obtenues en match réel mais absentes du catalogue
	// officiel ET de la référence wiki communautaire.
	service.RegisterGhostMedalIDs(halo5.TitleSlug, halo5.GhostMedalIDs)
	return assetMetaHandler, killIconsHandler
}

// mountRootStaticAndHealth monte sur le routeur racine les fichiers statiques, les sondes de santé et
// /debug/vars (RequireAuth + RequireAdmin) ; rend le handler de santé, dont le détail admin se monte sous
// /admin.
func mountRootStaticAndHealth(r chi.Router, in apiV1Inputs) *handlers.HealthHandler {
	cfg, bootSvc := in.cfg, in.bootSvc
	// Fichiers statiques (images maps, médailles, armes…), sans listing de dossier.
	handlers.RegisterStaticRoutes(r, filepath.Join(cfg.RepoRoot, "static"))

	// Health check (pas de préfixe /api/v1 — sondage infrastructurel).
	//
	// P8.11 (revue 2026-04-29 axe 8 amende) : sémantique séparée
	// liveness vs readiness pour orchestrateurs K8s/LB multi-user.
	//   - /health   : Deprecated, mixte (200 si DB OK), gardé en rétrocompat.
	//   - /healthz  : liveness — process vivant, 0 I/O DB, latence < 5ms.
	//   - /readyz   : readiness — vérifie DuckDB + fs, retourne 503 si un check KO.
	// Outillage média sondé UNE fois au boot (borné : 3 execs ffmpeg) puis figé
	// dans le handler — /health ne réexécute jamais ffmpeg par requête. Rend la
	// disponibilité observable en prod malgré LEVELUP_LOG_LEVEL=warn qui masque
	// la ligne INFO du démarrage.
	mediaCtx, mediaCancel := context.WithTimeout(in.serverCtx, 5*time.Second)
	mediaStatus := inspectMediaTooling(mediaCtx).ToHealthStatus()
	mediaCancel()
	if bootSvc != nil {
		bootSvc.WithMediaH264Missing(mediaStatus.H264EncoderMissing)
	}
	healthH := handlers.NewHealthHandlerWithVersion(in.bootRepo, cfg.AppVersion).
		WithMediaTooling(mediaStatus)
	// Racine (r = routeur racine, pas /api/v1) → préfixe de document "" : les chemins
	// /health, /healthz, /readyz sont déjà absolus (WithSharedDoc → NewAPIWithConfig).
	healthH.Mount(r, humacore.WithSharedDoc(in.humaSharedConfig, "")) // /health, /healthz, /readyz (racine, Huma)

	// P8.3 (revue 2026-04-29, ADR 0009) : monitoring expvar minimal.
	// Expose /debug/vars (stdlib) avec les compteurs LevelUp publiés sous la
	// clé "levelup". Pas de Prometheus/OpenTelemetry — observability basique
	// pour multi-user. Les hot paths sont instrumentés progressivement via
	// observability.RecordDurationMS / IncCounter.
	//
	// P8.3 finalisé : protégé derrière RequireAuth + RequireAdmin (transparent
	// en mode démo / auth=none, refus 403 sinon).
	//
	// J1 (ADR 0009) : publie les sql.DBStats des pools DuckDB sous
	// "levelup"/"duckdb_pool_stats" (WaitCount/WaitDuration = contention pool).
	observability.PublishDuckDBPoolStats(func() any { return platform_duckdb.PoolStatsSnapshot() })
	// J2 : publie les bornes ressources (memory_limit/threads/pool) sous
	// "levelup"/"duckdb_budgets" — rend la config mémoire appliquée observable.
	observability.PublishDuckDBBudgets(func() any { return platform_duckdb.BudgetsSnapshot() })
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode))
		r.Use(middleware.RequireAdmin(cfg.DemoMode, cfg.AuthMode, in.users))
		r.Mount("/debug/vars", http.DefaultServeMux)
	})
	return healthH
}
