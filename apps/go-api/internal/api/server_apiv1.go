// Package api — server_apiv1.go : assembleur DI de l'API v1 (montage /api/v1).
//
// mountAPIV1 monte les routes /api/v1 dans un ordre fixe, un domaine de routes par fichier
// (server_apiv1_*.go) ; buildAPIV1Deps (server_apiv1_deps.go) construit et câble les services et
// handlers qu'il consomme ; mountSPA branche le fallback SPA. Ces fichiers ne portent que de
// l'assemblage : dès qu'une VRAIE logique métier s'y glisse (calcul, transformation, décision autre
// que du wiring/routing), l'extraire dans un service/handler dédié (internal/service,
// internal/api/handlers, internal/api/wire).
package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/api/middleware"
	"levelup/go-api/internal/api/wire"
	"levelup/go-api/internal/authz"
	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games/mappings"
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

// apiV1Mount porte ce que les montages de /api/v1 partagent : le sous-routeur /api/v1, les dépendances
// de la portée NewRouter, et les gardes, options et résolveurs construits une fois en tête du montage
// (newAPIV1Mount) avant toute route.
type apiV1Mount struct {
	r                chi.Router
	d                apiV1Deps
	cfg              *config.AppConfig
	reg              *wire.ServiceRegistry
	users            *userstore.Store
	apiOpt           humacore.MountOption
	humaAPI          huma.API
	playerAccess     *middleware.PlayerAccess
	ownershipMW      func(http.Handler) http.Handler
	mediaAudience    handlers.MediaAudienceResolver
	instanceLockedFn func() bool
}

// mountAPIV1 monte les routes /api/v1 sur r, domaine par domaine, dans un ordre fixe : les services
// construits en chemin (annuaire des joueurs, jobs de synchronisation, installation du jeu) sont passés
// aux montages suivants qui les consomment. Rend le handler OAuth Xbox dont les routes racine
// /auth/xbox/* sont montées par l'appelant (nil hors mode "xbox").
func mountAPIV1(r chi.Router, d apiV1Deps) *handlers.XboxOAuthHandler {
	m := newAPIV1Mount(r, d)
	m.mountBootstrapAndDiag()
	m.mountTitleReferentials()
	m.mountHelpAndSession()
	xboxOAuthRoot, deviceCodeCompletion := m.mountAuth()
	m.mountUserAuthAndGroups()

	// ProfileService PARTAGÉ : writer UNIQUE de db_profiles.json. Le store
	// porte un verrou process par-instance → toutes les écritures (onboarding
	// setup ET réglages titre B.5) DOIVENT passer par la MÊME instance, sinon
	// deux read-modify-write concurrents pourraient s'écraser (lost update).
	profileService := service.NewProfileService(d.cfg.DBProfilesPath, d.cfg.RepoRoot).
		WithDBEvictor(func(playerDBPath string) { platform_duckdb.EvictAndCloseCached(playerDBPath) })
	// Annuaire des joueurs (ADR 0035) : UNE instance pour la lecture admin
	// (GET /admin/identities) ET l'écriture (POST /setup/players → Onboard,
	// D4). Construite ici parce que les deux points de montage en dépendent et
	// que le créateur de profil qu'elle porte est le writer unique ci-dessus.
	pdDeps := playerDirectoryDeps{
		cfg: d.cfg, users: d.users, tokens: d.authStore, groups: d.groupStore, daemon: d.daemon,
		profiles: profileService, credentials: deviceCodeCompletion,
	}
	// Une interface NON NIL portant un pointeur nil ne serait pas nil côté annuaire : le test est ici.
	if d.autoSyncScheduler != nil {
		pdDeps.cycle = d.autoSyncScheduler
	}
	playerDirectory := buildPlayerDirectory(pdDeps)

	m.mountAdmin(playerDirectory)
	m.mountInternal()
	gameInstall := m.mountDesktop()
	m.mountDiagAutoSync()
	friendsOrchestrator, syncJobs := m.buildSyncJobs()
	m.mountSettings(syncJobs, gameInstall)
	m.mountSetup(playerDirectory)
	syncH := m.mountJobsAndSync(syncJobs)
	syncHistoryH := m.buildSyncHistory()
	m.mountOpenSpartanImport()
	m.mountMediaAndAssets()
	m.mountProfileTitles(profileService)
	m.mountPlayers(playerRouteDeps{friends: friendsOrchestrator, syncH: syncH, syncHistory: syncHistoryH})
	m.mountGamertagAndWatcher()
	return xboxOAuthRoot
}

// newAPIV1Mount construit les gardes, options et résolveurs que les montages partagent, et enregistre la
// route du changelog en tête de bloc.
func newAPIV1Mount(r chi.Router, d apiV1Deps) *apiV1Mount {
	cfg := d.cfg
	users := d.users
	settingsStore := d.settingsStore
	// Garde de propriété joueur (ADR 0029), construite UNE fois et réutilisée par
	// tous les groupes player-scoped : /players/{slug}, /profiles/.../titles et les
	// diagnostics par joueur (lot S — csr-coverage, progression). Transparente en
	// démo / auth non activée. Source unique (règle ≤2 copies) : ne pas ré-inliner.
	// La décision (lecture : propriétaire, co-membre, admin ; écriture : propriétaire,
	// admin) est partagée avec la garde d'acteur Prestige et POST /session/context.
	playerAccess := middleware.NewPlayerAccess(cfg.DemoMode, cfg.AuthMode,
		playerOwnershipXUIDResolver(cfg), users, familyXUIDResolver(d.groupStore, users))
	ownershipMW := middleware.RequirePlayerOwnership(playerAccess)
	// Auteurs visibles des médias (galerie, fichiers, onglet Médias du match et du rejeu).
	mediaAudience := mediaAudienceResolver(service.NewMediaAudienceService(
		authz.Enforced(cfg.DemoMode, cfg.AuthMode) && users != nil,
		func(titleSlug string) ([]domain.PlayerSummary, error) { return cfg.LoadPlayers(titleSlug) },
		groupCoMembers(d.groupStore), users))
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
	return &apiV1Mount{
		r: r, d: d, cfg: cfg, reg: d.reg, users: users, apiOpt: apiOpt, humaAPI: humaAPI,
		playerAccess: playerAccess, ownershipMW: ownershipMW, mediaAudience: mediaAudience,
		instanceLockedFn: instanceLockedFn,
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
