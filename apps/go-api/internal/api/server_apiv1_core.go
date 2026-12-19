// server_apiv1_core.go — montage /api/v1 : bootstrap, liste des joueurs, sondes et diagnostics par
// joueur, référentiels de titre, aide et contexte de session.
package api

import (
	"context"
	"log/slog"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/api/middleware"
	platform_duckdb "levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/service"
)

// mountBootstrapAndDiag monte le bootstrap, la liste des joueurs, la sonde de la home, la présence en jeu
// et les diagnostics par joueur.
func (m *apiV1Mount) mountBootstrapAndDiag() {
	r, cfg, reg, users, apiOpt := m.r, m.cfg, m.reg, m.users, m.apiOpt
	bootSvc := m.d.bootSvc
	ownershipMW := m.ownershipMW
	// Endpoints P0 : bootstrap + liste joueurs
	// Le bootstrap expose le verrou au front (bandeau « instance fermée ») : il le
	// prend au résolveur, jamais en relisant cfg/settings de son côté.
	if bootSvc != nil {
		bootSvc.WithInstanceLock(m.instanceLockedFn)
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
	handlers.NewPresenceHandler(buildPresenceService(bootSvc, m.d.daemon)).Mount(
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
}

// mountTitleReferentials monte les référentiels de titre : field mappings, capabilities, matrice de
// features et catalogue Playlists/Pairs/Maps.
func (m *apiV1Mount) mountTitleReferentials() {
	r, reg, apiOpt := m.r, m.reg, m.apiOpt
	fieldMappingsRegistry := m.d.fieldMappingsRegistry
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

	m.mountCatalog()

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
}

// mountCatalog monte le catalogue Playlists/Pairs/Maps du titre, derrière RequireAuth.
func (m *apiV1Mount) mountCatalog() {
	r, cfg, reg, apiOpt := m.r, m.cfg, m.reg, m.apiOpt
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
}

// mountHelpAndSession monte les notes de version et le contexte de session.
func (m *apiV1Mount) mountHelpAndSession() {
	r, cfg, apiOpt := m.r, m.cfg, m.apiOpt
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
	sessionHandler := handlers.NewSessionHandler(m.d.sessionStore, service.BuildAvailableTitles).
		WithPlayerAccess(func(ctx context.Context, slug string) bool {
			granted, _ := m.playerAccess.Allows(ctx, middleware.GetSession(ctx), slug, false)
			return granted
		}).
		WithUserStore(m.users)
	sessionHandler.Mount(r, apiOpt)
}
