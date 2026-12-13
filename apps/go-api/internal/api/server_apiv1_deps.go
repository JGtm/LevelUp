// server_apiv1_deps.go — construction des dépendances du montage /api/v1 (buildAPIV1Deps) : mappings
// TOML des titres, registre de services, adapters par titre, Prestige et magasins. Les assets, la santé
// et le monitoring vivent dans server_apiv1_deps_assets.go.
package api

import (
	"context"
	"log/slog"
	"os"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/wire"
	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	halo_games "levelup/go-api/internal/games/halo_infinite"
	"levelup/go-api/internal/games/mappings"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/ops"
	auth_platform "levelup/go-api/internal/platform/auth"
	platform_duckdb "levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/friendstore"
	"levelup/go-api/internal/platform/groupstore"
	jobs_platform "levelup/go-api/internal/platform/jobs"
	session_platform "levelup/go-api/internal/platform/session"
	settings_platform "levelup/go-api/internal/platform/settings"
	"levelup/go-api/internal/platform/userstore"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/scheduler"
	"levelup/go-api/internal/service"
	"levelup/go-api/internal/watcher"
	"levelup/go-api/pkg/duckdbbackup"
)

// apiV1Inputs regroupe les entrées de buildAPIV1Deps (portée NewRouter).
type apiV1Inputs struct {
	serverCtx         context.Context
	cfg               *config.AppConfig
	bootRepo          port.BootstrapRepository
	bootSvc           *service.BootstrapService
	daemon            watcher.DaemonController
	tokenProvider     auth_platform.TokenProvider
	autoSyncScheduler *scheduler.AutoSyncScheduler
	backupScheduler   *duckdbbackup.Scheduler
	groupStore        *groupstore.GroupStore
	friendStore       *friendstore.FriendStore
	sessionStore      *session_platform.Store
	attemptStore      *auth_platform.AttemptStore
	settingsStore     *settings_platform.Store
	jobStore          *jobs_platform.Store
	users             *userstore.Store
	invites           *userstore.InviteStore
	titleRegistry     *titlePkg.Registry
	humaSharedConfig  huma.Config
}

// inspectMediaTooling : la sonde de l'outillage média du démarrage ; variable pour qu'un test pose un
// verdict (ex. sans encodeur H.264) sans dépendre du ffmpeg du poste.
var inspectMediaTooling = ops.InspectMediaTooling

// buildAPIV1Deps construit, dans un ordre fixe, les services et handlers que mountAPIV1 consomme, et
// monte sur r les routes racine qui en dépendent (fichiers statiques, sondes de santé, /debug/vars).
func buildAPIV1Deps(r chi.Router, in apiV1Inputs) apiV1Deps {
	cfg, titleRegistry := in.cfg, in.titleRegistry
	fieldMappingsRegistry, multiTitleSlugs := loadFieldMappings(cfg, titleRegistry)
	wireDefaultTitleResolvers(fieldMappingsRegistry)
	validateRequiredTitleTOML(in.serverCtx, cfg, titleRegistry)

	// Phase B multi-titres : resolver d adapters par titre + catalogues de rang
	// (extraits en buildTitleRuntime, K2a).
	tr := buildTitleRuntime(in.serverCtx, cfg, titleRegistry, fieldMappingsRegistry)

	// P8.3 (revue 2026-04-29, ADR 0009) : error_tracker.Middleware retiré.
	// L'alerting Discord 500 / taux d'erreur n'est pas souhaité (commentaire
	// explicite en code). Code mort supprimé pour éliminer la confusion.

	reg := newAPIV1ServiceRegistry(in, tr, fieldMappingsRegistry, loadTitleMappingTables(fieldMappingsRegistry, multiTitleSlugs))
	registerTitleDataAdapters(reg, tr, titleRegistry, fieldMappingsRegistry)
	prestigeBundle := buildPrestigeBundle(cfg, reg)
	authStore := wireRegistryStores(in, reg)
	gamertagSvc := buildGamertagSearch(cfg, reg)
	assetHandler := buildAssetHandler(in.serverCtx, cfg, reg, titleRegistry)
	wireSeasonsCatalog(cfg, reg, fieldMappingsRegistry)
	assetMetaHandler, killIconsHandler := buildTitleAssetHandlers(cfg, tr, titleRegistry)
	healthH := mountRootStaticAndHealth(r, in)

	// PR 4 (fix routing OAuth) — Le redirect_uri Azure pointe sur le chemin racine

	return apiV1Deps{
		cfg:                   cfg,
		bootSvc:               in.bootSvc,
		reg:                   reg,
		fieldMappingsRegistry: fieldMappingsRegistry,
		attemptStore:          in.attemptStore,
		users:                 in.users,
		invites:               in.invites,
		sessionStore:          in.sessionStore,
		tokenProvider:         in.tokenProvider,
		groupStore:            in.groupStore,
		friendStore:           in.friendStore,
		settingsStore:         in.settingsStore,
		assetHandler:          assetHandler,
		assetMetaHandler:      assetMetaHandler,
		killIconsHandler:      killIconsHandler,
		gamertagSvc:           gamertagSvc,
		prestigeBundle:        prestigeBundle,
		serverCtx:             in.serverCtx,
		daemon:                in.daemon,
		autoSyncScheduler:     in.autoSyncScheduler,
		authStore:             authStore,
		jobStore:              in.jobStore,
		titleRegistry:         titleRegistry,
		backupScheduler:       in.backupScheduler,
		healthHandler:         healthH,
		humaSharedConfig:      in.humaSharedConfig,
	}
}

// loadFieldMappings charge les mappings TOML des titres non archivés (le titre par défaut si aucun) ; rend
// le registre et la liste des slugs chargés.
func loadFieldMappings(cfg *config.AppConfig, titleRegistry *titlePkg.Registry) (*mappings.Registry, []string) {
	fieldMappingsRegistry := mappings.NewRegistry()
	nonArchived := titleRegistry.NonArchived()
	multiTitleSlugs := make([]string, 0, len(nonArchived))
	for _, td := range nonArchived {
		multiTitleSlugs = append(multiTitleSlugs, td.Slug)
	}
	if len(multiTitleSlugs) == 0 {
		multiTitleSlugs = []string{titlePkg.DefaultSlug}
	}
	for _, err := range fieldMappingsRegistry.LoadFromConfigDir(cfg.RepoRoot, multiTitleSlugs, slog.Default()) {
		slog.Warn("field_mappings_load_warning", "err", err)
	}
	return fieldMappingsRegistry, multiTitleSlugs
}

// wireDefaultTitleResolvers câble les résolveurs partagés d'hosts d'ingestion et d'issues sur les mappings.
func wireDefaultTitleResolvers(fieldMappingsRegistry *mappings.Registry) {
	// PMT-1 / MT-01 : câble le resolver d'hosts d'ingestion title-aware partagé.
	// Les clients d'ingestion (sync HaloAPIClient, haloadapter.Provider,
	// assets) routent désormais via [endpoints] de constants.toml (fallback const
	// Halo byte-identique pour halo_infinite).
	games.SetDefaultEndpointResolver(games.NewMappingsEndpointResolver(fieldMappingsRegistry, titlePkg.DefaultSlug))

	// PMT-5 / MT-06 : câble le resolver d'issues (outcome) title-aware partagé. Les
	// repos platform/duckdb bâtissent leurs agrégats wins/losses/draws via
	// [outcomes].raw_code (fallback littéral `outcome = N` byte-identique pour Halo).
	games.SetDefaultOutcomeResolver(games.NewMappingsOutcomeResolver(fieldMappingsRegistry, titlePkg.DefaultSlug))
}

// validateRequiredTitleTOML arrête le serveur (os.Exit) quand un titre ACTIF n'a pas ses mappings TOML
// requis ; hors démo seulement.
func validateRequiredTitleTOML(serverCtx context.Context, cfg *config.AppConfig, titleRegistry *titlePkg.Registry) {
	// PMT-12 / MT-21 : validateur boot des mappings TOML requis. Le required-set
	// est dérivé des capabilities du titre (RequiredTOMLFor). Un titre ACTIF à
	// moitié configuré fait fail-fast (os.Exit) ; un coming_soon/archived est
	// loggé mais non bloquant (il n'est de toute façon pas servable, cf. gate
	// RequireActiveTitle/PMT-8). Skip en DemoMode (tests/démo : repoRoot sans
	// config TOML, cf. buildTestRouter).
	if !cfg.DemoMode {
		for _, td := range titleRegistry.All() {
			errs := mappings.ValidateRequiredTOML(cfg.RepoRoot, td)
			if len(errs) == 0 {
				continue
			}
			for _, e := range errs {
				if m, ok := e.(mappings.MissingRequiredTOML); ok {
					slog.ErrorContext(serverCtx, "required_toml_missing",
						"title", td.Slug, "path", m.Path, "required_by", m.RequiredBy)
				} else {
					slog.ErrorContext(serverCtx, "required_toml_missing", "title", td.Slug, "err", e)
				}
			}
			if td.IsActive() {
				slog.ErrorContext(serverCtx, "boot_validation_failed", "title", td.Slug, "errors_count", len(errs))
				os.Exit(1)
			}
		}
	}
}

// titleMappingTables regroupe les tables PAR TITRE tirées des mappings TOML et injectées dans le registre
// de services ; un titre sans déclaration est absent de la table.
type titleMappingTables struct {
	playlistLabelOverrides map[string]map[string]string
	mapVariantSuffixes     map[string][]string
	regulationSeconds      map[string]map[string]int
	roundsDecide           map[string]map[string]bool
	radarRange             map[string]map[string]int
	scoreTimelineKind      map[string]func(string) string
	weaponsWithoutHead     map[string]map[string]bool
}

// loadTitleMappingTables lit, pour chaque titre chargé, ses tables de libellés de playlist, de variantes
// de carte et de règlement.
func loadTitleMappingTables(fieldMappingsRegistry *mappings.Registry, multiTitleSlugs []string) titleMappingTables {
	// Sprint 37 : wire.ServiceRegistry — câblage par injection de dépendances.
	// titleResolver est attaché pour que les services puissent résoudre les
	// SemanticAdapter (libellés rangs etc.) selon le titre courant.
	// Overrides de libellé de playlist PAR TITRE (playlist_labels.toml), chargés
	// au boot depuis le registre des mappings. Ex. Halo 5 « Super Fiesta Fête » →
	// « Super Fiesta ». Titre sans fichier → absent de la map → no-op.
	playlistLabelOverrides := make(map[string]map[string]string)
	for _, slug := range multiTitleSlugs {
		if plset, ok := fieldMappingsRegistry.GetPlaylistLabels(slug); ok {
			playlistLabelOverrides[slug] = plset.OverridesMap()
		}
	}
	// Suffixes de variante de carte PAR TITRE (map_variants.toml) : les filtres de cartes
	// regroupent une variante sous sa carte de base. Titre sans fichier → absent → aucune.
	mapVariantSuffixes := make(map[string][]string)
	for _, slug := range multiTitleSlugs {
		if mvset, ok := fieldMappingsRegistry.GetMapVariants(slug); ok {
			mapVariantSuffixes[slug] = mvset.Suffixes()
		}
	}
	// Armes SANS TÊTE par titre (weapon_names.toml, liste figée) : une arme absente est à tête. Titre sans
	// liste déclarée -> absent -> toute arme est à tête.
	weaponsWithoutHead := make(map[string]map[string]bool)
	for _, slug := range multiTitleSlugs {
		if wset, ok := fieldMappingsRegistry.GetWeaponNames(slug); ok && wset.WithoutHeadDeclared() {
			weaponsWithoutHead[slug] = wset.WithoutHead()
		}
	}
	t := titleMappingTables{playlistLabelOverrides: playlistLabelOverrides, mapVariantSuffixes: mapVariantSuffixes,
		weaponsWithoutHead: weaponsWithoutHead}
	loadRegulationTables(fieldMappingsRegistry, multiTitleSlugs, &t)
	return t
}

// loadRegulationTables lit, pour chaque titre chargé, les tables tirées de regulation.toml : temps
// réglementaire, résultat en manches, portée du radar et lecture du score dans le temps.
func loadRegulationTables(fieldMappingsRegistry *mappings.Registry, multiTitleSlugs []string, t *titleMappingTables) {
	// Temps réglementaire PAR TITRE (regulation.toml) → flag « Prolongation »
	// (Match View + Explorateur). Titre sans fichier ou table vide (Halo 5 :
	// aucune mesure) → absent de la map → aucun flag pour ce titre.
	regulationSeconds := make(map[string]map[string]int)
	for _, slug := range multiTitleSlugs {
		if rset, ok := fieldMappingsRegistry.GetRegulation(slug); ok {
			regulationSeconds[slug] = rset.SecondsMap()
		}
	}

	// Variantes dont le RÉSULTAT se lit en manches (même regulation.toml) → l'app affiche
	// « 2 - 1 » plutôt que le cumul de points, qui peut donner la victoire au perdant
	// (mesure du 2026-08-29). Titre sans déclaration → absent → tout reste en points.
	roundsDecide := make(map[string]map[string]bool)
	for _, slug := range multiTitleSlugs {
		if rset, ok := fieldMappingsRegistry.GetRegulation(slug); ok {
			roundsDecide[slug] = rset.RoundsDecideMap()
		}
	}

	// Portée du RADAR par variante (même regulation.toml, table [radar_range_m]) → borne la
	// lecture « où je meurs isolé » de l'onglet Tactique. Titre sans déclaration → absent →
	// aucune lecture d'isolement pour ce titre, et le compte des matchs écartés le dit (jamais
	// un rayon deviné).
	radarRange := make(map[string]map[string]int)
	for _, slug := range multiTitleSlugs {
		if rset, ok := fieldMappingsRegistry.GetRegulation(slug); ok {
			radarRange[slug] = rset.RadarRangeMap()
		}
	}

	// Lecture du bloc « Score dans le temps » PAR TITRE (même regulation.toml, table
	// [score_timeline]) → l'en-tête de la vue match dit au client s'il doit masquer le
	// bloc (Slayer), poser des barres aux instants de marque (drapeau, colline, bombe) ou
	// garder la courbe. C'est la MÉTHODE du jeu de règles qui voyage, pas une copie de la
	// table : l'appariement se fait par jeton de mode, jamais par clé exacte. Titre sans
	// déclaration → absent → le client garde la courbe.
	scoreTimelineKind := make(map[string]func(string) string)
	for _, slug := range multiTitleSlugs {
		if rset, ok := fieldMappingsRegistry.GetRegulation(slug); ok {
			scoreTimelineKind[slug] = rset.ScoreTimelineKind
		}
	}
	t.regulationSeconds, t.roundsDecide, t.radarRange = regulationSeconds, roundsDecide, radarRange
	t.scoreTimelineKind = scoreTimelineKind
}

// newAPIV1ServiceRegistry construit le registre de services et pose les offres du rejeu 3D et des clips
// sur le bootstrap.
func newAPIV1ServiceRegistry(in apiV1Inputs, tr titleRuntime, fieldMappingsRegistry *mappings.Registry,
	tables titleMappingTables,
) *wire.ServiceRegistry {
	cfg, bootSvc, titleRegistry := in.cfg, in.bootSvc, in.titleRegistry
	reg := wire.NewServiceRegistry(cfg, in.tokenProvider).
		WithViewerResolver(requesterPlayerSlugResolver(cfg, in.users)).
		WithTitleResolver(tr.resolver).
		WithCapabilities(tr.hiCaps).
		WithSettingsStore(in.settingsStore).
		WithFriendStore(in.friendStore).
		WithRankCatalog(tr.hiRanks).
		WithRankImageURLsByTitle(tr.rankImages).
		WithPlaylistLabelOverrides(tables.playlistLabelOverrides).
		WithMapVariantSuffixes(tables.mapVariantSuffixes).
		WithRegulationSeconds(tables.regulationSeconds).
		WithRoundsDecide(tables.roundsDecide).
		WithRadarRange(tables.radarRange).
		WithScoreTimelineKind(tables.scoreTimelineKind).
		WithWeaponsWithoutHead(tables.weaponsWithoutHead)
	reg.WithReplay3D(wire.NewReplay3DService(cfg, in.settingsStore, in.groupStore, reg.XUIDsByGamertags))
	// La préparation du rejeu 3D (file, index, garde d'espace) lit le registre des matchs et l'archive des films.
	reg.ConfigureReplay3D(titleSupportsReplay3D(fieldMappingsRegistry))
	// Le rejeu 3D est offert à l'interface (commutateur, repère et filtre des listes) quand le réglage est actif
	// et que le titre courant sait le fabriquer.
	if bootSvc != nil {
		supports3D := titleSupportsReplay3D(fieldMappingsRegistry)
		bootSvc.WithReplay3DOffer(func(titleSlug string) bool { return reg.Replay3DOffered() && supports3D(titleSlug) })
		// La question de l'installation du jeu ne dépend que du titre : elle se pose avant tout réglage.
		bootSvc.WithGameInstallTitle(supports3D)
		// Le rendu de clips est offert d'après la configuration (rejeu 3D actif, titre à temps forts), pas d'après l'ouverture
		// de la scène : voir ServiceRegistry.ClipsOffered. La capacité de profil RenderClips (bureau) s'y ajoute dans le bootstrap.
		bootSvc.WithClipsOffer(func(titleSlug string) bool { return reg.ClipsOffered(titleRegistry.Get(titleSlug)) })
	}
	return reg
}

// registerTitleDataAdapters câble le résolveur de libellé de rang, la fabrique player-scoped de Halo
// Infinite et les adapters des titres additionnels actifs.
func registerTitleDataAdapters(reg *wire.ServiceRegistry, tr titleRuntime, titleRegistry *titlePkg.Registry,
	fieldMappingsRegistry *mappings.Registry,
) {
	hiRanks := tr.hiRanks
	// V72-27 : câble le résolveur de libellé de rang (une langue à la fois) consommé par les
	// notifications post-sync (career_rank) — même RankCatalog HI que
	// CareerService ci-dessus. hiRanks.TitleSlug() == "" quand le catalog n'a
	// pas pu être chargé (démo sans metadata, échec I/O) : FullLabel renvoie
	// alors toujours ok=false, dégradation gracieuse vers le fallback EN déjà
	// en place. Comparaison slug↔slug (catalog vs paramètre), pas un gate
	// littéral — cf. archlint no_slug_comparison (pattern explicitement toléré).
	wire.SetRankLabelResolver(func(titleSlug string, rankID int, loc i18n.Locale) (string, bool) {
		if hiRanks == nil || hiRanks.TitleSlug() != titleSlug {
			return "", false
		}
		return hiRanks.FullLabel(rankID, string(loc))
	})

	// MT-09 (PMT-12) : factory player-scoped de Halo enregistrée par SLUG (clé de
	// map, pas de comparaison littérale). Le builder lit reg.HiCapabilities() à la
	// volée (posé ci-dessus). Un 2e titre enregistrerait ICI son propre builder,
	// sans toucher aux factories dataAdapterForPDB/TitleDataAdapter.
	reg.RegisterPlayerDataBuilder(titlePkg.DefaultSlug, func(pdb *platform_duckdb.PlayerDB) games.TitleDataAdapter {
		a := halo_games.NewDataAdapter(platform_duckdb.NewCareerRepo(pdb), slog.Default())
		if reg.HiCapabilities() != nil {
			a = a.WithCapabilities(reg.HiCapabilities())
		}
		// HIGH-B : sources Explorer canonical-typées (profil de combat récent +
		// agrégat sample stats). Le même ExplorerRepo satisfait les 2.
		explorerRepo := platform_duckdb.NewExplorerRepo(pdb, pdb.XUID)
		a = a.WithRecentSource(explorerRepo).
			WithParticipantSource(explorerRepo).
			WithCrossPlayerSource(explorerRepo)
		// Canonical MatchEvents (Phase 2) : timeline reconstruite depuis
		// highlight_events + match_registry (T0) via la player DB courante.
		a = a.WithEventsSource(platform_duckdb.NewMatchEventsSource(pdb))
		return a
	})

	// Activation 1b multi-titre : enregistre les adapters des titres additionnels
	// ACTIFS (≠ défaut), pilotée par le registre. NO-OP tant qu'aucun 2e titre
	// n'est actif → Halo Infinite reste l'unique chemin (byte-identique). Cf.
	// server_titles_additional.go (gating registry-driven, jamais par slug).
	wire.RegisterAdditionalTitles(titleRegistry, tr.resolver, reg, fieldMappingsRegistry)
}

// buildPrestigeBundle initialise le bundle Prestige (best-effort : nil en cas d'échec, journalisé).
func buildPrestigeBundle(cfg *config.AppConfig, reg *wire.ServiceRegistry) *wire.PrestigeBundle {
	// Module Prestige — initialisation du bundle (best-effort, désactivable via flag).
	// Charge tuning.toml + templates + preset arcs Halo, ouvre shared_social et metadata.
	// Si le réglage prestige_enabled est désactivé, les routes ne sont pas montées et
	// le sync hook est no-op — mais le boot du bundle reste utile pour valider la
	// config au démarrage.
	var prestigeBundle *wire.PrestigeBundle
	prestigeSocialPath, prestigeMetaPath := cfg.PrestigeBundleDBPaths()
	if pb, err := wire.NewPrestigeBundleAt(cfg.RepoRoot, prestigeSocialPath, prestigeMetaPath,
		reg.Resolve(), cfg.PrestigeEnabled); err != nil {
		slog.Warn("prestige_bundle_init_failed", "err", err)
	} else {
		prestigeBundle = pb.WithSquadProfile(wire.NewSquadPerfProfileProvider(
			func() ([]domain.PlayerSummary, error) { return cfg.LoadPlayers() },
			reg.Resolve(),
			titlePkg.DefaultSlug,
		))
		// Phase 2 plan stabilisation 2026-05-22 : enregistrer le bundle sur
		// le registry pour fermeture au shutdown (évite la fuite de refCount
		// sur metadata.duckdb qui causait le verrou au hot-reload Air).
		reg.WithPrestigeBundle(pb)
	}
	return prestigeBundle
}

// wireRegistryStores pose sur le registre le bundle du coach, le magasin de jetons, le magasin de jobs et
// celui des sessions ; rend le magasin de jetons.
func wireRegistryStores(in apiV1Inputs, reg *wire.ServiceRegistry) *auth_platform.MultiUserTokenStore {
	cfg := in.cfg
	// Coach Advisor bundle (Phase 8 ADR 0020) — charge la grammaire de
	// synthèse une fois au boot. Pas de DB-handle à fermer ; toujours non-nil
	// (fallback grammaire vide si TOML absent, synthèse désactivée mais
	// matching catalogue reste fonctionnel).
	reg.WithCoachAdvisorBundle(wire.NewCoachAdvisorBundle(cfg.RepoRoot))

	// MultiUserTokenStore (ADR 0023) — SEULE source des tokens auth (refresh token)
	// depuis la Phase 5 (2026-08-25) : refreshTokensFromDB n'a plus aucun fallback
	// derrière (ni sync_meta DuckDB, ni env var, ni store mono-user). Idempotent :
	// peut être re-créé à chaque boot (pointe sur le même répertoire
	// `data/auth/watcher_tokens/`).
	authStore := auth_platform.NewMultiUserTokenStore(cfg.WatcherTokensDir())
	reg.WithAuthStore(authStore)

	// Transcoding média HLS asynchrone : le registry partage le jobStore process-wide
	// (cf. service.WithMediaTranscoding, injecté dans MediaUpload).
	reg.WithJobStore(in.jobStore)
	// Le magasin de sessions du routeur : la tâche de fond qui purge les sessions expirées (cmd/server) le lit ici.
	reg.WithSessionStore(in.sessionStore)
	return authStore
}
