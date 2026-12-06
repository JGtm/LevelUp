// server_apiv1_admin.go — montage /api/v1 : groupe /admin, protocole ouvrier /internal, routes de la
// coquille desktop, diagnostic de l'auto-sync, annuaire des gamertags et watcher.
package api

import (
	"context"
	"log/slog"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/api/middleware"
	"levelup/go-api/internal/api/wire"
	auth_platform "levelup/go-api/internal/platform/auth"
	platform_duckdb "levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/scene3d"
	"levelup/go-api/internal/service"
	"levelup/go-api/internal/service/gameinstall"
)

// mountAdmin monte le groupe /admin (RequireAuth + RequireAdmin) : comptes, invariants, contention,
// santé des jetons et du service, annuaire des identités, monitoring, titres et diagnostics.
func (m *apiV1Mount) mountAdmin(playerDirectory port.PlayerDirectory) {
	cfg, d, reg := m.cfg, m.d, m.reg
	// Admin : gestion utilisateurs + invitations (protégé par RequireAuth + RequireAdmin).
	adminHandler := handlers.NewAdminHandler(d.users, d.invites).WithSessions(d.sessionStore)
	m.r.Route("/admin", func(r chi.Router) {
		adminOpt := humacore.WithSharedDoc(d.humaSharedConfig, apiV1BasePath+"/admin")
		r.Use(middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode))
		r.Use(middleware.RequireAdmin(cfg.DemoMode, cfg.AuthMode, d.users))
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
		wire.MountAdminMonitoringRoutes(r, reg, d.autoSyncScheduler, d.jobStore, d.serverCtx, adminOpt)
		// Gestion des titres (PMT-14 volet A) : liste + détail (Status lifecycle
		// MT-22 enfin lu/exposé, capabilities + feature-matrix réutilisés de
		// 1.7a/b sans recalcul). Read-only, admin-gated, NoStore (reflète l'état
		// du registre des titres au boot).
		adminTitlesHandler := handlers.NewAdminTitlesHandler(d.titleRegistry, d.fieldMappingsRegistry, slog.Default())
		// /titles, /titles/{slug}, /titles/{slug}/toml-draft (Huma, NoStore).
		adminTitlesHandler.Mount(r.With(middleware.NoStore), adminOpt)
		// Diagnostic santé d'un titre (PMT-14 volet A — productise Phase 1.8) :
		// présence des mappings TOML + réalité DB (lignes des tables cœur),
		// read-only via port.TableInspector.
		adminTitleDiagHandler := handlers.NewAdminTitleDiagnosticHandler(
			service.NewTitleDiagnosticService(cfg.RepoRoot, platform_duckdb.NewTableInspector()).
				WithCapabilities(d.fieldMappingsRegistry),
			slog.Default(),
		)
		adminTitleDiagHandler.Mount(r.With(middleware.NoStore), adminOpt)
		// Diagnostic apparence Spartan ID (volet 2, Lot F du plan diag apparence) :
		// verdict par composant (bannière/emblème/backdrop/service tag) d'un joueur
		// suivi, à la demande. Read-only, AUCUNE écriture DB, NoStore (état courant).
		appearanceDiagHandler := handlers.NewAdminAppearanceDiagHandler(reg.DiagnoseAppearance)
		appearanceDiagHandler.Mount(r.With(middleware.NoStore, middleware.RequirePlayerSlugParam("player_slug")), adminOpt)
	})
}

// mountInternal monte le protocole ouvrier de la file de construction et la route d'arrêt propre.
func (m *apiV1Mount) mountInternal() {
	cfg, d, reg := m.cfg, m.d, m.reg
	// Protocole ouvrier de la file de construction (piste F). HORS du groupe
	// /admin : un ouvrier n'a ni session ni compte, il présente un jeton dédié qui
	// n'ouvre QUE ces quatre routes. Sans jeton configuré, elles répondent 503.
	// Cf. server_build_worker.go.
	// Le contrôle CSRF-par-origine est levé sur ce préfixe (et sur lui seul) par
	// applyTransverseMiddlewares : un ouvrier n'envoie pas d'Origin et n'a pas de
	// cookie à protéger. Le RESTE de la pile transverse s'applique normalement.
	m.r.Route(apiV1InternalSegment, func(r chi.Router) {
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
}

// mountDesktop monte les routes de la coquille desktop (chacune sous sa capacité de profil) ; rend le
// service d'installation du jeu, que les réglages réutilisent.
func (m *apiV1Mount) mountDesktop() *gameinstall.Service {
	r, cfg, reg, apiOpt := m.r, m.cfg, m.reg, m.apiOpt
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
	return gameInstall
}

// mountDiagAutoSync monte le diagnostic de l'auto-sync (loopback + admin).
func (m *apiV1Mount) mountDiagAutoSync() {
	cfg, d := m.cfg, m.d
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
	if d.autoSyncScheduler != nil || cfg.DemoMode {
		autoSyncH := handlers.NewAdminAutoSyncHandler(d.autoSyncScheduler, cfg, d.tokenProvider)
		m.r.Route("/_diag/auto-sync", func(r chi.Router) {
			autoSyncOpt := humacore.WithSharedDoc(d.humaSharedConfig, apiV1BasePath+"/_diag/auto-sync")
			r.Use(middleware.LoopbackOnly)
			r.Use(middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode))
			r.Use(middleware.RequireAdmin(cfg.DemoMode, cfg.AuthMode, d.users))
			autoSyncH.Mount(r, autoSyncOpt) // /snapshot, /run, /probe (loopback + admin)
		})
	}
}

// mountGamertagAndWatcher monte l'annuaire des gamertags et le groupe /watcher (RequireAuth +
// RequireAdmin).
func (m *apiV1Mount) mountGamertagAndWatcher() {
	cfg, d := m.cfg, m.d
	// Endpoints P1 : répertoire gamertags
	// Sprint 49 : route inconditionnelle — retourne 503 si shared DB absente.
	// Migré vers Huma (Phase 3b, shape query-param ?q=).
	registerGamertagHuma(m.humaAPI, handlers.NewGamertagHandler(d.gamertagSvc), func(ctx context.Context) bool {
		return middleware.IsAuthenticatedCtx(ctx, cfg.DemoMode, cfg.AuthMode)
	})

	// Watcher présence Xbox RTA — RequireAuth + RequireAdmin.
	watcherAttempts := auth_platform.NewWatcherAttemptStore()
	watcherHandler := handlers.NewWatcherHandler(cfg, d.settingsStore, d.daemon, d.tokenProvider, watcherAttempts)
	m.r.Route("/watcher", func(r chi.Router) {
		watcherOpt := humacore.WithSharedDoc(d.humaSharedConfig, apiV1BasePath+"/watcher")
		r.Use(middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode))
		r.Use(middleware.RequireAdmin(cfg.DemoMode, cfg.AuthMode, d.users))
		// status/auth-status/subscriptions/auth-start migrés vers Huma (watcherHandler.Mount).
		watcherHandler.Mount(r, watcherOpt)
	})
}
