// server_apiv1_players_progression.go — montage /api/v1, groupe /players/{player_slug} : progression
// (Ascension), coach, profil, patterns, campagnes, favoris, Prestige, comparaison, classement et
// synchronisation par joueur.
package api

import (
	"context"
	"log/slog"
	"path/filepath"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/api/middleware"
	"levelup/go-api/internal/api/wire"
	"levelup/go-api/internal/domain"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games/mappings"
	platform_duckdb "levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/duckdb/profilerepo"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/progression/coach_advisor"
	"levelup/go-api/internal/progression/profile"
	"levelup/go-api/internal/service"
)

// playerDBResolver ouvre le PlayerDB d'un joueur désigné par son slug.
type playerDBResolver = func(ctx context.Context, slug string) (*platform_duckdb.PlayerDB, error)

// profileStoreResolver résout le magasin de profil d'un joueur et son xuid.
type profileStoreResolver = func(ctx context.Context, slug string) (port.ProfileStore, string, error)

// mountPlayerProgression monte la progression V2 et les propositions du coach ; rend les résolveurs de
// PlayerDB et de profil que le profil et les patterns réutilisent.
func (m *apiV1Mount) mountPlayerProgression(ps playerScope) (playerDBResolver, profileStoreResolver) {
	r, playerOpt, reg := ps.r, ps.opt, m.reg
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
	return progressionResolve, profileResolve
}

// mountPlayerProfile monte le profil complet, les patterns et les campagnes d'amélioration.
func (m *apiV1Mount) mountPlayerProfile(ps playerScope, progressionResolve playerDBResolver, profileResolve profileStoreResolver) {
	r, playerOpt, cfg, reg := ps.r, ps.opt, m.cfg, m.reg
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
}

// mountPlayerPrestige monte les favoris de matchs et, sous le réglage prestige_enabled, le module Prestige.
func (m *apiV1Mount) mountPlayerPrestige(ps playerScope) {
	r, playerOpt, cfg, reg := ps.r, ps.opt, m.cfg, m.reg
	prestigeBundle := m.d.prestigeBundle
	// Match favoris (shared_social.duckdb)
	fav := handlers.NewMatchFavoriteHandler(reg.Social)
	fav.Mount(r.With(ps.participated), playerOpt) // PATCH /matches/{match_id}/favorite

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
			granted, _ := m.playerAccess.Allows(ctx, middleware.GetSession(ctx), actorSlug,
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
}

// mountPlayerCompareAndSync monte la comparaison, le classement CSR, la synchronisation delta et l'état de
// l'historique du joueur.
func (m *apiV1Mount) mountPlayerCompareAndSync(ps playerScope, deps playerRouteDeps) {
	r, playerOpt, reg := ps.r, ps.opt, m.reg
	// Sprint 54 : Compare joueur vs joueur
	compare := handlers.NewCompareHandler(reg.Compare)
	compare.Mount(r, playerOpt)

	// Sprint 54 : Classement CSR (Leaderboard)
	leaderboard := handlers.NewLeaderboardHandler(reg.Leaderboard)
	leaderboard.Mount(r, playerOpt)

	// Sync delta par joueur
	deps.syncH.MountDelta(r, playerOpt)  // POST /sync (Huma, sous /players/{player_slug})
	deps.syncHistory.Mount(r, playerOpt) // GET /sync/history (Huma, sous /players/{player_slug})
}
