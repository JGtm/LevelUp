// server_apiv1_sync.go — montage /api/v1 : jobs de synchronisation, réglages, setup joueur, jobs et
// synchronisation, historique, import OpenSpartan, médias et assets, sélection par titre d'un profil.
package api

import (
	"log/slog"
	"path/filepath"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/api/middleware"
	"levelup/go-api/internal/api/wire"
	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/importstore"
	platform_duckdb "levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/duckdb/historyrepo"
	"levelup/go-api/internal/playerresolve"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/scene3d"
	"levelup/go-api/internal/service"
	"levelup/go-api/internal/service/gameinstall"
)

// buildSyncJobs construit l'orchestrateur du recompute is_with_friends et le service des jobs de
// synchronisation lancés depuis l'API.
func (m *apiV1Mount) buildSyncJobs() (*service.FriendsOrchestratorService, *service.SyncJobService) {
	cfg, d, reg := m.cfg, m.d, m.reg
	autoSyncScheduler := d.autoSyncScheduler
	// Sprint 16 : Settings + Setup joueur
	// Orchestrateur du recompute is_with_friends : déclenché par le PUT de la
	// liste d'amis d'un joueur (handlers/friends.go), avec SA liste.
	friendsOrchestrator := service.NewFriendsOrchestratorService(cfg, d.friendStore.Get).
		WithNotifier(reg.NotificationsEmitter)
	// Jobs de synchronisation lancés depuis l'API (sync initiale, delta, rattrapage, recalcul des
	// sessions) : un seul service derrière port.SyncJobService, partagé par les handlers sync, backfill
	// et réglages.
	syncJobs := service.NewSyncJobService(cfg, d.settingsStore, d.jobStore, d.tokenProvider).
		WithFriendStore(d.friendStore).
		WithLiveRunnerBuilder(wire.NewLiveRunnerBuilder(cfg))
	// Branche le hook Prestige post-sync (best-effort, no-op si flag off ou bundle nil).
	if d.prestigeBundle != nil {
		syncJobs = syncJobs.WithPrestigeHook(d.prestigeBundle.RunPostSync)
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
	syncJobs = syncJobs.WithServerContext(d.serverCtx)
	return friendsOrchestrator, syncJobs
}

// mountSettings monte /settings (RequireAuth + RequireAdmin).
func (m *apiV1Mount) mountSettings(syncJobs *service.SyncJobService, gameInstall *gameinstall.Service) {
	cfg, d, reg := m.cfg, m.d, m.reg
	settingsHandler := handlers.NewSettingsHandler(cfg, d.settingsStore, d.jobStore, service.NewDirMediaIndexer()).
		WithSessionsRecalc(syncJobs).
		WithDatabaseMemory(platform_duckdb.MemoryLimit{}).
		WithBackupScheduler(d.backupScheduler).
		WithGameInstall(gameInstall).
		WithSceneCompiled(scene3d.Compiled).
		WithReplay3D(reg.Replay3D()).
		WithUserLookup(d.users)
	// Fraîcheur A4.2 : le runner monitoring lit l'âge du dernier backup depuis
	// le même scheduler (manifest duckdbbackup) — nil toléré (section absente).
	reg.WithBackupScheduler(d.backupScheduler)
	// S1 (sécurité, lot S) : /settings mute la config (PATCH + POST media/sessions/backup)
	// → RequireAuth + RequireAdmin. No-op en single-user ; en démo, seul GET /settings est
	// servi (middleware.demoAdminReads), PATCH et POST sont refusés.
	m.r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode))
		r.Use(middleware.RequireAdmin(cfg.DemoMode, cfg.AuthMode, d.users))
		settingsHandler.Mount(r, m.apiOpt) // /settings + /settings/{media,sessions,backup}/...
	})
}

// mountSetup monte /setup/players et /setup/smoke-test (RequireAuth).
func (m *apiV1Mount) mountSetup(playerDirectory port.PlayerDirectory) {
	cfg, d := m.cfg, m.d
	// Le SetupHandler n'écrit plus db_profiles.json lui-même : il passe par
	// l'annuaire (Onboard), seul chemin de création de profil (ADR 0035 D4). Le
	// ProfileService PARTAGÉ (writer unique du fichier, construit plus haut) est
	// derrière l'annuaire. WithProvisionGrant : un invité porteur d'un droit de
	// provisioning passe le verrou pour SON premier profil (plan amis/invitations
	// D3) — même lookup que l'exemption admin.
	setupHandler := handlers.NewSetupHandler(cfg, d.sessionStore, d.settingsStore, d.jobStore).
		WithDirectory(playerDirectory).
		WithInstanceLock(m.instanceLockedFn).
		WithUserLookup(d.users).
		WithProvisionGrant(d.users, d.users)
	// S8 (sécurité, lot S) : /setup/players (écrit db_profiles.json) et
	// /setup/smoke-test → RequireAuth par cohérence (gardes internes conservées).
	// No-op sans auth ; refusé en démo (demo_guarded_reads.go).
	m.r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode))
		setupHandler.Mount(r, m.apiOpt) // /setup/players, /setup/smoke-test
	})
}

// mountJobsAndSync monte le statut des jobs, « Synchroniser maintenant », la synchronisation initiale ou
// de tous les joueurs et le rattrapage ; rend le handler de synchronisation, dont la route delta se monte
// sous /players/{player_slug}.
func (m *apiV1Mount) mountJobsAndSync(syncJobs *service.SyncJobService) *handlers.SyncHandler {
	r, cfg, d, apiOpt := m.r, m.cfg, m.d, m.apiOpt
	// Sprint 17 : Jobs longs persistants + sync initiale.
	// GET /jobs/{job_id} migré vers Huma (Phase 3b, shape path-param).
	// V3 (sécurité) : le statut de job expose PlayerSlug + type + messages d'erreur
	// (révélateur d'identité) → RequireAuth. Tous les jobs sont créés depuis des flux
	// déjà authentifiés → no-op en single-user ; refusé en démo (aucun flux authentifié n'y
	// crée de job). L'API Huma est adossée à un sous-routeur gardé (humachi hérite du
	// middleware du sous-groupe, cf. registerGamertagHuma/Mount des handlers gardés).
	registerJobsHuma(
		newHumaAPI(r.With(middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode)), apiOpt),
		handlers.NewJobsHandler(d.jobStore))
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
	if d.autoSyncScheduler != nil {
		syncNow = d.autoSyncScheduler
	}
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode))
		handlers.NewSyncNowHandler(syncNow).Mount(r, apiOpt) // POST /sync/now, GET /sync/cycle
		// Le reste du groupe est réservé à l'administrateur (RequireAuth puis RequireAdmin).
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireAdmin(cfg.DemoMode, cfg.AuthMode, d.users))
			syncH.MountInitialAndAll(r, apiOpt) // POST /sync/initial, /sync/all (Huma)
			// Sprint 51-B3 : Pipeline backfill (weapon kills + détection des autres types).
			// Audit ownership 2026-06-08 (PR-A) : backfill lit player_slug dans le BODY
			// (hors chokepoint /players/{slug}) → opération lourde sur un joueur arbitraire.
			// Aligné sur /sync/* : admin-gated (no-op en single-user ; refusé en démo).
			handlers.NewBackfillHandler(syncJobs).Mount(r, apiOpt) // POST /backfill/start
		})
	})
	return syncH
}

// buildSyncHistory construit le handler de l'état de l'historique d'un joueur.
func (m *apiV1Mount) buildSyncHistory() *handlers.SyncHistoryHandler {
	cfg, d := m.cfg, m.d
	autoSyncScheduler, titleRegistry := d.autoSyncScheduler, d.titleRegistry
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
	return handlers.NewSyncHistoryHandler(historySvc)
}

// mountOpenSpartanImport monte l'import OpenSpartan (hors démo, RequireAuth).
func (m *apiV1Mount) mountOpenSpartanImport() {
	cfg, d := m.cfg, m.d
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
			JobStore:          d.jobStore,
			StashDir:          filepath.Join(cfg.Roots().Data, "players"),
		}
		// Trigger de convergence events immédiat post-import (réutilise le pool
		// d'auth du scheduler). Conditionnel : éviter un typed-nil dans l'interface
		// si le scheduler n'est pas câblé. nil → backfill repris au prochain cycle.
		if d.autoSyncScheduler != nil {
			osCfg.Convergence = d.autoSyncScheduler
		}
		osImportH := handlers.NewOpenSpartanImportHandler(osCfg)
		// S3 (lot S) : import MUTANT (upload d'un .db → shared_matches). La revue
		// exhaustive route→garde a trouvé cette route sur `r` nu (hors du groupe
		// RequireAuth+RequireAdmin fermé plus haut) : seul `!cfg.DemoMode` la
		// protégeait. RequireAuth par cohérence avec /setup et /sync (la validation
		// XUID interne via session SSO est conservée). No-op si auth non activée
		// (single-user) ; en multi-user, réservé aux utilisateurs connectés.
		m.r.With(middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode)).
			Post("/import/openspartan", osImportH.StartImport)
	}
}

// mountMediaAndAssets monte la version de flux de la galerie et les référentiels d'images et d'assets.
func (m *apiV1Mount) mountMediaAndAssets() {
	r, d, apiOpt := m.r, m.d, m.apiOpt
	assetHandler := d.assetHandler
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
	if d.assetMetaHandler != nil {
		d.assetMetaHandler.Mount(r, apiOpt) // GET /assets/{title_id}/{maps,weapons}
	} else {
		handlers.NewEmptyAssetMetadataHandler().Mount(r, apiOpt) // fallback Huma → []
	}
	// Référentiel des pictogrammes d'arme : indépendant de la metadata DB, toujours monté.
	d.killIconsHandler.Mount(r, apiOpt) // GET /assets/{title_id}/kill-sources
}

// mountProfileTitles monte la sélection par titre d'un profil (activer, mettre en pause, purger).
func (m *apiV1Mount) mountProfileTitles(profileService *service.ProfileService) {
	cfg, d := m.cfg, m.d
	daemon := d.daemon
	// Sélection par titre (Pass B.5) : activer / mettre en pause / purger un
	// titre d'un joueur. Owner-gated SANS RequireActiveTitle (doit fonctionner
	// sur un titre coming_soon/archivé, ex. purger un jeu qu'on vient de
	// désactiver). TitleSlugFromPath aligne le titre du ctx sur le titre CIBLÉ
	// (param de path) afin que la garde d'ownership raisonne sur ce titre et
	// non sur le header (anti-bypass).
	m.r.Route("/profiles/{player_slug}/titles/{slug}", func(r chi.Router) {
		titleOpt := humacore.WithSharedDoc(d.humaSharedConfig, apiV1BasePath+"/profiles/{player_slug}/titles/{slug}")
		r.Use(middleware.TitleSlugFromPath(d.titleRegistry, "slug"))
		r.Use(m.ownershipMW)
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
}
