// server_apiv1_players.go — montage /api/v1 : le chokepoint /players/{player_slug} (gardes du groupe) et
// ses routes de pages, de match, de rejeu et de médias. La progression, le profil, Prestige et la
// synchronisation par joueur vivent dans server_apiv1_players_progression.go.
package api

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/api/middleware"
	"levelup/go-api/internal/authz"
	"levelup/go-api/internal/domain"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/service"
	"levelup/go-api/internal/service/replayview"
)

// playerScope est le sous-routeur /players/{player_slug} avec son option de document et la garde de
// participation au match, partagés par les montages du groupe.
type playerScope struct {
	r            chi.Router
	opt          humacore.MountOption
	participated func(http.Handler) http.Handler
}

// playerRouteDeps porte les services construits plus tôt dans mountAPIV1 que les routes par joueur
// consomment.
type playerRouteDeps struct {
	friends     *service.FriendsOrchestratorService
	syncH       *handlers.SyncHandler
	syncHistory *handlers.SyncHistoryHandler
}

// mountPlayers monte le groupe /players/{player_slug} : gardes du chokepoint, puis les routes par joueur
// dans un ordre fixe.
func (m *apiV1Mount) mountPlayers(deps playerRouteDeps) {
	cfg, d := m.cfg, m.d
	// Endpoints P1 : pages par joueur (Sprint 37 — DI via wire.ServiceRegistry)
	m.r.Route("/players/{player_slug}", func(r chi.Router) {
		// V72-01 / H1 : préfixe de document du chokepoint player-scoped. Réutilisé par
		// tous les Mount de ce bloc, y compris les sous-groupes capability (r.Group ne
		// change pas le préfixe de path, seulement les middlewares).
		playerOpt := humacore.WithSharedDoc(d.humaSharedConfig, apiV1BasePath+"/players/{player_slug}")
		// MT-22 (PMT-8) : gate du cycle de vie du titre. Un titre courant
		// coming_soon/archived/inconnu → 503 title_unavailable (machine-readable)
		// au lieu de servir des données. No-op aujourd'hui (seul halo_infinite
		// actif). Avant la garde de propriété : indisponibilité du titre =
		// plus fondamental que l'appartenance du joueur.
		r.Use(middleware.RequireActiveTitle(d.titleRegistry))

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
		r.Use(m.ownershipMW)

		// Couche B (ADR 0029) sur les routes d'un match : 404 match_not_participant
		// quand le joueur du chemin n'a pas joué le match (middleware de ROUTE, r.With).
		participated := middleware.RequireMatchParticipation(m.reg.MatchParticipation)
		ps := playerScope{r: r, opt: playerOpt, participated: participated}

		mh := m.mountPlayerCoreRoutes(ps, deps.friends)
		m.mountPlayerMatchRoutes(ps)
		m.mountPlayerMatchExtras(ps)
		m.mountPlayerPages(ps)
		m.mountPlayerMedia(ps, mh)
		m.mountPlayerLists(ps)
		progressionResolve, profileResolve := m.mountPlayerProgression(ps)
		m.mountPlayerProfile(ps, progressionResolve, profileResolve)
		m.mountPlayerPrestige(ps)
		m.mountPlayerCompareAndSync(ps, deps)
	})
}

// mountPlayerCoreRoutes monte les filtres, les amis, l'historique de matchs, la carrière et les succès ;
// rend le handler d'historique, dont l'export CSV se monte plus loin.
func (m *apiV1Mount) mountPlayerCoreRoutes(ps playerScope, friendsOrchestrator *service.FriendsOrchestratorService) *handlers.MatchHistoryHandler {
	r, playerOpt, cfg, reg := ps.r, ps.opt, m.cfg, m.reg
	titleRegistry := m.d.titleRegistry
	filters := handlers.NewFiltersHandler(reg.Filters)
	filters.Mount(r, playerOpt)

	// Amis du joueur (liste par profil, D1/D4) : lecture pour qui accède au
	// profil, écriture pour le propriétaire direct ou un admin. Le recompute
	// is_with_friends du joueur suit chaque écriture.
	friendsHandler := handlers.NewFriendsHandler(m.d.friendStore, m.users,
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
	return mh
}

// mountPlayerMatchRoutes monte la vue match, le rejeu 2D et ses routes sœurs, et la timeline d'events.
func (m *apiV1Mount) mountPlayerMatchRoutes(ps playerScope) {
	r, playerOpt, participated, cfg, reg := ps.r, ps.opt, ps.participated, m.cfg, m.reg
	titleRegistry := m.d.titleRegistry
	// Sprint 8 : Match View + Explorer
	// WithMediaURLs : transforme les chemins média de l'onglet médias en
	// URLs servables, comme la galerie (settingsStore + repoRoot déjà en portée).
	mv := handlers.NewMatchViewHandler(reg.MatchView).
		WithMediaURLs(m.d.settingsStore, cfg.RepoRoot).
		WithMediaAudience(m.mediaAudience)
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
			newDoc: reg.ReplayFullDocument, supports: titleSupportsReplay3D(m.d.fieldMappingsRegistry),
			participated: participated,
		}, playerOpt)
		// La SEQUENCE D UNE MORT (onglet Tactique, vue D) lit les memes trajectoires : elle vit sous
		// les MEMES gardes que le rejeu, pour qu elle soit servie dans les memes conditions.
		handlers.NewTacticalSequenceHandler(reg.Tactical).Mount(r, playerOpt)
	})

	// Canonical MatchEvents (Phase 3) : GET .../matches/{match_id}/events —
	// timeline d'events on-demand (kill-feed/timeline), capability-gated.
	handlers.NewMatchEventsHandler(reg.MatchEvents).Mount(r.With(participated), playerOpt)
}

// mountPlayerMatchExtras monte les temps forts, l'onglet Tactique et l'engagement.
func (m *apiV1Mount) mountPlayerMatchExtras(ps playerScope) {
	r, playerOpt, participated, cfg, reg := ps.r, ps.opt, ps.participated, m.cfg, m.reg
	titleRegistry := m.d.titleRegistry
	// Temps forts des matchs : GET .../matches/{match_id}/highlights (le joueur et ses amis, sous la garde de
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
			middleware.RequireAdmin(cfg.DemoMode, cfg.AuthMode, m.users),
		), playerOpt)
	})
}

// mountPlayerPages monte les pages de lecture du joueur : Explorer, sessions, stats, accueil, palmarès,
// relations, escouade, synthèse, citations, médailles et totaux des commendations.
func (m *apiV1Mount) mountPlayerPages(ps playerScope) {
	r, playerOpt, reg := ps.r, ps.opt, m.reg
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
	home := handlers.NewHomeHandler(reg.HomeCtxWithAuth, m.d.settingsStore)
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
		middleware.RequireCapability(m.d.titleRegistry, titlePkg.CapCitations))
	citations.Mount(r, playerOpt)

	// Page Médailles : catalogue complet du titre + compteur obtenu par joueur
	// (0 = jamais). Title-agnostic (resolver de catégorie par titre, baseline défaut).
	medals := handlers.NewMedalsHandler(reg.MedalsCtx)
	medals.Mount(r, playerOpt)

	// AXE B : Totaux à vie des commendations NATIVES (Halo 5). Title-agnostic
	// (loader type-asserté depuis l'adapter ; titre sans capability → vide).
	commendationTotals := handlers.NewCommendationTotalsHandler(reg.CommendationTotalsCtx)
	commendationTotals.Mount(r, playerOpt)
}

// mountPlayerMedia monte la galerie médias du joueur (sous CapMedia) et l'export CSV de l'historique.
func (m *apiV1Mount) mountPlayerMedia(ps playerScope, mh *handlers.MatchHistoryHandler) {
	r, playerOpt, cfg, reg := ps.r, ps.opt, m.cfg, m.reg
	settingsStore, users := m.d.settingsStore, m.users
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
		WithMediaAudience(m.mediaAudience)
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireCapability(m.d.titleRegistry, titlePkg.CapMedia))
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
}

// mountPlayerLists monte les coéquipiers, les séries temporelles, les tendances, l'exclusion de matchs
// et les notifications du joueur.
func (m *apiV1Mount) mountPlayerLists(ps playerScope) {
	r, playerOpt, participated, reg := ps.r, ps.opt, ps.participated, m.reg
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
	notifH.Mount(r.With(middleware.RequirePlayerOwner(m.playerAccess)), playerOpt)
}
