// Package api — server_apiv1.go : assembleur DI de l'API v1 (montage /api/v1).
//
// EXEMPTION FICHIER (CLAUDE.md seuil ≤ 500 L — VF-10 / K3d) : ce fichier dépasse
// délibérément le seuil (~1290 L). C'est un assembleur d'injection de dépendances
// SÉQUENTIEL, sans logique métier : mountAPIV1 monte ~80 endpoints sur le routeur,
// buildAPIV1Deps construit et câble les services/handlers, mountSPA branche le
// fallback SPA. La longueur reflète la surface API (nombre de routes/services),
// pas une responsabilité mélangée — le découper en sous-fichiers arbitraires
// éparpillerait une liste de montage cohésive et lisible d'un bloc.
//
// CONDITION DE RE-DÉCOUPE : dès qu'une VRAIE logique métier s'y glisse (calcul,
// transformation, décision autre que du wiring/routing), l'extraire dans un
// service/handler dédié (internal/service, internal/api/handlers, internal/api/wire)
// — l'exemption ne couvre QUE l'assemblage DI, pas de la logique.
package api

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/api/middleware"
	"levelup/go-api/internal/api/wire"
	"levelup/go-api/internal/assets"
	"levelup/go-api/internal/assets/static"
	"levelup/go-api/internal/authz"
	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	halo5 "levelup/go-api/internal/games/halo_5"
	halo_games "levelup/go-api/internal/games/halo_infinite"
	"levelup/go-api/internal/games/halo_infinite/haloadapter"
	"levelup/go-api/internal/games/mappings"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/importstore"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/ops"
	auth_platform "levelup/go-api/internal/platform/auth"
	platform_duckdb "levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/duckdb/historyrepo"
	"levelup/go-api/internal/platform/duckdb/profilerepo"
	"levelup/go-api/internal/platform/friendstore"
	"levelup/go-api/internal/platform/groupstore"
	jobs_platform "levelup/go-api/internal/platform/jobs"
	session_platform "levelup/go-api/internal/platform/session"
	settings_platform "levelup/go-api/internal/platform/settings"
	"levelup/go-api/internal/platform/userstore"
	"levelup/go-api/internal/playerresolve"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/progression/coach_advisor"
	"levelup/go-api/internal/progression/profile"
	"levelup/go-api/internal/scene3d"
	"levelup/go-api/internal/scheduler"
	"levelup/go-api/internal/service"
	"levelup/go-api/internal/service/gameinstall"
	"levelup/go-api/internal/service/replayview"
	"levelup/go-api/internal/watcher"
	"levelup/go-api/internal/worldenrich"
	"levelup/go-api/pkg/duckdbbackup"
)

// apiV1BasePath est le chemin de montage ABSOLU du sous-routeur de l'API v1. Source
// UNIQUE pour (a) le montage chi (r.Route dans server.go) et (b) le préfixe du
// document OpenAPI PARTAGÉ (WithSharedDoc) — le chemin documenté colle ainsi
// toujours au chemin routé (chantier V72-01 / H1).
const apiV1BasePath = "/api/v1"

// apiV1InternalSegment / apiV1InternalBasePath — le préfixe du PROTOCOLE OUVRIER,
// écrit UNE fois. Trois consommateurs doivent parler du même chemin, sinon la
// panne est silencieuse : (a) le montage chi (r.Route ci-dessous), (b) le préfixe
// du document OpenAPI partagé, et (c) l'exemption CSRF ciblée du routeur racine
// (server.go, applyTransverseMiddlewares). Un littéral dupliqué qui dérive sur (c)
// re-produirait exactement le défaut du 2026-08-25 : 403 csrf_rejected sur tout le
// protocole, avant même le contrôle de jeton.
const (
	apiV1InternalSegment  = "/internal"
	apiV1InternalBasePath = apiV1BasePath + apiV1InternalSegment
)

// server_apiv1.go — montage des routes /api/v1, extrait de NewRouter (K2a) pour
// dé-goder la fonction d'assemblage DI. Le bloc construit ses ~55 handlers en
// interne et les monte ; les dépendances de la portée NewRouter sont regroupées
// dans apiV1Deps.
// apiV1Deps regroupe les dépendances de la portée NewRouter consommées par le
// montage /api/v1 (extraction K2a) — évite une liste de paramètres > 5.
type apiV1Deps struct {
	cfg                   *config.AppConfig
	bootSvc               *service.BootstrapService
	reg                   *wire.ServiceRegistry
	fieldMappingsRegistry *mappings.Registry
	attemptStore          *auth_platform.AttemptStore
	users                 *userstore.Store
	invites               *userstore.InviteStore
	sessionStore          *session_platform.Store
	tokenProvider         auth_platform.TokenProvider
	groupStore            *groupstore.GroupStore
	friendStore           *friendstore.FriendStore
	settingsStore         *settings_platform.Store
	assetHandler          *handlers.AssetHandler
	assetMetaHandler      *handlers.AssetMetadataHandler
	killIconsHandler      *handlers.KillSourceIconsHandler
	gamertagSvc           port.GamertagSearchService
	prestigeBundle        *wire.PrestigeBundle
	serverCtx             context.Context
	daemon                watcher.DaemonController
	autoSyncScheduler     *scheduler.AutoSyncScheduler
	authStore             *auth_platform.MultiUserTokenStore
	jobStore              *jobs_platform.Store
	titleRegistry         *titlePkg.Registry
	backupScheduler       *duckdbbackup.Scheduler
	// browserLogin : connexion par le navigateur (profil desktop, nil ailleurs) ; ses deux routes se
	// montent l'une sous /api/v1, l'autre à la racine (server_desktop.go).
	browserLogin *handlers.BrowserLoginHandler
	// healthHandler : sonde publique (racine) ET détail admin (/admin/health).
	healthHandler *handlers.HealthHandler
	// humaSharedConfig : LE document OpenAPI PARTAGÉ (V72-01 / H1). Toutes les routes
	// Huma s'y enregistrent via WithSharedDoc, sous leur préfixe de montage absolu.
	humaSharedConfig huma.Config
}

// (Mount + sous-routeurs) ; longueur/complexité inhérentes à un assembleur de routes.
//
//nolint:funlen,gocyclo // montage de routes /api/v1 : liste séquentielle de ~55 handlers
func mountAPIV1(r chi.Router, d apiV1Deps) *handlers.XboxOAuthHandler {
	cfg := d.cfg
	bootSvc := d.bootSvc
	reg := d.reg
	fieldMappingsRegistry := d.fieldMappingsRegistry
	attemptStore := d.attemptStore
	users := d.users
	invites := d.invites
	sessionStore := d.sessionStore
	tokenProvider := d.tokenProvider
	groupStore := d.groupStore
	friendStore := d.friendStore
	settingsStore := d.settingsStore
	assetHandler := d.assetHandler
	assetMetaHandler := d.assetMetaHandler
	gamertagSvc := d.gamertagSvc
	prestigeBundle := d.prestigeBundle
	serverCtx := d.serverCtx
	daemon := d.daemon
	autoSyncScheduler := d.autoSyncScheduler
	authStore := d.authStore
	jobStore := d.jobStore
	titleRegistry := d.titleRegistry
	backupScheduler := d.backupScheduler
	// Garde de propriété joueur (ADR 0029), construite UNE fois et réutilisée par
	// tous les groupes player-scoped : /players/{slug}, /profiles/.../titles et les
	// diagnostics par joueur (lot S — csr-coverage, progression). Transparente en
	// démo / auth non activée. Source unique (règle ≤2 copies) : ne pas ré-inliner.
	// La décision (lecture : propriétaire, co-membre, admin ; écriture : propriétaire,
	// admin) est partagée avec la garde d'acteur Prestige et POST /session/context.
	playerAccess := middleware.NewPlayerAccess(cfg.DemoMode, cfg.AuthMode,
		playerOwnershipXUIDResolver(cfg), users, familyXUIDResolver(groupStore, users))
	ownershipMW := middleware.RequirePlayerOwnership(playerAccess)
	// Auteurs visibles des médias (galerie, fichiers, onglet Médias du match et du rejeu).
	mediaAudience := mediaAudienceResolver(service.NewMediaAudienceService(
		authz.Enforced(cfg.DemoMode, cfg.AuthMode) && users != nil,
		func(titleSlug string) ([]domain.PlayerSummary, error) { return cfg.LoadPlayers(titleSlug) },
		groupCoMembers(groupStore), users))
	var xboxOAuthRoot *handlers.XboxOAuthHandler
	// V72-01 / H1 : option de document PARTAGÉ pour toutes les routes Huma montées
	// directement sous /api/v1 (r nu, r.With(mw), r.Group(mw) — préfixe de path
	// inchangé). Les sous-routeurs à préfixe (/admin, /players/{player_slug}, ...)
	// déclarent leur propre option à côté de leur r.Route.
	apiOpt := humacore.WithSharedDoc(d.humaSharedConfig, apiV1BasePath)
	// Phase 3b : API Huma COEXISTANTE sur ce sous-routeur /api/v1. Les routes
	// migrées (huma.Register/huma.Get) cohabitent avec les routes chi non
	// migrées sur le MÊME *chi.Mux → mêmes middlewares racine + visibles à
	// chi.Walk/contract_test. La migration est incrémentale, route par route.
	humaAPI := newHumaAPI(r, apiOpt)
	registerChangelogHuma(humaAPI, handlers.NewChangelogHandler(cfg.RepoRoot))

	// Verrou « instance fermée » (lockdown) : RÉSOLVEUR UNIQUE de l'instance
	// (ADR 0035 D5). Effectif = env (LEVELUP_INSTANCE_LOCKED, verrou forcé au boot)
	// OU app_settings.instance_locked (mutable à chaud via PATCH /settings admin).
	// Résolu live à chaque appel pour refléter une bascule runtime. Construit ICI et
	// injecté partout — aucun consommateur ne relit la clé (garde-rail
	// internal/archlint/no_bare_instance_lock_read_test.go). La décision sur erreur de
	// lecture (verrouillé en propriété appliquée) vit dans authz.InstanceLocked.
	instanceLockedFn := func() bool {
		return authz.InstanceLocked(cfg.InstanceLocked, authz.Enforced(cfg.DemoMode, cfg.AuthMode), func() (bool, error) {
			s, err := settingsStore.Load()
			if err != nil {
				return false, err
			}
			return s.InstanceLocked, nil
		})
	}

	// Endpoints P0 : bootstrap + liste joueurs
	// Le bootstrap expose le verrou au front (bandeau « instance fermée ») : il le
	// prend au résolveur, jamais en relisant cfg/settings de son côté.
	if bootSvc != nil {
		bootSvc.WithInstanceLock(instanceLockedFn)
	}
	handlers.NewBootstrapHandler(bootSvc).Mount(r, apiOpt)
	handlers.NewPlayersHandler(bootSvc).Mount(r, apiOpt)

	// Smoke endpoint pour la home page : sonde le contenu (banner, peaks
	// CSR/LUSR, playlists récentes, arme favorite) et renvoie 503 si une
	// section est vide sans raison. Pensé pour CI post-backfill et alerte
	// dev. Cf. handlers/health_home.go.
	// Réservé à l'admin (décision D-C du 2026-10-15) : la sonde construit la home du
	// joueur désigné par `?player=` (un joueur quelconque, pas celui de la session),
	// ce qui lit ses données et rafraîchit sa carrière avec son jeton. RequireAuth +
	// RequireAdmin : inertes sans auth ; en démo, cette lecture est nommée dans
	// middleware.demoAdminReads (e2e, harnais démo), le reste des routes gardées est refusé.
	handlers.NewHealthHomeHandler(reg.HomeCtxWithAuth).Mount(
		r.With(middleware.NoStore, middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode),
			middleware.RequireAdmin(cfg.DemoMode, cfg.AuthMode, users)), apiOpt)

	// Présence en jeu (point Notion 4) : qui joue en ce moment parmi les joueurs
	// de l'utilisateur, et combien d'AMIS — les joueurs inscrits que l'utilisateur
	// voit sans les posséder (ADR 0029) — sont en jeu. RequireAuth SANS
	// RequireAdmin, contrairement à /watcher/status qui expose l'état interne du
	// daemon. NoStore : la donnée est vraie une trentaine de secondes.
	handlers.NewPresenceHandler(buildPresenceService(bootSvc, daemon)).Mount(
		r.With(middleware.NoStore, middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode)), apiOpt)

	// Phase 9 du plan pipeline CSR : diagnostic coverage CSR pour un joueur.
	// Permet de vérifier en 1 ligne si le pipeline a bien capturé les CSR
	// (matured + placement) ou s'il faut lancer un backfill.
	// S6 : révèle la couverture CSR d'un {player_slug} → RequireAuth + ownership.
	handlers.NewDiagCSRHandler(reg.CSRCoverageProvider).Mount(
		r.With(middleware.NoStore, middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode), ownershipMW), apiOpt)

	// Phase 4 plan stabilisation 2026-05-22 : diagnostic progression V2
	// (Ascension). Compte les rows dans streak/player_records/record_history/
	// milestone_earned + milestone_catalog. Permet de vérifier que
	// EvaluateProgressionAfterSync tourne bien sur l'auto-sync (avant Phase 4
	// ces tables restaient vides — cf. AUDIT_ASCENSION_PIPELINE_DISCONNECTED).
	// S6 : diagnostic par {player_slug} → RequireAuth + ownership.
	handlers.NewDiagProgressionHandler(reg.ProgressionDiagProvider).Mount(
		r.With(middleware.NoStore, middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode), ownershipMW), apiOpt)

	// ADR 0020 (coach→pont Prestige) : agrège prestige_telemetry par origine du
	// défi (coach / user / pilot_mode / unknown) → taux d'acceptation/complétion.
	// Permet de mesurer l'efficacité du coach proactif sans schéma dédié.
	// S6 : diagnostic par {player_slug} → RequireAuth + ownership.
	handlers.NewDiagPrestigeTelemetryHandler(reg.PrestigeTelemetryDiagProvider).Mount(
		r.With(middleware.NoStore, middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode), ownershipMW), apiOpt)

	// Fix 2026-05-30 : backfill progression V2 in-process. Force une
	// évaluation idempotente (streaks/records/milestones) pour un joueur
	// dont l'historique existe mais dont le pipeline post-sync n'avait
	// jamais abouti (incident timeout shared reader). Renvoie le diag
	// post-exécution.
	// S2 (sécurité, lot S) : POST /_admin/progression/backfill/{player_slug} MUTE
	// des données → RequireAuth + RequireAdmin (admin = accès à tous les joueurs).
	handlers.NewProgressionBackfillHandler(reg.ProgressionBackfillProvider).Mount(
		r.With(middleware.NoStore, middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode),
			middleware.RequireAdmin(cfg.DemoMode, cfg.AuthMode, users),
			middleware.RequirePlayerSlugParam("player_slug")), apiOpt)

	// Phase A multi-titres : exposition des field mappings TOML.
	//
	// Routes INCONDITIONNELLES depuis le 2026-08-02 (v7.3 lot 2, item 3.3). Le gate
	// de rollout MULTI_TITLE_API_ENABLED a été retiré : son critère de bascule était
	// « surface multi-titre validée pour >= 2 titres », atteint (halo_infinite +
	// halo_5) et actif dans TOUS les environnements. Ces libellés sont désormais la
	// SOURCE UNIQUE côté front — les dictionnaires de repli TS ont été supprimés
	// dans le même commit, donc le sous-arbre ne peut plus être éteint sans casser
	// l'affichage (CLAUDE.md n°11 : livrer actif plutôt que garder un flag OFF).
	//
	// NOTE : les endpoints preview/career et preview/career-multi-title
	// (proof-of-concept Phase C) ont été supprimés en revue 2026-04-29 P0.2
	// Q6 — orphelins côté front même flag activé. À réintroduire en endpoint
	// admin/debug si besoin de re-valider le pipeline canonique.
	fieldMappingsHandler := handlers.NewFieldMappingsHandler(fieldMappingsRegistry, slog.Default())
	// V2 saisons : si le catalog est câblé, on enrichit le DTO assets
	// avec l'union TOML + DB (cf. SeasonsCatalogForHandler ci-dessous).
	if seasonsResolver := reg.SeasonsCatalogForHandler(); seasonsResolver != nil {
		fieldMappingsHandler = fieldMappingsHandler.WithSeasonsCatalog(seasonsResolver)
	}
	fieldMappingsHandler.Mount(r, apiOpt) // GET /titles/{slug}/field-mappings (Huma, ETag préservé)

	// Phase 1.7a — capabilities produit déclarées par le titre (TOML).
	capabilitiesHandler := handlers.NewCapabilitiesHandler(fieldMappingsRegistry, slog.Default())
	capabilitiesHandler.Mount(r, apiOpt)

	// Phase 1.7b — matrice de features (cascade capabilities → 3 états).
	featureMatrixHandler := handlers.NewFeatureMatrixHandler(fieldMappingsRegistry, slog.Default())
	featureMatrixHandler.Mount(r, apiOpt)

	// Phase H.bis — catalogue Playlists/Pairs/Maps (title-aware).
	// OpenReadWriteShared pour compatibilité avec les connexions RW existantes
	// (prestige presets, rank catalog) sur le même fichier DuckDB.
	//
	// V721-04 — SÉCURITÉ : ces 3 routes étaient montées SANS garde d'auth. Ce
	// n'est pas un référentiel purement public : elles acceptent `?xuid=` +
	// `only_played=true` et révèlent alors quelles playlists / cartes CE joueur
	// a jouées — donnée d'activité, pas métadonnée de jeu. Le trou était
	// INVISIBLE au ratchet `bare_routes_ratchet_test` parce que le harnais de
	// démo, faute de metadata.duckdb, ne montait jamais ces routes ; le montage
	// de repli ajouté ci-dessous l'a révélé. Fermé par RequireAuth sur les DEUX
	// branches (aucun appelant front : vérifié par grep sur apps/web).
	catalogRouter := r.With(middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode))
	if catalogMetaDB, err := platform_duckdb.OpenReadWriteShared(
		metadataDBPathFor(cfg),
	); err != nil {
		slog.Warn("catalog_meta_db_unavailable", "err", err)
		// V721-04 — contrat publié : le document OpenAPI est rendu depuis le
		// routeur de DÉMO (racine isolée SANS metadata.duckdb). Sans ce repli,
		// les 3 routes /titles/{slug}/catalog/* disparaissaient du contrat alors
		// qu'elles existent en production. Repli = repo de listes vides (aucun
		// accès DuckDB), MÊME handler donc mêmes routes/schémas. Strictement
		// borné à la démo : hors démo, metadata absente ⇒ routes non montées,
		// comportement de production INCHANGÉ.
		if cfg.DemoMode {
			handlers.NewCatalogHandler(handlers.EmptyCatalogRepo{}).Mount(catalogRouter, apiOpt)
		}
	} else {
		// Handle RW persistant : le CatalogHandler le garde pour servir
		// /catalog/*. Tracker pour fermeture au shutdown via reg.Close(),
		// sinon fuite de refCount metadata (cf. INCIDENT_2026-05-21).
		reg.TrackMetadataHandle(catalogMetaDB)
		catalogH := handlers.NewCatalogHandler(platform_duckdb.NewCatalogRepo(catalogMetaDB, nil))
		catalogH.Mount(catalogRouter, apiOpt) // /titles/{slug}/catalog/{playlists,pairs,maps}
	}

	slog.Info("multi_title_routes_mounted",
		"slugs", fieldMappingsRegistry.Slugs(),
		"endpoints", []string{
			"/api/v1/titles/{slug}/field-mappings",
			"/api/v1/titles/{slug}/capabilities",
			"/api/v1/titles/{slug}/feature-matrix",
			"/api/v1/titles/{slug}/catalog/playlists",
			"/api/v1/titles/{slug}/catalog/pairs",
			"/api/v1/titles/{slug}/catalog/maps",
		},
	)

	// Sprint 43 : changelog (markdown brut) — MIGRÉ vers Huma (Phase 3b),
	// enregistré en tête de bloc via registerChangelogHuma.

	// Aide : notes de version extraites du README (EN/FR).
	// P8.10 : la logique git + parsing markdown vit dans
	// service.ReleaseNotesService ; le handler ne fait que cache + I/O HTTP.
	releaseBuilder := service.NewReleaseNotesService(cfg.RepoRoot)
	help := handlers.NewHelpHandler(releaseBuilder, cfg.RuntimePaths().CacheRootDir())
	help.Mount(r, apiOpt)

	// Sprint 14 : contexte de session
	// Le joueur courant ne désigne qu'un profil que la session peut LIRE (sien,
	// d'un co-membre de groupe, tout profil pour un admin) : sinon 403.
	sessionHandler := handlers.NewSessionHandler(sessionStore, service.BuildAvailableTitles).
		WithPlayerAccess(func(ctx context.Context, slug string) bool {
			granted, _ := playerAccess.Allows(ctx, middleware.GetSession(ctx), slug, false)
			return granted
		}).
		WithUserStore(users)
	sessionHandler.Mount(r, apiOpt)

	// Sprint 15 : Device Code Flow + authentification Halo
	// D3 cohabitation (cf. SPRINT_XBOX_SSO §0bis) : en mode "xbox", la LinkStrategy
	// est XboxSSOLinkStrategy (login direct via XUID + création user si nouveau).
	// Hors mode xbox, c'est PasswordLinkStrategy (LinkIdentity sur user déjà connecté).
	authHandler := handlers.NewAuthHandler(sessionStore, attemptStore, tokenProvider)
	// Un SEUL magasin de jetons par chemin (authStore, ADR 0023), construit hors de
	// toute branche de mode : toute connexion par code d'appareil, en mode "xbox" comme
	// en mode "none" ou mot de passe, y persiste son jeton de rafraîchissement.
	// Porte « profil suivi » (ADR 0035 D3) : le login SSO crée le compte et
	// persiste les tokens, mais ne met le joueur sous surveillance que s'il a
	// un profil déclaré ; hors SSO, les tokens eux-mêmes attendent le profil.
	// Erreur de lecture ⇒ refus journalisé.
	deviceCodeProfileGate := func(gctx context.Context, titleSlug, xuid string) bool {
		ok, err := cfg.HasTrackedProfile(titleSlug, xuid)
		if err != nil {
			slog.ErrorContext(gctx, "auth_completion: lecture de db_profiles.json échouée — profil réputé non suivi",
				"err", err, "title_slug", titleSlug, "xuid", xuid)
			return false
		}
		return ok
	}
	// Porte des JETONS (distincte de la porte du suivi live) : tout profil DÉCLARÉ, synchro en
	// pause, auth_only ou autre titre compris, a droit à son jeton de rafraîchissement (ADR 0023) ;
	// sinon le jeton attend la création du profil. Erreur de lecture => refus journalisé.
	deviceCodeTokenGate := func(gctx context.Context, _ string, xuid string) bool {
		ok, err := cfg.HasDeclaredProfile(xuid)
		if err != nil {
			slog.ErrorContext(gctx, "auth_completion: lecture de db_profiles.json échouée — profil réputé non déclaré",
				"err", err, "xuid", xuid)
			return false
		}
		return ok
	}
	// Installation desktop à utilisateur unique : l'accord de mise en commun est posé d'office (ADR 0045 D-8).
	deviceCodeCompletion := service.NewAuthCompletion(authStore, deviceCodeTokenGate).
		WithLocalPoolGrant(cfg.Capabilities.PoolGrantedToLocalUser)
	// Jeton écrit = le joueur entre dans le pool et sa première synchronisation part tout de
	// suite (détachée de la requête : le re-scan et le cycle font du réseau).
	if sched := d.autoSyncScheduler; sched != nil {
		deviceCodeCompletion = deviceCodeCompletion.WithOnCredentialsWritten(func(ctx context.Context, xuid string) {
			slog.InfoContext(ctx, "auth_completion: jeton écrit — entrée dans le pool et cycle d'auto-sync", "xuid", xuid)
			go sched.OnCredentialsWritten(context.WithoutCancel(ctx))
		})
	}
	var xboxLinkStrategy auth_platform.LinkStrategy
	if cfg.AuthMode == "xbox" {
		// PR 2.5b : daemonGetter retourne le daemon courant (capturé par closure).
		// Nil si le watcher n'est pas démarré (watcher_presence_enabled=false ou
		// pas de tokens initiaux). XboxSSOLinkStrategy résout lazy à chaque login.
		daemonGetter := func() service.WatcherDaemon {
			if daemon == nil {
				return nil
			}
			return daemon
		}
		xboxLinkStrategy = service.NewXboxSSOLinkStrategy(users).
			WithTokenStore(authStore).
			WithDaemonGetter(daemonGetter).
			WithInstanceLock(instanceLockedFn).
			WithProfileGate(deviceCodeProfileGate).
			WithInviteStore(invites).
			WithGroupStore(groupStore)
		authHandler.WithLinkStrategy(xboxLinkStrategy)
	} else {
		// Mode "none" / mot de passe : la stratégie historique lie l'identité Halo à
		// un compte déjà connecté ; la connexion réussie persiste en plus le jeton
		// (profil suivi) ou le garde jusqu'à la création du profil.
		authHandler.WithLinkStrategy(service.NewAuthLinkStrategy(
			auth_platform.NewPasswordLinkStrategy(users), deviceCodeCompletion))
	}
	authHandler.MountDeviceFlow(r, apiOpt) // POST /auth/device-flow/start + GET /auth/device-flow/{attempt_id} (Huma)
	mountBrowserLoginStart(r, d.browserLogin, apiOpt)

	// PR 4 — Authorization Code Flow SSO Xbox (UX redirect, plus aboutie que
	// le Device Code). Enregistré uniquement en mode "xbox" + redirect URI
	// configuré. Sans la config Azure (plateforme "Web" + redirect URI dans
	// le portail), /authorize retourne AADSTS50011.
	if cfg.AuthMode == "xbox" && cfg.OAuthRedirectURI != "" {
		xboxOAuthHandler := handlers.NewXboxOAuthHandler(sessionStore, tokenProvider, cfg.DemoMode, cfg.OAuthRedirectURI).
			WithLinkStrategy(xboxLinkStrategy).
			WithAuthStore(authStore).
			WithInviteStore(invites)
		// Lie les routes racine /auth/xbox/* déclarées avant ce groupe (cf. supra) :
		// le redirect_uri Azure pointe sur le chemin racine, pas /api/v1.
		xboxOAuthRoot = xboxOAuthHandler
		// Alias /api/v1 conservés (le front initie via /api/v1/auth/xbox/login).
		r.Get("/auth/xbox/login", xboxOAuthHandler.LoginRedirect)
		r.Get("/auth/xbox/callback", xboxOAuthHandler.Callback)
	}

	// Auth locale : login/register/logout (mode password).
	// D3 cohabitation : en mode "xbox", login réservé aux admins, register au bootstrap.
	userAuthHandler := handlers.NewUserAuthHandler(users, invites, sessionStore, cfg.RegistrationMode).
		WithAuthMode(cfg.AuthMode).
		WithInstanceLock(instanceLockedFn)
	userAuthHandler.Mount(r, apiOpt) // login/register/logout/password migrés vers Huma (Phase 3b)

	// Groupes/familles : gestion end-user (tout user authentifié + lié à une
	// identité Halo). Inviter à un groupe = générer un code "rejoindre le groupe"
	// (consommé via le login Xbox SSO, cf. XboxSSOLinkStrategy). RequireAuth seul
	// (pas RequireAdmin) : c'est de la fonction utilisateur, pas de l'ops.
	groupsHandler := handlers.NewGroupsHandler(groupStore, invites, users)
	// Mise en commun du jeton du user connecté (pool de synchro) : décision personnelle,
	// RequireAuth seul. nil-safe : sans scheduler, la décision est seulement persistée.
	var poolApplier handlers.PoolSharingApplier
	if autoSyncScheduler != nil {
		poolApplier = autoSyncScheduler
	}
	poolSharingHandler := handlers.NewPoolSharingHandler(authStore, poolApplier, users)
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode))
		groupsHandler.Mount(r, apiOpt) // 7 routes /groups migrées vers Huma (V72-01 / H5)
		poolSharingHandler.Mount(r, apiOpt)
		// Scène du rejeu 3D (bureau) : sous la même session que les routes du groupe.
		mountScene3D(r, cfg, reg.Replay3D(), titleCapability(fieldMappingsRegistry, games.CapFilmReplay3D))
	})

	// ProfileService PARTAGÉ : writer UNIQUE de db_profiles.json. Le store
	// porte un verrou process par-instance → toutes les écritures (onboarding
	// setup ET réglages titre B.5) DOIVENT passer par la MÊME instance, sinon
	// deux read-modify-write concurrents pourraient s'écraser (lost update).
	profileService := service.NewProfileService(cfg.DBProfilesPath, cfg.RepoRoot).
		WithDBEvictor(func(playerDBPath string) { platform_duckdb.EvictAndCloseCached(playerDBPath) })
	// Annuaire des joueurs (ADR 0035) : UNE instance pour la lecture admin
	// (GET /admin/identities) ET l'écriture (POST /setup/players → Onboard,
	// D4). Construite ici parce que les deux points de montage en dépendent et
	// que le créateur de profil qu'elle porte est le writer unique ci-dessus.
	playerDirectory := buildPlayerDirectory(playerDirectoryDeps{
		cfg: cfg, users: users, tokens: authStore, groups: groupStore, daemon: daemon,
		profiles: profileService, credentials: deviceCodeCompletion,
	})

	// Admin : gestion utilisateurs + invitations (protégé par RequireAuth + RequireAdmin).
	adminHandler := handlers.NewAdminHandler(users, invites).WithSessions(sessionStore)
	r.Route("/admin", func(r chi.Router) {
		adminOpt := humacore.WithSharedDoc(d.humaSharedConfig, apiV1BasePath+"/admin")
		r.Use(middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode))
		r.Use(middleware.RequireAdmin(cfg.DemoMode, cfg.AuthMode, users))
		adminHandler.Mount(r, adminOpt) // users/invites (Huma, sous RequireAuth+RequireAdmin)
		// Intégrité des données : invariants du pipeline sync par joueur.
		// NoStore : le
		// résultat reflète l'état courant des DBs, jamais de cache.
		invariantsHandler := handlers.NewAdminInvariantsHandler(reg.RunDataInvariants)
		invariantsHandler.Mount(r.With(middleware.NoStore), adminOpt)
		// Contention DB (B-swap shared) : compteurs de swap RO↔RW pendant le
		// sync (cadence + lectures rejetées en 503). Lecture seule des
		// métriques expvar du sharedprovider. NoStore : état courant.
		contentionHandler := handlers.NewAdminDBContentionHandler(reg.DBContention)
		contentionHandler.Mount(r.With(middleware.NoStore), adminOpt)
		// Santé des tokens auth (Accès / XSTS / Refresh) par joueur. Lecture
		// seule du MultiUserTokenStore (ADR 0023), sans refresh réseau.
		tokenHealthHandler := handlers.NewAdminTokenHealthHandler(reg.TokenHealth)
		tokenHealthHandler.Mount(r.With(middleware.NoStore), adminOpt)
		// Détail de santé du service (versions, compteurs, outillage) : /health
		// public ne rend que {status}.
		d.healthHandler.MountAdmin(r.With(middleware.NoStore), adminOpt)
		// Annuaire des joueurs (ADR 0035 D7) : les quatre registres d'identité
		// (compte, profil, credentials, suivi live) lus ENSEMBLE par xuid, plus le
		// témoin disque. NoStore : l'anomalie qu'on vient de corriger doit
		// disparaître au rafraîchissement suivant, pas au bout d'un cache.
		identitiesHandler := handlers.NewAdminIdentitiesHandler(playerDirectory)
		identitiesHandler.Mount(r.With(middleware.NoStore), adminOpt)
		// Dashboard monitoring admin : overview/scheduler/convergence/jobs
		// + actions correctives (data-health run, cycle auto-sync forcé).
		// Cf. server_admin_monitoring.go.
		wire.MountAdminMonitoringRoutes(r, reg, autoSyncScheduler, jobStore, serverCtx, adminOpt)
		// Gestion des titres (PMT-14 volet A) : liste + détail (Status lifecycle
		// MT-22 enfin lu/exposé, capabilities + feature-matrix réutilisés de
		// 1.7a/b sans recalcul). Read-only, admin-gated, NoStore (reflète l'état
		// du registre des titres au boot).
		adminTitlesHandler := handlers.NewAdminTitlesHandler(titleRegistry, fieldMappingsRegistry, slog.Default())
		// /titles, /titles/{slug}, /titles/{slug}/toml-draft (Huma, NoStore).
		adminTitlesHandler.Mount(r.With(middleware.NoStore), adminOpt)
		// Diagnostic santé d'un titre (PMT-14 volet A — productise Phase 1.8) :
		// présence des mappings TOML + réalité DB (lignes des tables cœur),
		// read-only via port.TableInspector.
		adminTitleDiagHandler := handlers.NewAdminTitleDiagnosticHandler(
			service.NewTitleDiagnosticService(cfg.RepoRoot, platform_duckdb.NewTableInspector()).
				WithCapabilities(fieldMappingsRegistry),
			slog.Default(),
		)
		adminTitleDiagHandler.Mount(r.With(middleware.NoStore), adminOpt)
		// Diagnostic apparence Spartan ID (volet 2, Lot F du plan diag apparence) :
		// verdict par composant (bannière/emblème/backdrop/service tag) d'un joueur
		// suivi, à la demande. Read-only, AUCUNE écriture DB, NoStore (état courant).
		appearanceDiagHandler := handlers.NewAdminAppearanceDiagHandler(reg.DiagnoseAppearance)
		appearanceDiagHandler.Mount(r.With(middleware.NoStore, middleware.RequirePlayerSlugParam("player_slug")), adminOpt)
	})

	// Protocole ouvrier de la file de construction (piste F). HORS du groupe
	// /admin : un ouvrier n'a ni session ni compte, il présente un jeton dédié qui
	// n'ouvre QUE ces quatre routes. Sans jeton configuré, elles répondent 503.
	// Cf. server_build_worker.go.
	// Le contrôle CSRF-par-origine est levé sur ce préfixe (et sur lui seul) par
	// applyTransverseMiddlewares : un ouvrier n'envoie pas d'Origin et n'a pas de
	// cookie à protéger. Le RESTE de la pile transverse s'applique normalement.
	r.Route(apiV1InternalSegment, func(r chi.Router) {
		wire.MountBuildWorkerRoutes(r, reg,
			humacore.WithSharedDoc(d.humaSharedConfig, apiV1InternalBasePath))
		// Arrêt propre demandé par le lanceur du serveur (desktop, air) : montée
		// seulement si LEVELUP_DESKTOP_SECRET est posé, boucle locale + secret en
		// en-tête. Hors du contrat OpenAPI (route interne). Cf. handlers/internal_shutdown.go.
		if cfg.DesktopSecret != "" {
			r.With(middleware.NoStore, middleware.LoopbackOnly).Post("/shutdown",
				handlers.NewInternalShutdownHandler(cfg.DesktopSecret, cfg.ShutdownRequester).Handle)
		}
	})

	// Libellés de la coquille desktop (profil desktop seulement), cf. server_desktop.go.
	mountDesktopStrings(r, cfg, apiOpt)
	mountDesktopDiagnostic(r, cfg, apiOpt)
	mountDesktopReplayRegen(r, cfg, apiOpt)
	gameInstall := gameinstall.New(scene3d.NewGameInstall())
	mountDesktopGameInstall(r, cfg, gameInstall, apiOpt)
	mountDesktopReplay3D(r, cfg, reg.Replay3D(), apiOpt)
	mountDesktopClips(r, cfg, reg.ClipQueue(), apiOpt)
	mountDesktopResources(r, cfg, apiOpt)
	mountSiteImport(r, cfg, apiOpt)
	mountExportDesktop(r, cfg, apiOpt)

	// Diagnostic — loopback (127.0.0.1) uniquement, ET admin (S5, lot S :
	// défense en profondeur). /probe résout des tokens (sensibles) → n'est plus
	// accessible au seul fait d'être sur la loopback. Permet de comprendre pourquoi
	// le scheduler ne sync pas un joueur (raison du skip/failure). Non-loopback → 403 ;
	// non-admin → 401/403. No-op auth en démo / auth non activée (dev inchangé).
	//
	// V721-04 — contrat publié : le document OpenAPI est rendu depuis le routeur de
	// DÉMO, où aucun ordonnanceur n'est câblé (harnais openapigen : scheduler nil).
	// Sans le `|| cfg.DemoMode`, les 3 routes disparaissaient du contrat alors
	// qu'elles existent en production. Le handler porte une garde nil (503
	// scheduler_unavailable) donc aucune route montée ne peut paniquer. Hors démo,
	// le wiring conditionnel est INCHANGÉ (scheduler nil ⇒ routes non montées).
	if autoSyncScheduler != nil || cfg.DemoMode {
		autoSyncH := handlers.NewAdminAutoSyncHandler(autoSyncScheduler, cfg, tokenProvider)
		r.Route("/_diag/auto-sync", func(r chi.Router) {
			autoSyncOpt := humacore.WithSharedDoc(d.humaSharedConfig, apiV1BasePath+"/_diag/auto-sync")
			r.Use(middleware.LoopbackOnly)
			r.Use(middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode))
			r.Use(middleware.RequireAdmin(cfg.DemoMode, cfg.AuthMode, users))
			autoSyncH.Mount(r, autoSyncOpt) // /snapshot, /run, /probe (loopback + admin)
		})
	}

	// Sprint 16 : Settings + Setup joueur
	// Orchestrateur du recompute is_with_friends : déclenché par le PUT de la
	// liste d'amis d'un joueur (handlers/friends.go), avec SA liste.
	friendsOrchestrator := service.NewFriendsOrchestratorService(cfg, friendStore.Get).
		WithNotifier(reg.NotificationsEmitter)
	// Jobs de synchronisation lancés depuis l'API (sync initiale, delta, rattrapage, recalcul des
	// sessions) : un seul service derrière port.SyncJobService, partagé par les handlers sync, backfill
	// et réglages.
	syncJobs := service.NewSyncJobService(cfg, settingsStore, jobStore, tokenProvider).
		WithFriendStore(friendStore).
		WithLiveRunnerBuilder(wire.NewLiveRunnerBuilder(cfg))
	// Branche le hook Prestige post-sync (best-effort, no-op si flag off ou bundle nil).
	if prestigeBundle != nil {
		syncJobs = syncJobs.WithPrestigeHook(prestigeBundle.RunPostSync)
	}
	// Branche la factory d'émetteurs de notifications (match_synced / sync_error).
	syncJobs = syncJobs.WithNotificationsEmitterFactory(reg.NotificationsEmitter)
	// Branche le runner post-sync (season_pass_level / objective_completed / challenge_completed).
	syncJobs = syncJobs.WithPostSyncRunner(wire.NewPostSyncRunner(reg))
	// Branche la mise en file des rejeux (placement « worker ») sur le moteur de la sync initiale :
	// sans elle, un sync HTTP tombant sur ce chemin n'enfilerait rien alors que l'auto-sync le fait.
	syncJobs = syncJobs.WithReplayEnqueuer(reg.EnqueueReplayBuildJob)
	// Dédup cross-source : le gate provient du Coordinator partagé du watcher, exposé via le
	// scheduler. Si le watcher est désactivé, Gate() renvoie le NopSyncGate par défaut (le bail reste
	// le seul rempart cross-source).
	if autoSyncScheduler != nil {
		syncJobs = syncJobs.WithSyncGate(autoSyncScheduler.Gate())
		// Alignement sync manuel / auto-sync : le sync HTTP delta (/sync/all, /players/{slug}/sync)
		// construit son moteur via le MÊME BuildEngine que l'auto-sync → même PooledHaloClient (pool de
		// jetons partagé, source unique ADR 0023), post-sync runner, batch queue. L'auth ne dépend plus
		// des HaloTokens de session (le store a le RT).
		syncJobs = syncJobs.WithEngineBuilder(autoSyncScheduler.BuildEngine)
	}
	// serverCtx (annulé au shutdown) : les jobs en dérivent leur contexte pour être annulés proprement
	// à l'arrêt (avant duckdb.CloseAll).
	syncJobs = syncJobs.WithServerContext(serverCtx)

	settingsHandler := handlers.NewSettingsHandler(cfg, settingsStore, jobStore, service.NewDirMediaIndexer()).
		WithSessionsRecalc(syncJobs).
		WithDatabaseMemory(platform_duckdb.MemoryLimit{}).
		WithBackupScheduler(backupScheduler).
		WithGameInstall(gameInstall).
		WithSceneCompiled(scene3d.Compiled).
		WithReplay3D(reg.Replay3D()).
		WithUserLookup(users)
	// Fraîcheur A4.2 : le runner monitoring lit l'âge du dernier backup depuis
	// le même scheduler (manifest duckdbbackup) — nil toléré (section absente).
	reg.WithBackupScheduler(backupScheduler)
	// S1 (sécurité, lot S) : /settings mute la config (PATCH + POST media/sessions/backup)
	// → RequireAuth + RequireAdmin. No-op en single-user ; en démo, seul GET /settings est
	// servi (middleware.demoAdminReads), PATCH et POST sont refusés.
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode))
		r.Use(middleware.RequireAdmin(cfg.DemoMode, cfg.AuthMode, users))
		settingsHandler.Mount(r, apiOpt) // /settings + /settings/{media,sessions,backup}/...
	})

	// Le SetupHandler n'écrit plus db_profiles.json lui-même : il passe par
	// l'annuaire (Onboard), seul chemin de création de profil (ADR 0035 D4). Le
	// ProfileService PARTAGÉ (writer unique du fichier, construit plus haut) est
	// derrière l'annuaire. WithProvisionGrant : un invité porteur d'un droit de
	// provisioning passe le verrou pour SON premier profil (plan amis/invitations
	// D3) — même lookup que l'exemption admin.
	setupHandler := handlers.NewSetupHandler(cfg, sessionStore, settingsStore, jobStore).
		WithDirectory(playerDirectory).
		WithInstanceLock(instanceLockedFn).
		WithUserLookup(users).
		WithProvisionGrant(users, users)
	// S8 (sécurité, lot S) : /setup/players (écrit db_profiles.json) et
	// /setup/smoke-test → RequireAuth par cohérence (gardes internes conservées).
	// No-op sans auth ; refusé en démo (demo_guarded_reads.go).
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode))
		setupHandler.Mount(r, apiOpt) // /setup/players, /setup/smoke-test
	})

	// Sprint 17 : Jobs longs persistants + sync initiale.
	// GET /jobs/{job_id} migré vers Huma (Phase 3b, shape path-param).
	// V3 (sécurité) : le statut de job expose PlayerSlug + type + messages d'erreur
	// (révélateur d'identité) → RequireAuth. Tous les jobs sont créés depuis des flux
	// déjà authentifiés → no-op en single-user ; refusé en démo (aucun flux authentifié n'y
	// crée de job). L'API Huma est adossée à un sous-routeur gardé (humachi hérite du
	// middleware du sous-groupe, cf. registerGamertagHuma/Mount des handlers gardés).
	registerJobsHuma(
		newHumaAPI(r.With(middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode)), apiOpt),
		handlers.NewJobsHandler(jobStore))
	syncH := handlers.NewSyncHandler(syncJobs)
	// D3-01 (revue 2026-06-01) : /sync/initial et /sync/all sont des opérations
	// admin/setup (sync d'un joueur arbitraire lu dans le body / de TOUS les
	// joueurs). Auparavant montées sous /api/v1 SANS auth → contournaient
	// l'ownership (ADR 0029) : n'importe qui pouvait déclencher le sync de
	// n'importe quel joueur. Protégées par RequireAuth + RequireAdmin comme le
	// groupe /admin. En mode demo/single-user les middlewares no-opent (onboarding
	// préservé) ; en multi-user, seul un admin peut déclencher.
	// « Synchroniser maintenant » (Réglages › Données & Médias) : lance le cycle de l'ordonnanceur, le même
	// que le cycle périodique, pour tous les joueurs suivis. Ouvert à tout joueur connecté (RequireAuth seul :
	// le cycle ne prend aucun paramètre, il ne vise aucun joueur choisi par l'appelant) ; refusé en démo par
	// RequireAuth. Sans ordonnanceur câblé (démo, rendu du contrat), la route est montée et répond 503.
	var syncNow port.SyncNowService
	if autoSyncScheduler != nil {
		syncNow = autoSyncScheduler
	}
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode))
		handlers.NewSyncNowHandler(syncNow).Mount(r, apiOpt) // POST /sync/now, GET /sync/cycle
		// Le reste du groupe est réservé à l'administrateur (RequireAuth puis RequireAdmin).
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireAdmin(cfg.DemoMode, cfg.AuthMode, users))
			syncH.MountInitialAndAll(r, apiOpt) // POST /sync/initial, /sync/all (Huma)
			// Sprint 51-B3 : Pipeline backfill (weapon kills + détection des autres types).
			// Audit ownership 2026-06-08 (PR-A) : backfill lit player_slug dans le BODY
			// (hors chokepoint /players/{slug}) → opération lourde sur un joueur arbitraire.
			// Aligné sur /sync/* : admin-gated (no-op en single-user ; refusé en démo).
			handlers.NewBackfillHandler(syncJobs).Mount(r, apiOpt) // POST /backfill/start
		})
	})

	// État de l'historique d'un joueur, par titre suivi (nombre de matchs rangés, plus ancien, rattrapage en
	// cours ou complet, dernière passe, prochaine passe) : lecture seule, montée sous /players/{player_slug}
	// (garde de propriété héritée). Sans ordonnanceur câblé (démo, rendu du contrat), la route est montée et
	// répond 503.
	var historySvc port.HistorySyncService
	if autoSyncScheduler != nil {
		historyRepo := historyrepo.New(
			func(titleSlug, gamertag string) string { return config.PlayerDBPath(cfg, titleSlug, gamertag) },
			func(titleSlug string) platform_duckdb.SharedReader {
				return playerresolve.SharedReaderForTitle(cfg, titleSlug)
			}).WithLimit(cfg.HistoryLimitFor)
		historySvc = service.NewHistorySyncService(cfg, historyRepo, autoSyncScheduler, func(titleSlug string) string {
			if desc := titleRegistry.Get(titleSlug); desc != nil {
				return desc.Name
			}
			return ""
		})
	}
	syncHistoryH := handlers.NewSyncHistoryHandler(historySvc)

	// OpenSpartan import (Sprint OpenSpartan PR 3.B + commit 15 sprint B1) :
	// multipart upload du .db SQLite OpenSpartan, validation XUID via session
	// SSO, exécution asynchrone via jobStore. Skipped en mode démo.
	//
	// Acquisition shared à la demande via cfg.SharedProvider — plus de handle
	// RW persistant au boot. Empêche le conflit "different configuration"
	// (Provider tient shared en RO steady state, OpenReadWriteShared au boot
	// échouait). OpenSpartan import = flow d'onboarding rare (un user qui
	// importe ses données), pas de raison d'ouvrir RW au boot.
	if !cfg.DemoMode {
		osImportSvc := service.NewOpenSpartanImportService(importstore.NewSharedAcquirer(cfg.SharedProvider, config.SharedDBPath(cfg, "")))
		osPostImportSvc := service.NewOpenSpartanPostImportService(cfg, importstore.NewPostImportStore(cfg.SharedProvider))
		osCfg := handlers.OpenSpartanImportConfig{
			ImportService:     osImportSvc,
			PostImportService: osPostImportSvc,
			JobStore:          jobStore,
			StashDir:          filepath.Join(cfg.Roots().Data, "players"),
		}
		// Trigger de convergence events immédiat post-import (réutilise le pool
		// d'auth du scheduler). Conditionnel : éviter un typed-nil dans l'interface
		// si le scheduler n'est pas câblé. nil → backfill repris au prochain cycle.
		if autoSyncScheduler != nil {
			osCfg.Convergence = autoSyncScheduler
		}
		osImportH := handlers.NewOpenSpartanImportHandler(osCfg)
		// S3 (lot S) : import MUTANT (upload d'un .db → shared_matches). La revue
		// exhaustive route→garde a trouvé cette route sur `r` nu (hors du groupe
		// RequireAuth+RequireAdmin fermé plus haut) : seul `!cfg.DemoMode` la
		// protégeait. RequireAuth par cohérence avec /setup et /sync (la validation
		// XUID interne via session SSO est conservée). No-op si auth non activée
		// (single-user) ; en multi-user, réservé aux utilisateurs connectés.
		r.With(middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode)).
			Post("/import/openspartan", osImportH.StartImport)
	}

	// Galerie médias — version de flux pour polling léger
	handlers.NewMediaFeedVersionHandler().Mount(r, apiOpt) // GET /media/feed-version (Huma)

	// Assets cache-aside unifiés (médailles, maps, battlepass, badges de défi).
	// Couche d'abstraction DefaultResolver : local-first → API-fallback + DuckDB index.
	r.Get("/assets/medals/{title_id}/{medal_id}/image", assetHandler.GetMedalImage)
	r.Get("/assets/maps/{title_id}/{map_id}/image", assetHandler.GetMapImage)
	r.Get("/assets/maps/{title_id}/{map_id}/hero", assetHandler.GetMapHero)
	r.Get("/assets/maps/{title_id}/{map_id}/thumb", assetHandler.GetMapThumb)
	r.Get("/assets/battlepass/{subdir}/*", assetHandler.GetBattlePassImage)
	r.Get("/assets/challenge-badge/{title_id}/{badge_id}", assetHandler.GetChallengeBadge)
	r.Get("/assets/spartan/{image_type}/{title_id}/*", assetHandler.GetSpartanImage)

	// Asset Drawer — toujours enregistré ; renvoie [] si metaDB indisponible (best-effort).
	// Les 2 branches sont sur Huma (Phase 3b) : handler réel gaté par capability, ou
	// fallback vide. if/else mutuellement exclusif → pas de double-registration.
	if assetMetaHandler != nil {
		assetMetaHandler.Mount(r, apiOpt) // GET /assets/{title_id}/{maps,weapons}
	} else {
		handlers.NewEmptyAssetMetadataHandler().Mount(r, apiOpt) // fallback Huma → []
	}
	// Référentiel des pictogrammes d'arme : indépendant de la metadata DB, toujours monté.
	d.killIconsHandler.Mount(r, apiOpt) // GET /assets/{title_id}/kill-sources

	// Sélection par titre (Pass B.5) : activer / mettre en pause / purger un
	// titre d'un joueur. Owner-gated SANS RequireActiveTitle (doit fonctionner
	// sur un titre coming_soon/archivé, ex. purger un jeu qu'on vient de
	// désactiver). TitleSlugFromPath aligne le titre du ctx sur le titre CIBLÉ
	// (param de path) afin que la garde d'ownership raisonne sur ce titre et
	// non sur le header (anti-bypass).
	r.Route("/profiles/{player_slug}/titles/{slug}", func(r chi.Router) {
		titleOpt := humacore.WithSharedDoc(d.humaSharedConfig, apiV1BasePath+"/profiles/{player_slug}/titles/{slug}")
		r.Use(middleware.TitleSlugFromPath(titleRegistry, "slug"))
		r.Use(ownershipMW)
		// Le suivi live suit le profil : pause/purge retirent le couple du watcher,
		// réactivation le remet (revue adversariale du 2026-09-16, P1).
		handlers.NewTitleSyncHandler(profileService).
			WithWatcher(func() handlers.TitleWatcher {
				// DaemonController ne porte pas RemovePlayerTitle : même assertion
				// que buildPlayerDirectory pour WatchedReader. nil si pas de daemon.
				if tw, ok := daemon.(handlers.TitleWatcher); ok {
					return tw
				}
				return nil
			}).
			WithPlayerLookup(func(titleSlug, playerSlug string) (domain.PlayerSummary, bool) {
				players, err := cfg.LoadPlayers(titleSlug)
				if err != nil {
					slog.Warn("title sync: profils illisibles pour aligner le suivi live", "err", err, "titleSlug", titleSlug)
					return domain.PlayerSummary{}, false
				}
				for _, p := range players {
					if p.PlayerSlug == playerSlug {
						return p, true
					}
				}
				return domain.PlayerSummary{}, false
			}).
			Mount(r, titleOpt)
	})

	// Endpoints P1 : pages par joueur (Sprint 37 — DI via wire.ServiceRegistry)
	r.Route("/players/{player_slug}", func(r chi.Router) {
		// V72-01 / H1 : préfixe de document du chokepoint player-scoped. Réutilisé par
		// tous les Mount de ce bloc, y compris les sous-groupes capability (r.Group ne
		// change pas le préfixe de path, seulement les middlewares).
		playerOpt := humacore.WithSharedDoc(d.humaSharedConfig, apiV1BasePath+"/players/{player_slug}")
		// MT-22 (PMT-8) : gate du cycle de vie du titre. Un titre courant
		// coming_soon/archived/inconnu → 503 title_unavailable (machine-readable)
		// au lieu de servir des données. No-op aujourd'hui (seul halo_infinite
		// actif). Avant la garde de propriété : indisponibilité du titre =
		// plus fondamental que l'appartenance du joueur.
		r.Use(middleware.RequireActiveTitle(titleRegistry))

		// Budget d'attente court des lectures shared user-facing : une page échoue
		// vite (503 Retry-After) au lieu de pendre jusqu'à 30s quand un sync tient
		// le writer RW. Ne borne QUE l'attente d'un swap, pas l'exécution des
		// requêtes (cf. sharedprovider.WithSwapWaitBudget). Chokepoint unique des
		// routes player-scoped, donc couvre toutes les pages.
		r.Use(middleware.UserFacingReadBudget(0))

		// Garde d'AUTHENTIFICATION des écritures (audit 2026-08-04). Répond à
		// « es-tu connecté ? » — question que la garde de propriété ci-dessous ne
		// pose pas. Placée AVANT elle pour qu'un visiteur anonyme reçoive un 401
		// auth_required (que le client sait traduire en reconnexion) plutôt qu'un
		// 403 player_forbidden trompeur. Les LECTURES ne sont pas touchées.
		r.Use(middleware.RequireAuthForMutations(cfg.DemoMode, cfg.AuthMode))

		// Couche A (ADR 0029) : garde de propriété joueur. Chokepoint unique —
		// 403 player_forbidden si l'utilisateur courant ne possède pas le slug.
		// Transparent en mode demo / auth non activée. Toute route player-scoped
		// DOIT rester montée sous ce groupe pour être protégée.
		r.Use(ownershipMW)

		// Couche B (ADR 0029) sur les routes d'un match : 404 match_not_participant
		// quand le joueur du chemin n'a pas joué le match (middleware de ROUTE, r.With).
		participated := middleware.RequireMatchParticipation(reg.MatchParticipation)

		filters := handlers.NewFiltersHandler(reg.Filters)
		filters.Mount(r, playerOpt)

		// Amis du joueur (liste par profil, D1/D4) : lecture pour qui accède au
		// profil, écriture pour le propriétaire direct ou un admin. Le recompute
		// is_with_friends du joueur suit chaque écriture.
		friendsHandler := handlers.NewFriendsHandler(friendStore, users,
			handlers.PlayerXUIDResolver(playerOwnershipXUIDResolver(cfg)),
			playerGamertagResolver(cfg), cfg.DemoMode, cfg.AuthMode).
			WithRecomputer(friendsOrchestrator).
			WithNotifications(reg.NotificationsEmitter, cfg.AppSettingsPath)
		friendsHandler.Mount(r, playerOpt)

		mh := handlers.NewMatchHistoryHandler(reg.MatchHistoryCtx)
		mh.Mount(r, playerOpt) // POST /pages/match-history/query (export CSV reste chi, plus bas)

		// P6.3 : guard de capability — career routes nécessitent CapCareer.
		// Migré vers Huma (Phase 3b) : Mount sur le sous-groupe capability
		// (humacore.NewAPI hérite du middleware RequireCapability + ownership).
		career := handlers.NewCareerHandler(reg.Career, reg.MatchHistoryCtx)
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireCapability(titleRegistry, titlePkg.CapCareer))
			career.Mount(r, playerOpt)
		})

		// Achievements (Xbox bilingues) : guard CapAchievements.
		achievements := handlers.NewAchievementsHandler(reg.Achievements)
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireCapability(titleRegistry, titlePkg.CapAchievements))
			achievements.Mount(r, playerOpt)
		})

		// Sprint 8 : Match View + Explorer
		// WithMediaURLs : transforme les chemins média de l'onglet médias en
		// URLs servables, comme la galerie (settingsStore + repoRoot déjà en portée).
		mv := handlers.NewMatchViewHandler(reg.MatchView).
			WithMediaURLs(settingsStore, cfg.RepoRoot).
			WithMediaAudience(mediaAudience)
		mv.Mount(r.With(participated), playerOpt)

		// Rejeu 2D (vue du dessus) — artefact pré-construit servi tel quel ; 404 si
		// absent POUR CE MATCH. DEUX PORTES, et elles disent deux choses différentes
		// (décision utilisateur du 2026-09-05, registre D1/L2) :
		//   - CapReplay : « ce TITRE a-t-il un rejeu ? » — un titre sans décodeur de
		//     film ne produit aucun artefact, donc ses quatre routes /replay* rendent
		//     un 503 capability_unavailable, jamais un 404 qui se lirait « ce match-là
		//     n'en a pas » ;
		//   - la présence d'artefact : « CE MATCH en a-t-il un ? » — 404, inchangé.
		// La porte de PRODUCTION est sa jumelle data-level `film.replay_artifact`
		// (capabilities.toml) : pas de clé, pas de cuisson (sync/replayartifacts).
		// Hors démo, ces routes sont servies comme les autres routes joueur (propriété du joueur,
		// participation au match). En démo, ReplayGate (handlers/replay_demo_gate.go) ne laisse
		// passer que la liste des rejeux figés.
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireCapability(titleRegistry, titlePkg.CapReplay))
			r.Use(handlers.ReplayGate(demoReplayGate(reg)))
			replayHandler := handlers.NewReplayHandler(reg.Replay, replayview.EncodeColumns)
			replayHandler.Mount(r.With(participated), playerOpt)
			// L'IMAGE « VUE 3D » d'une carte, rendue par la scène du poste et déposée par la page : bureau seulement.
			mountReplayVue3D(r, cfg, replayHandler, participated)
			// Le CONTEXTE DE MATCH du rejeu (en-tête, tableau de score, fil, médias) : lu par la
			// seule page de rejeu, il vit sous ses gardes — même handler que la vue match, dont
			// il partage le service et la transformation des médias.
			mv.MountReplayContext(r.With(participated), playerOpt)
			// La GENERATION a la demande du rejeu d un match qui n en a pas (bureau et poste de developpement) : sous les
			// memes gardes, et seulement sous la capacite GenerateReplays.
			mountReplayGeneration(r, cfg, reg.ReplayGeneration, participated, playerOpt)
			// La PREPARATION DU REJEU 3D (etat, demande, annulation, document complet de la scene) : bureau seulement.
			mountReplay3D(r, cfg, replay3DRoutes{
				control: reg.Replay3D(), xuid: handlers.PlayerXUIDResolver(playerOwnershipXUIDResolver(cfg)),
				newDoc: reg.ReplayFullDocument, supports: titleCapability(fieldMappingsRegistry, games.CapFilmReplay3D),
				participated: participated,
			}, playerOpt)
			// La SEQUENCE D UNE MORT (onglet Tactique, vue D) lit les memes trajectoires : elle vit sous
			// les MEMES gardes que le rejeu, pour qu elle soit servie dans les memes conditions.
			handlers.NewTacticalSequenceHandler(reg.Tactical).Mount(r, playerOpt)
		})

		// Canonical MatchEvents (Phase 3) : GET .../matches/{match_id}/events —
		// timeline d'events on-demand (kill-feed/timeline), capability-gated.
		handlers.NewMatchEventsHandler(reg.MatchEvents).Mount(r.With(participated), playerOpt)

		// Temps forts des matchs : GET .../matches/{match_id}/highlights (tous les joueurs du film, sous la garde de
		// participation au match) et POST .../pages/highlights/query (liste d'un périmètre, onglet Médias). Sous la
		// capacité de titre `highlights` : un titre qui n'en produit pas répond 503 capability_unavailable.
		highlightsHandler := handlers.NewHighlightsHandler(reg.MatchHighlights, reg.HighlightsScope)
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireCapability(titleRegistry, titlePkg.CapHighlights))
			highlightsHandler.MountMatch(r.With(participated), playerOpt)
			highlightsHandler.MountScope(r, playerOpt)
			// La DEMANDE DE CLIPS d'un moment (file de rendu du bureau) : sous les memes gardes, et seulement sous la
			// capacite RenderClips.
			mountClipsRequest(r, cfg, reg.ClipQueue(), playerOpt)
		})

		// Onglet Tactique : POST .../tactical/maps + POST .../tactical/{map_id}/raster
		// (les deux LECTURES, en POST depuis le 2026-09-06 : leur périmètre est une
		// LISTE de match_id, qui ne tient pas dans une query string)
		// + GET .../tactical/{map_id}/background{,.png} (le fond de carte de la grille,
		// servi par reg.Replay — la seule cascade carte -> fond du dépôt).
		//
		// LES DEUX POST SONT DES LECTURES, ET C'EST DÉCLARÉ AILLEURS : ils sont exemptés
		// de la garde d'écriture du groupe par le préfixe `/tactical/` de
		// `middleware.readOnlyPostPrefixes` (comme `/pages/` et `/filters/`). Sans cette
		// entrée, un visiteur anonyme recevrait un 401 sur une simple lecture. L'ownership
		// joueur (ADR 0029) et la protection CSRF du groupe, eux, s'appliquent inchangés :
		// c'est bien la seule garde « écriture » qui est levée, pas l'accès.
		// Hors sous-groupe capability de TITRE : le gating est DATA-LEVEL
		// (film.kill_positions / film.kill_source, lues par le service sur la
		// CapabilityMap de l'adapter) — un titre sans positions mesurées reçoit un
		// 503 propre, et la grille des cartes reste servie. Côté web l'onglet est
		// gated par la capability de titre `replay` (FeatureGate / RouteCapabilityGate).
		handlers.NewTacticalHandler(reg.Tactical, reg.Replay).Mount(r, playerOpt)

		// Phase 4 plan engagement : score + courbe par match + profil + timeseries + squad
		// + admin recompute. Toutes les routes sont gated par CapEngagement
		// (titre doit declarer la capability — halo_infinite=oui, autres=non
		// par defaut, degradation gracieuse via 503 capability_unavailable,
		// cf. middleware.RequireCapability).
		eng := handlers.NewEngagementHandler(reg.Engagement)
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireCapability(titleRegistry, titlePkg.CapEngagement))
			eng.Mount(r.With(participated), playerOpt)
			// Recalcul forcé : administration seulement.
			eng.MountAdmin(r.With(
				middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode),
				middleware.RequireAdmin(cfg.DemoMode, cfg.AuthMode, users),
			), playerOpt)
		})

		explorer := handlers.NewExplorerHandler(reg.ExplorerCtxWithAuth, reg.MatchHistoryCtx)
		explorer.Mount(r, playerOpt) // player-query + matches-query (2 routes)

		// Sprint 9 : Sessions
		sessions := handlers.NewSessionsHandler(reg.Sessions)
		sessions.Mount(r, playerOpt)
		sessionPage := handlers.NewSessionPageHandler(reg.SessionPage)
		sessionPage.Mount(r, playerOpt)

		// Sprint 10 : Stats/Séries temporelles
		stats := handlers.NewStatsHandler(reg.Stats)
		stats.Mount(r, playerOpt)

		// Sprint 11 : Accueil/Home + Battle Pass (migrés Huma ; en-têtes de cache
		// ETag/max-age/no-store posés dans les Output). Le défunt GET /challenges
		// (doublon de collision avec le module Prestige) a été retiré : la home web
		// lit les défis via le payload season pass (pages/palmares/season-pass).
		home := handlers.NewHomeHandler(reg.HomeCtxWithAuth, settingsStore)
		home.Mount(r, playerOpt)

		// Season Pass (palmares)
		seasonPass := handlers.NewSeasonPassHandler(reg.SeasonPassCtxWithAuth)
		seasonPass.Mount(r, playerOpt)

		// Relations (hub Communauté > Relations) — page transverse non gatée.
		relations := handlers.NewRelationsHandler(reg.RelationsCtx)
		relations.Mount(r, playerOpt)

		// Sprint 12 : Escouade | Sprint 55 D1 : Synthèse → handler autonome
		squad := handlers.NewSquadHandler(reg.SquadCtx)
		squad.Mount(r, playerOpt)

		// Phase 1 chunk S1b : Squad V2 (multi-coéquipiers, fondations Phase 0)
		squadV2 := handlers.NewSquadV2Handler(reg.SquadV2Ctx)
		squadV2.Mount(r, playerOpt)

		// Sprint 55 D1 : SynthesisHandler extrait de SquadHandler (frontière produit)
		synthesis := handlers.NewSynthesisHandler(reg.SynthesisCtx)
		synthesis.Mount(r, playerOpt)

		// Sprint 13 → Sprint 32 : Citations + Commendations + Médias → POST.
		// /pages/citations (moteur de citations CALCULÉES) est gardée par CapCitations :
		// 503 capability_unavailable pour un titre qui sert des commendations natives
		// (Halo 5). /pages/commendations reste ouverte à tous les titres.
		citations := handlers.NewCitationsHandler(reg.CitationsCtx,
			middleware.RequireCapability(titleRegistry, titlePkg.CapCitations))
		citations.Mount(r, playerOpt)

		// Page Médailles : catalogue complet du titre + compteur obtenu par joueur
		// (0 = jamais). Title-agnostic (resolver de catégorie par titre, baseline défaut).
		medals := handlers.NewMedalsHandler(reg.MedalsCtx)
		medals.Mount(r, playerOpt)

		// AXE B : Totaux à vie des commendations NATIVES (Halo 5). Title-agnostic
		// (loader type-asserté depuis l'adapter ; titre sans capability → vide).
		commendationTotals := handlers.NewCommendationTotalsHandler(reg.CommendationTotalsCtx)
		commendationTotals.Mount(r, playerOpt)

		// P6.3 : guard de capability — media routes nécessitent CapMedia.
		media := handlers.NewMediaHandler(reg.Media, reg.MediaUpload, cfg.RepoRoot).
			WithSettingsStore(settingsStore).
			WithMediaDeleteSource(cfg.MediaDeleteSource).
			// Confirmation d'une disparition massive : la passe d'indexation du joueur est relancée
			// sur les réglages vivants, comme après une synchronisation.
			WithMediaRescan(func(ctx context.Context, gamertag string) {
				service.NewLiveMediaScanHook(cfg, settingsStore, gamertag)(ctx)
			}).
			// Multi-user authentifié : un like sans joueur courant en session est
			// refusé (401) au lieu d'être écrit comme like anonyme non attribuable.
			WithAuthEnforced(authz.Enforced(cfg.DemoMode, cfg.AuthMode)).
			// Demandeur des écritures (suppression, like, association) : le profil possédé
			// par l'utilisateur de la session, jamais son joueur courant (C4-1).
			WithRequester(requesterPlayerSlugResolver(cfg, users)).
			WithUserLookup(users).
			WithAuthorsContext(reg.MediaPlayerCtx, func(_ context.Context, titleSlug string) ([]domain.PlayerSummary, error) {
				return cfg.LoadPlayers(titleSlug)
			}).
			WithNotificationsEmitterFactory(reg.NotificationsEmitter).
			WithMediaRecipientResolver(reg.MediaRecipientResolver(cfg)).
			WithMediaAudience(mediaAudience)
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireCapability(titleRegistry, titlePkg.CapMedia))
			// 5 routes JSON migrées vers Huma (pages/media, likes, match-candidates,
			// associate, authors). humacore.NewAPI(r) hérite de CapMedia + ownership/title.
			media.Mount(r, playerOpt)
			// /media/reassociate supprimé en revue 2026-04-29 P0.2 Q6 (doublon non utilisé,
			// le front consomme /media/associate seulement).
			// upload (multipart) + files (serve binaire) restent chi — hors scope JSON.
			r.Post("/media/upload", media.PostUploadMedia)
			r.Get("/media/files/*", media.ServeMediaFile)
		})

		// Sprint 32 : Match History export (CSV — reste chi, hors scope migration
		// JSON ; explorer matches-query est migré dans explorer.Mount ci-dessus).
		r.Get("/pages/match-history/export", mh.Export)

		// Sprint 33 : Teammates (contrat FastAPI)
		teammates := handlers.NewTeammatesHandler(reg.TeammatesCtx)
		teammates.Mount(r, playerOpt)

		// Sprint 33 : Timeseries (contrat FastAPI)
		timeseries := handlers.NewTimeseriesHandler(reg.Timeseries)
		timeseries.Mount(r, playerOpt)

		// Tendances : évolution du joueur par horizon (vues Solo et Escouade)
		trends := handlers.NewTrendsHandler(reg.Trends, reg.SquadTrendsCtx)
		trends.Mount(r, playerOpt)

		// Exclusion manuelle de matchs non pertinents
		// NOTE : GET /match-exclusions supprimé en revue 2026-04-29 P0.2 Q6
		// (orphelin côté front, vue admin jamais implémentée).
		excl := handlers.NewMatchExclusionHandler(reg.MatchExclusion)
		excl.Mount(r.With(participated), playerOpt)

		// Système de notifications in-app (per-player). Données privées du profil : la
		// garde de route RequirePlayerOwner les réserve au propriétaire (ou à l'admin),
		// lecture comprise ; un co-membre de groupe n'y accède pas (ADR 0029).
		notifH := handlers.NewNotificationsHandler(reg.Notifications)
		notifH.Mount(r.With(middleware.RequirePlayerOwner(playerAccess)), playerOpt)

		// Couche progression V2 (Ascension) — streaks / records / milestones (ADR 0014).
		progressionResolve := func(ctx context.Context, slug string) (*platform_duckdb.PlayerDB, error) {
			return reg.Resolve()(ctx, slug)
		}
		profileResolve := func(ctx context.Context, slug string) (port.ProfileStore, string, error) {
			pdb, err := reg.Resolve()(ctx, slug)
			if err != nil {
				return nil, "", err
			}
			return profilerepo.ForPlayer(pdb), pdb.XUID, nil
		}
		progressionH := handlers.NewProgressionHandler(service.NewProgressionService(progressionStoreResolver(reg.Resolve())), titlePkg.DefaultSlug)
		progressionH.Mount(r, playerOpt)

		// Coach Advisor — proposals coach proactives (ADR 0020 Phase 9).
		// Resolver compose PlayerDB + bundles → coach_advisor.Service.
		coachResolve := func(ctx context.Context, slug string) (coach_advisor.Service, string, error) {
			pdb, err := reg.Resolve()(ctx, slug)
			if err != nil {
				return nil, "", err
			}
			if pdb == nil || pdb.Player == nil {
				return nil, "", nil
			}
			ab := reg.CoachAdvisorBundle()
			pb := reg.PrestigeBundle()
			if ab == nil || pb == nil {
				return nil, pdb.XUID, nil
			}
			prestigeSvc, perr := pb.ServiceForPlayer(ctx, slug)
			if perr != nil {
				return nil, pdb.XUID, nil
			}
			return ab.ServiceForPlayer(pdb, pb.TemplateRepoForCoach(), prestigeSvc), pdb.XUID, nil
		}
		coachH := handlers.NewCoachProposalsHandler(coachResolve, titlePkg.DefaultSlug)
		coachH.Mount(r, playerOpt)

		// PlayerProfile V1 (Ascension) — endpoint /profile complet.
		// Cf. PLAN_PLAYER_PROFILE_ASCENSION.md §8.1.
		var awardSet *mappings.AwardMappingSet
		// V2 §2 : injection optionnelle du mapping awards→axes (Section A1 radar).
		// Chargement lazy depuis config/titles/{slug}/mappings/awards.toml.
		// Absence du fichier ou erreur de parse : log + fallback V1 silencieux.
		awardsPath := filepath.Join(cfg.RepoRoot, "config", "titles", titlePkg.DefaultSlug, "mappings", "awards.toml")
		if loaded, err := mappings.LoadAwardsFromFile(awardsPath); err != nil {
			slog.Warn("player_profile_awards_load_failed", "path", awardsPath, "err", err)
		} else {
			slog.Info("player_profile_awards_loaded",
				"path", awardsPath, "awards_count", len(loaded.All()))
			awardSet = loaded
		}
		profileH := handlers.NewPlayerProfileHandler(profile.NewPlayerService(profileResolve, awardSet), titlePkg.DefaultSlug)
		profileH.Mount(r, playerOpt)

		// Pattern Engine v3 (PLAN_PATTERN_ENGINE.md phases 1-3).
		// GET /api/v1/players/{player_slug}/patterns?n=50
		// Le handler dépend de port.PatternsRepository : on adapte le
		// ProgressionResolver (→ PlayerDB) en résolveur de repo DuckDB.
		patternsRepoResolve := func(ctx context.Context, slug string) (port.PatternsRepository, error) {
			pdb, err := progressionResolve(ctx, slug)
			if err != nil {
				return nil, err
			}
			return reg.PatternsRepo(pdb), nil
		}
		patternsH := handlers.NewPatternsHandler(patternsRepoResolve, titlePkg.DefaultSlug)
		patternsH.Mount(r, playerOpt)

		// ImprovementCampaign V1 — endpoints start/active/pause/close/abandon.
		// Cf. PLAN_PLAYER_PROFILE_ASCENSION.md §4.5 + §5.1.
		campaignH := handlers.NewCampaignHandler(service.NewCampaignService(campaignScopeResolver(reg.Resolve())), titlePkg.DefaultSlug)
		campaignH.Mount(r, playerOpt)

		// Match favoris (shared_social.duckdb)
		fav := handlers.NewMatchFavoriteHandler(reg.Social)
		fav.Mount(r.With(participated), playerOpt) // PATCH /matches/{match_id}/favorite

		// Module Prestige — routes derrière le réglage prestige_enabled (cfg.PrestigeEnabled).
		// Le bundle a été initialisé au boot ; si nil ou flag off, routes non montées.
		//
		// V721-04 — contrat publié : le document OpenAPI est rendu depuis un routeur
		// de DÉMO à racine isolée, qui n'a NI shared_social.duckdb NI metadata.duckdb
		// → NewPrestigeBundleAt échoue → bundle nil. Les 29 routes Prestige
		// disparaissaient donc du contrat MALGRÉ PrestigeEnabled=true. On les monte
		// quand même : LazyPrestigeService est nil-safe (serviceAndPlayerDB renvoie
		// « bundle not initialized ») — aucune panique possible, seulement des
		// lectures en erreur sur une racine sans données, ce qui est le cas nominal
		// d'un harnais de génération de contrat. La démo DÉPLOYÉE, elle, a bien ses
		// bases (cf. cfg.PrestigeBundleDBPaths + seed-demo) et sert de vraies données.
		// Le flag reste souverain, et hors démo la condition est INCHANGÉE.
		if cfg.PrestigeEnabled && (prestigeBundle != nil || cfg.DemoMode) {
			lazy := wire.NewLazyPrestigeService(prestigeBundle, nil)
			appPlayers := func(context.Context) ([]domain.PlayerSummary, error) {
				return cfg.LoadPlayers()
			}
			// Garde d'autorisation acteur (ADR 0029 étendu aux routes squad
			// top-level) : created_by/requested_by/user_id doivent désigner un
			// profil que la session peut LIRE pour une lecture, ÉCRIRE pour une
			// écriture (classification posée par la garde de propriété du groupe).
			// Même décision que RequirePlayerOwnership. Transparent en demo / auth
			// désactivée.
			squadActorGuard := func(ctx context.Context, actorSlug string) bool {
				granted, _ := playerAccess.Allows(ctx, middleware.GetSession(ctx), actorSlug,
					middleware.RequestWrites(ctx))
				return granted
			}
			// Migré vers Huma (Phase 3b) : 26 routes (challenges/arcs/prestige/
			// templates/squads/squad-challenges/pilot-mode) via ph.Mount.
			ph := handlers.NewPrestigeHandler(lazy, appPlayers).WithActorGuard(squadActorGuard)
			// Migré vers Huma (Phase 3b) : tout passe par ph.Mount. Les 2 routes
			// squad de main (PATCH/DELETE /squads/{squad_id} = Rename/Delete) sont
			// portées dans ph.Mount côté handlers (prestige.go). +1 route Lot 3
			// (DELETE /squad-challenges/{id} = abandon) → 29 routes au total.
			//
			// Câblage du player_slug du chemin dans le contexte de résolution
			// Prestige (prestigePlayerSlugCtx) : répare les routes {id} et clôt le
			// BOLA objet-level par isolation player DB. Rationale : voir le doc du
			// middleware (prestige_player_slug_mw.go). Les défis d'escouade
			// (shared_social) sont gardés à part par assertMemberUser.
			r.Group(func(r chi.Router) {
				r.Use(prestigePlayerSlugCtx)
				ph.Mount(r, playerOpt)
			})
			slog.Info("prestige_routes_mounted", "endpoints_count", 28)
		}

		// Sprint 54 : Compare joueur vs joueur
		compare := handlers.NewCompareHandler(reg.Compare)
		compare.Mount(r, playerOpt)

		// Sprint 54 : Classement CSR (Leaderboard)
		leaderboard := handlers.NewLeaderboardHandler(reg.Leaderboard)
		leaderboard.Mount(r, playerOpt)

		// Sync delta par joueur
		syncH.MountDelta(r, playerOpt)   // POST /sync (Huma, sous /players/{player_slug})
		syncHistoryH.Mount(r, playerOpt) // GET /sync/history (Huma, sous /players/{player_slug})
	})

	// Endpoints P1 : répertoire gamertags
	// Sprint 49 : route inconditionnelle — retourne 503 si shared DB absente.
	// Migré vers Huma (Phase 3b, shape query-param ?q=).
	registerGamertagHuma(humaAPI, handlers.NewGamertagHandler(gamertagSvc), func(ctx context.Context) bool {
		return middleware.IsAuthenticatedCtx(ctx, cfg.DemoMode, cfg.AuthMode)
	})

	// Watcher présence Xbox RTA — RequireAuth + RequireAdmin.
	watcherAttempts := auth_platform.NewWatcherAttemptStore()
	watcherHandler := handlers.NewWatcherHandler(cfg, settingsStore, daemon, tokenProvider, watcherAttempts)
	r.Route("/watcher", func(r chi.Router) {
		watcherOpt := humacore.WithSharedDoc(d.humaSharedConfig, apiV1BasePath+"/watcher")
		r.Use(middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode))
		r.Use(middleware.RequireAdmin(cfg.DemoMode, cfg.AuthMode, users))
		// status/auth-status/subscriptions/auth-start migrés vers Huma (watcherHandler.Mount).
		watcherHandler.Mount(r, watcherOpt)
	})
	return xboxOAuthRoot
}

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

//nolint:funlen,gocyclo // phase de construction DI + montage diag racine : séquentiel.
func buildAPIV1Deps(r chi.Router, in apiV1Inputs) apiV1Deps {
	serverCtx := in.serverCtx
	cfg := in.cfg
	bootRepo := in.bootRepo
	bootSvc := in.bootSvc
	daemon := in.daemon
	tokenProvider := in.tokenProvider
	autoSyncScheduler := in.autoSyncScheduler
	backupScheduler := in.backupScheduler
	groupStore := in.groupStore
	friendStore := in.friendStore
	sessionStore := in.sessionStore
	attemptStore := in.attemptStore
	settingsStore := in.settingsStore
	jobStore := in.jobStore
	users := in.users
	invites := in.invites
	titleRegistry := in.titleRegistry

	fieldMappingsRegistry := mappings.NewRegistry()
	multiTitleSlugs := make([]string, 0)
	for _, td := range titleRegistry.NonArchived() {
		multiTitleSlugs = append(multiTitleSlugs, td.Slug)
	}
	if len(multiTitleSlugs) == 0 {
		multiTitleSlugs = []string{titlePkg.DefaultSlug}
	}
	for _, err := range fieldMappingsRegistry.LoadFromConfigDir(cfg.RepoRoot, multiTitleSlugs, slog.Default()) {
		slog.Warn("field_mappings_load_warning", "err", err)
	}

	// PMT-1 / MT-01 : câble le resolver d'hosts d'ingestion title-aware partagé.
	// Les clients d'ingestion (sync HaloAPIClient, haloadapter.Provider,
	// assets) routent désormais via [endpoints] de constants.toml (fallback const
	// Halo byte-identique pour halo_infinite).
	games.SetDefaultEndpointResolver(games.NewMappingsEndpointResolver(fieldMappingsRegistry, titlePkg.DefaultSlug))

	// PMT-5 / MT-06 : câble le resolver d'issues (outcome) title-aware partagé. Les
	// repos platform/duckdb bâtissent leurs agrégats wins/losses/draws via
	// [outcomes].raw_code (fallback littéral `outcome = N` byte-identique pour Halo).
	games.SetDefaultOutcomeResolver(games.NewMappingsOutcomeResolver(fieldMappingsRegistry, titlePkg.DefaultSlug))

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

	// Phase B multi-titres : resolver d adapters par titre + catalogues de rang
	// (extraits en buildTitleRuntime, K2a).
	tr := buildTitleRuntime(serverCtx, cfg, titleRegistry, fieldMappingsRegistry)
	titleResolver := tr.resolver
	hiRanks := tr.hiRanks
	rankImageURLsByTitle := tr.rankImages
	hiCaps := tr.hiCaps
	hiAssetURL := tr.hiAssetURL

	// P8.3 (revue 2026-04-29, ADR 0009) : error_tracker.Middleware retiré.
	// L'alerting Discord 500 / taux d'erreur n'est pas souhaité (commentaire
	// explicite en code). Code mort supprimé pour éliminer la confusion.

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

	reg := wire.NewServiceRegistry(cfg, tokenProvider).
		WithViewerResolver(requesterPlayerSlugResolver(cfg, users)).
		WithTitleResolver(titleResolver).
		WithCapabilities(hiCaps).
		WithSettingsStore(settingsStore).
		WithFriendStore(friendStore).
		WithRankCatalog(hiRanks).
		WithRankImageURLsByTitle(rankImageURLsByTitle).
		WithPlaylistLabelOverrides(playlistLabelOverrides).
		WithMapVariantSuffixes(mapVariantSuffixes).
		WithRegulationSeconds(regulationSeconds).
		WithRoundsDecide(roundsDecide).
		WithRadarRange(radarRange).
		WithScoreTimelineKind(scoreTimelineKind).
		WithReplay3D(wire.NewReplay3DService(cfg, settingsStore))
	// La préparation du rejeu 3D (file, index, garde d'espace) lit le registre des matchs et l'archive des films.
	reg.ConfigureReplay3D(titleCapability(fieldMappingsRegistry, games.CapFilmReplay3D))
	// Le rejeu 3D est offert à l'interface (commutateur, repère et filtre des listes) quand la scène est ouverte
	// et que le titre courant sait le fabriquer.
	if bootSvc != nil {
		supports3D := titleCapability(fieldMappingsRegistry, games.CapFilmReplay3D)
		bootSvc.WithReplay3DOffer(func(titleSlug string) bool { return reg.Replay3D().Opened() && supports3D(titleSlug) })
		// Le rendu de clips est offert quand la scene est ouverte et que le titre courant produit des temps forts ;
		// la capacite de profil RenderClips (bureau) s'y ajoute dans le bootstrap.
		bootSvc.WithClipsOffer(func(titleSlug string) bool {
			desc := titleRegistry.Get(titleSlug)
			return reg.Replay3D().Opened() && desc != nil && desc.HasCapability(titlePkg.CapHighlights)
		})
	}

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
	wire.RegisterAdditionalTitles(titleRegistry, titleResolver, reg, fieldMappingsRegistry)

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
	reg.WithJobStore(jobStore)
	// Le magasin de sessions du routeur : la tâche de fond qui purge les sessions expirées (cmd/server) le lit ici.
	reg.WithSessionStore(sessionStore)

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

	// Assets du titre additionnel (Halo 5) chargés UNE FOIS depuis sa metadata isolée —
	// réutilisés par l'AssetMetadataHandler ET l'adapter TitleAssetURLAdapter ci-dessous
	// (K1g : supprime le double chargement metadata h5 au boot). Best-effort : nil si pas de seed.
	h5Maps, h5Weapons, h5Medals := loadTitleAssetDrawerData(
		config.MetadataDBPath(cfg, halo5.TitleSlug), halo5.TitleSlug)

	// AssetMetadataHandler (drawer) — construit hors NewRouter (K2a). nil si metadata
	// indisponible après retries (non fatal).
	assetMetaHandler := buildAssetMetadataHandler(cfg, hiAssetURL, titleRegistry, h5Maps, h5Weapons, h5Medals)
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
	mediaCtx, mediaCancel := context.WithTimeout(serverCtx, 5*time.Second)
	mediaStatus := inspectMediaTooling(mediaCtx).ToHealthStatus()
	mediaCancel()
	if bootSvc != nil {
		bootSvc.WithMediaH264Missing(mediaStatus.H264EncoderMissing)
	}
	healthH := handlers.NewHealthHandlerWithVersion(bootRepo, cfg.AppVersion).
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
		r.Use(middleware.RequireAdmin(cfg.DemoMode, cfg.AuthMode, users))
		r.Mount("/debug/vars", http.DefaultServeMux)
	})

	// PR 4 (fix routing OAuth) — Le redirect_uri Azure pointe sur le chemin racine

	return apiV1Deps{
		cfg:                   cfg,
		bootSvc:               bootSvc,
		reg:                   reg,
		fieldMappingsRegistry: fieldMappingsRegistry,
		attemptStore:          attemptStore,
		users:                 users,
		invites:               invites,
		sessionStore:          sessionStore,
		tokenProvider:         tokenProvider,
		groupStore:            groupStore,
		friendStore:           friendStore,
		settingsStore:         settingsStore,
		assetHandler:          assetHandler,
		assetMetaHandler:      assetMetaHandler,
		killIconsHandler:      killIconsHandler,
		gamertagSvc:           gamertagSvc,
		prestigeBundle:        prestigeBundle,
		serverCtx:             serverCtx,
		daemon:                daemon,
		autoSyncScheduler:     autoSyncScheduler,
		authStore:             authStore,
		jobStore:              jobStore,
		titleRegistry:         titleRegistry,
		backupScheduler:       backupScheduler,
		healthHandler:         healthH,
		humaSharedConfig:      in.humaSharedConfig,
	}
}

// mountSPA sert le build Vite (LEVELUP_WEB_DIST) en catch-all /* (cf. handlers.NewSPAHandler), avec
// injection Open Graph sur index.html. Les routes /api/v1 sont montees AVANT (r.Route dans
// server.go) : un chemin /api/v1/* inconnu tombe sur le NotFound du sous-routeur, jamais
// ici. Inactif si WebDistDir vide ou index.html absent. Extrait de NewRouter (K2a).
func mountSPA(r chi.Router, serverCtx context.Context, cfg *config.AppConfig, reg *wire.ServiceRegistry) {
	dist := cfg.WebDistDir
	if dist == "" {
		return
	}
	spa, ok := handlers.NewSPAHandler(dist, reg.ServeIndexWithOG)
	if !ok {
		slog.WarnContext(serverCtx, "LEVELUP_WEB_DIST défini mais index.html introuvable — SPA non montée", "dir", dist)
		return
	}
	r.Get("/*", spa)
	slog.InfoContext(serverCtx, "SPA: front React servi depuis le dist", "dir", dist)
}
