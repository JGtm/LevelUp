// Package api — registry_auth.go : factories services Halo auth-bound
// (HomeCtxWithAuth, SeasonPassCtxWithAuth) + helpers token refresh
// (buildHaloProvider, enrichWithHaloTokens, refreshTokensFromDB,
// AnyPlayerTokens, RefreshTokensForXUID).
// Découpé de registry.go (god-file split, refactor 2026-05-27).
package wire

import (
	"context"
	"fmt"
	"log/slog"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games/halo_infinite/haloadapter"
	"levelup/go-api/internal/platform/auth"
	"levelup/go-api/internal/platform/auth/tokencache"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service"
)

// HomeCtxWithAuth retourne un HomeService + contexte enrichi avec les HaloTokens du joueur.
// Si la session HTTP porte déjà des tokens, ils sont réutilisés.
// Sinon, tente un refresh depuis le refresh token du MultiUserTokenStore (ADR 0023).
// Un PersistSink est configuré pour la persistance fire-and-forget des données BP/challenges.
// Le HomeService créé est enregistré comme SessionNotifier pour ce joueur (TTL dynamique).
func (r *ServiceRegistry) HomeCtxWithAuth(ctx context.Context, slug string) (port.HomeService, context.Context, string, string, error) {
	pdb, err := r.resolve(ctx, slug)
	if err != nil {
		return nil, ctx, "", "", err
	}
	sink := duckdb.NewPersistSink(pdb.Metadata.Path(), pdb.Player.Path(), pdb.XUID, pdb.TitleSlug)
	homeRepo := r.newHomeRepo(pdb)
	haloProvider := r.buildHaloProvider(pdb).WithTrackDefPersister(sink).WithItemDefPersister(sink)
	svc := service.NewHomeService(homeRepo, haloProvider).
		WithPersistSink(sink).
		WithCacheRepo(homeRepo).
		WithSocial(duckdb.NewSocialRepo(pdb), slug).
		WithSemanticAdapter(r.semanticFor(pdb.TitleSlug)).
		WithDataAdapter(r.dataAdapterForPDB(pdb)).
		WithXUID(pdb.XUID).
		WithPlayerMatchesRepo(r.playerMatchesAdapterFor(pdb), pdb.TitleSlug, pdb.Gamertag).
		WithSquadSessionTeammates(duckdb.NewSquadRepo(pdb), r.friendGamertagsResolver(pdb.XUID)).
		WithCareerLive(r.newCareerLiveService(pdb, homeRepo)).
		WithSkillBadgeResolver(skillBadgeResolverFor(pdb.TitleSlug)).
		// Score en MANCHES des tuiles d'accueil : MÊME table que la vue match, l'historique
		// et l'escouade (ADR 0032). C'est CETTE factory que sert l'endpoint /pages/home ;
		// l'oublier ici laissait la tuile afficher « 181 - 186 » là où la page du match
		// affiche « 2 - 1 » — la jumelle HomeCtx ne sert que l'image OpenGraph.
		WithRoundsDecide(r.roundsDecideFor(pdb)).
		// Rejeu 2D des tuiles de match : MÊME service que l'endpoint /replay et l'Explorer.
		// Câblé ici et pas seulement sur HomeCtx (2026-09-09) : le WithReplay d'origine
		// n'existait QUE sur la jumelle, celle qui ne sert que l'image OpenGraph — donc
		// `replaySvc` était nil sur /pages/home, `applyReplayAvailabilityToRecentItems`
		// un no-op, et AUCUNE tuile n'a jamais porté has_replay. Exactement la bévue que
		// décrit le commentaire de WithRoundsDecide ci-dessus, refaite. Parité des deux
		// factories désormais tenue par home_factories_parity_test.go.
		WithReplay(r.replayServiceFor(pdb)).
		WithReplay3D(r.replay3DSourceFor(pdb.TitleSlug)).
		// La carte favorite compte une variante de carte sous sa carte de base (parité tenue par le garde du paquet).
		WithMapGroups(r.mapGroupsFor(pdb)).
		// Indicateur « analyse du film en cours » des tuiles : porte de titre dans
		// registry_analysis_pending.go. Parité des deux factories tenue par le garde du paquet.
		WithAnalysisPending(r.analysisPendingFor(pdb)).
		WithDemoMode(r.cfg.DemoMode)
	r.notifiers.Store(pdb.XUID, port.SessionNotifier(svc))
	enriched := forcePageIdentityXUID(r.enrichWithHaloTokens(ctx, pdb), pdb.XUID)
	return svc, enriched, pdb.XUID, pdb.Gamertag, nil
}

// forcePageIdentityXUID garantit que le contexte porte le xuid du joueur de la
// PAGE (pdb.XUID) — jamais celui du compte connecté. HomeService.GetSpartanIdentity
// résout l'identité Spartan via ctxkeys.HaloXUID ; deux cas imposent ce forçage :
//
//   - Démo / non authentifié : enrichWithHaloTokens ne pose aucun xuid → les
//     lectures xuid-filtrées ciblent "" (bannière/emblème introuvables).
//   - Consultation d'un AUTRE joueur (admin ou membre de groupe, ADR 0029) :
//     depuis que SISU complète l'identité de session (train 2026-07-15), la
//     session porte le xuid du COMPTE CONNECTÉ, qu'enrichWithHaloTokens conserve
//     tel quel (token de session frais → réutilisé). Sans ce forçage, TOUTES les
//     pages home affichaient alors la MÊME identité Spartan — celle du compte
//     appelant (régression 2026-07-16, tous titres confondus).
//
// Les tokens (de session ou re-mintés) restent utilisables tels quels : les
// endpoints careerranks/customization ciblent xuid(<pdb>) dans l'URL et ne
// dérivent jamais l'identité du token porteur. Le contrôle d'accès (403 slug
// étranger) est appliqué en amont, indépendamment de ce forçage.
//
// Consommateurs OWNERSHIP-SCOPED (SeasonPassCtxWithAuth : BP/défis) : le forçage
// aligne le SUJET (xuid dans l'URL players/xuid(<sujet>)/{decks,rewardtracks}) sur
// le xuid persisté par le sink → jamais d'écriture des données d'un porteur étranger
// sous le xuid de la page ; porteur≠page → 403 upstream → fallback cache DB du sujet.
func forcePageIdentityXUID(ctx context.Context, pageXUID string) context.Context {
	if pageXUID == "" || ctxkeys.HaloXUID(ctx) == pageXUID {
		return ctx
	}
	return ctxkeys.WithHaloXUID(ctx, pageXUID)
}

// SeasonPassCtxWithAuth retourne un SeasonPassService + contexte enrichi avec les HaloTokens.
// Réutilise HomeCtxWithAuth pour la résolution des tokens et le cacheRepo BP/challenges.
// Le HomeService créé est enregistré comme SessionNotifier pour ce joueur (TTL dynamique).
//
// Le contexte porte le xuid de la PAGE (forcePageIdentityXUID) — même invariant que
// HomeCtxWithAuth. Les fetches BP/défis (GetBattlePass/GetChallenges) ciblent
// players/xuid(<sujet>)/rewardtracks|decks où <sujet> = ctxkeys.HaloXUID, et les
// snapshots sont persistés sous pdb.XUID (sink). Ces endpoints economy sont
// OWNERSHIP-SCOPED (fetchables uniquement pour le porteur du token) : sans forçage, un
// compte connecté consultant la page d'un AUTRE joueur fetchait SES défis puis les
// persistait sous le xuid de la page (pollution, 4e occurrence du bug PR #63). Avec le
// forçage, le sujet == page : porteur=page → fetch/persist corrects ; porteur≠page →
// fetch xuid(page) avec un token étranger → 403 → fallback cache DB du sujet, aucune
// écriture croisée.
func (r *ServiceRegistry) SeasonPassCtxWithAuth(ctx context.Context, slug string) (port.SeasonPassService, context.Context, error) {
	pdb, err := r.resolve(ctx, slug)
	if err != nil {
		return nil, ctx, err
	}
	homeRepo := r.newHomeRepo(pdb)
	sink := duckdb.NewPersistSink(pdb.Metadata.Path(), pdb.Player.Path(), pdb.XUID, pdb.TitleSlug)
	haloProvider := r.buildHaloProvider(pdb).WithTrackDefPersister(sink).WithItemDefPersister(sink)
	homeSvc := service.NewHomeService(homeRepo, haloProvider).
		WithPersistSink(sink).
		WithCacheRepo(homeRepo).
		WithSemanticAdapter(r.semanticFor(pdb.TitleSlug)).
		WithDataAdapter(r.dataAdapterForPDB(pdb)).
		WithXUID(pdb.XUID).
		WithPlayerMatchesRepo(r.playerMatchesAdapterFor(pdb), pdb.TitleSlug, pdb.Gamertag).
		WithCareerLive(r.newCareerLiveService(pdb, homeRepo)).
		// Injectée ici aussi, bien que ce HomeService-là serve la passe de saison : les
		// TROIS factories construisent le même service, et c'est précisément l'oubli sur
		// l'une d'elles qui laissait les tuiles d'accueil en points (ADR 0032).
		WithRoundsDecide(r.roundsDecideFor(pdb)).
		WithDemoMode(r.cfg.DemoMode)
	r.notifiers.Store(pdb.XUID, port.SessionNotifier(homeSvc))
	spRepo := duckdb.NewSeasonPassRepo(pdb)
	svc := service.NewSeasonPassService(spRepo, homeSvc, pdb.XUID, pdb.TitleSlug)
	enriched := forcePageIdentityXUID(r.enrichWithHaloTokens(ctx, pdb), pdb.XUID)
	return svc, enriched, nil
}

// buildHaloProvider construit un HaloProvider configuré avec le resolver unifié et le titre du joueur.
func (r *ServiceRegistry) buildHaloProvider(pdb *duckdb.PlayerDB) *haloadapter.Provider {
	titleSlug := title.DefaultSlug
	if pdb != nil && pdb.TitleSlug != "" {
		titleSlug = pdb.TitleSlug
	}
	return haloadapter.DefaultHaloProvider.
		WithAssetResolver(r.assetResolver).
		WithTitleSlug(titleSlug)
}

// enrichWithHaloTokens injecte des HaloTokens FRAIS et DÉTERMINISTES dans le contexte.
//
// Garantie expiry-aware STRICTE : on ne réutilise un token de session que si on peut PROUVER
// qu'il est encore valide (expiry CONNUE et fraîche, `TokensFreshStrict`). Un token de session
// d'expiry inconnue (session créée avant la capture de SpartanExpiresAt) est parfois réellement
// périmé → il provoquait un 401 INTERMITTENT sur les chemins sans filet (rang carrière). On le
// re-résout donc systématiquement via tokencache.ResolveFreshPlayerTokens (cache expiry-aware + re-mint
// singleflight, expiry réelle). Sur échec de re-mint (ex. SSO-only hors pool) → on garde le token
// de session existant (mieux que rien) : dégradation, pas de régression.
func (r *ServiceRegistry) enrichWithHaloTokens(ctx context.Context, pdb *duckdb.PlayerDB) context.Context {
	if sess := ctxkeys.HaloTokens(ctx); tokencache.TokensFreshStrict(sess) {
		return ctx // token de session présent, expiry CONNUE et encore valide → on le garde
	}
	xuid := pdb.XUID
	tokens, err := tokencache.ResolveFreshPlayerTokens(ctx, xuid)
	if err != nil || tokens == nil {
		if err != nil {
			slog.DebugContext(ctx, "halo_auth: résolution token live impossible — fallback token de session", "xuid", xuid, "err", err)
		}
		return ctx
	}
	return ctxkeys.WithHaloAuth(ctx, tokens, xuid)
}

// enrichWithHaloTokensPublicRead : variante de enrichWithHaloTokens réservée aux
// LECTURES PUBLIQUES DE TIERS (player-query Explorer). Ordre de résolution (A1,
// décision plan n°2) :
//
//  1. token de session frais STRICT (compte connecté) — réutilisé tel quel ;
//  2. token du PROFIL sélectionné (pdb.XUID) via ResolveFreshPlayerTokens ;
//  3. token SAIN du POOL partagé (PolicyAnyPublic) — sert les données live d'une
//     cible même quand le RT du profil sélectionné est mort (AADSTS70000). Aucune
//     re-capture (ADR 0023) : le pool porte une lecture PUBLIQUE avec un RT vivant.
//
// Aucune donnée privée ne transite par ce chemin : les endpoints du player-query
// Explorer ciblent un xuid explicite en paramètre (careerranks/servicerecord/CSR
// batch), jamais l'identité dérivée du token porteur. Le SUJET du contexte reste
// pdb.XUID (parité avec le chemin profil). Provenance tracée (log + compteurs
// expvar explorer_live_token_source_{session,profile,pool,none}).
func (r *ServiceRegistry) enrichWithHaloTokensPublicRead(ctx context.Context, pdb *duckdb.PlayerDB) context.Context {
	// 1. Session fraîche stricte (expiry connue et valide).
	if sess := ctxkeys.HaloTokens(ctx); tokencache.TokensFreshStrict(sess) {
		incExplorerTokenSource(explorerTokenSrcSession)
		return ctx
	}
	xuid := pdb.XUID

	// 2. Profil sélectionné.
	if tokens, err := tokencache.ResolveFreshPlayerTokens(ctx, xuid); err == nil && tokens != nil {
		incExplorerTokenSource(explorerTokenSrcProfile)
		return ctxkeys.WithHaloAuth(ctx, tokens, xuid)
	} else if err != nil {
		slog.DebugContext(ctx, "halo_auth: profil sélectionné indisponible pour lecture publique — tentative pool",
			"profile_xuid", xuid, "err", err)
	}

	// 3. Pool sain (fallback lecture publique).
	if r.publicReadTokenSrc != nil {
		poolCtx, cancel := context.WithTimeout(ctx, publicReadPoolAcquireTimeout)
		tokens, poolGamertag, err := r.publicReadTokenSrc.ResolveAny(poolCtx)
		cancel()
		if err == nil && tokens != nil {
			// Succès : bascule sur le pool tracée (jamais le token en clair).
			slog.WarnContext(ctx, "halo_auth: fallback pool",
				"profile_xuid", xuid, "pool_gamertag", poolGamertag)
			incExplorerTokenSource(explorerTokenSrcPool)
			return ctxkeys.WithHaloAuth(ctx, tokens, xuid)
		}
		if err != nil {
			slog.WarnContext(ctx, "halo_auth: pool indisponible pour lecture publique",
				"profile_xuid", xuid, "err", err)
		}
	}

	// 4. Rien de sain : on garde le token de session existant (souvent nil) →
	// dégradation gracieuse (sections live vides), pas de régression.
	incExplorerTokenSource(explorerTokenSrcNone)
	return ctx
}

// WireGlobalTokenRefresher branche le hook global de re-dérivation des tokens
// (tokencache.ResolveFreshPlayerTokens) sur le minting registry. À appeler une fois au boot,
// après construction du registry. Idempotent.
func (r *ServiceRegistry) WireGlobalTokenRefresher() {
	tokencache.SetPlayerTokenRefresher(r.mintFreshTokensForXUID)
}

// mintFreshTokensForXUID MINTE des tokens Halo frais pour un joueur (résolution pool +
// refresh OAuth), SANS lire ni écrire le cache process — c'est le hook branché sur
// tokencache.SetPlayerTokenRefresher (ResolveFreshPlayerTokens gère cache + singleflight).
func (r *ServiceRegistry) mintFreshTokensForXUID(ctx context.Context, xuid string) (*domain.HaloTokens, error) {
	var pdb *duckdb.PlayerDB
	duckdb.IteratePool(func(p *duckdb.PlayerDB) bool {
		if p.XUID == xuid {
			pdb = p
			return false // stop
		}
		return true
	})
	if pdb == nil {
		return nil, fmt.Errorf("halo_auth: joueur xuid=%s introuvable dans le pool", xuid)
	}
	result := r.refreshTokensFromDB(ctx, pdb, xuid)
	if result == nil {
		return nil, fmt.Errorf("halo_auth: refresh impossible pour xuid=%s", xuid)
	}
	return result.Tokens, nil
}

// refreshTokensFromDB obtient des tokens Halo en exécutant un refresh OAuth v2
// depuis le MultiUserTokenStore (ADR 0023 — source unique) :
// OAuthRefreshToken → TryOAuthRefreshWithRotation (+ écriture rotation au store).
//
// ADR 0023 Phase 5 (2026-08-25) : le fallback legacy (sync_meta.msal_token_cache /
// sync_meta.oauth_refresh_token / variable d'environnement) est
// supprimé. Un joueur absent du store n'a pas de jeton : seul un premier enrôlement
// (connexion Xbox du site, ou cmd/token-import) lui en donne un.
func (r *ServiceRegistry) refreshTokensFromDB(ctx context.Context, pdb *duckdb.PlayerDB, xuid string) *auth.ExchangeResult {
	if r.authStore == nil || xuid == "" {
		slog.WarnContext(ctx, "halo_auth: store auth non câblé ou xuid absent",
			"xuid", xuid, "gamertag", pdb.Gamertag)
		return nil
	}
	result, refreshErr := r.tryRefreshFromAuthStore(ctx, xuid)
	if result != nil {
		return result
	}
	// Revue adversariale r1 : distinguer « pas de credential » d'un échec de
	// refresh/exchange. Le message générique « aucun token disponible » sur un
	// store pourtant peuplé oriente vers une re-capture, interdite (ADR 0023).
	if refreshErr != nil {
		slog.WarnContext(ctx, "halo_auth: refresh du token échoué (le store contient pourtant un refresh token)",
			"xuid", xuid, "gamertag", pdb.Gamertag, "err", refreshErr)
		return nil
	}
	slog.WarnContext(ctx, "halo_auth: aucun refresh token dans le store pour le joueur",
		"xuid", xuid, "gamertag", pdb.Gamertag,
		"hint", "premier enrôlement : connexion Xbox du site, ou `go run ./cmd/token-import/ <GT>` (jeton de rafraîchissement sur stdin)")
	return nil
}

// tryRefreshFromAuthStore tente un refresh via le MultiUserTokenStore
// (OAuth RT avec persistance de la rotation).
// Au succès, efface l'éventuel flag reauth_required (auto-guérison de la bannière
// de reconnexion : un refresh par-joueur réussi prouve que le RT est vivant).
//
// Retourne (nil, nil) quand il n'y a rien à tenter (entrée absente/sans RT) et
// (nil, err) quand une tentative a réellement échoué — le caller a besoin de
// cette distinction pour ne pas annoncer « aucun token » sur un store sain.
func (r *ServiceRegistry) tryRefreshFromAuthStore(ctx context.Context, xuid string) (*auth.ExchangeResult, error) {
	user, err := r.authStore.Load(xuid)
	if err != nil {
		slog.WarnContext(ctx, "halo_auth: lecture du store échouée", "xuid", xuid, "err", err)
		return nil, err
	}
	if user == nil {
		return nil, nil
	}
	// Cascade store (rotation persistée) déléguée à la source unique
	// auth.RefreshFromStoreEntry (K1b dédup). L'erreur classifiée est LOGUÉE (jamais
	// avalée) mais N'entraîne PAS de marquage reauth_required : le chemin serveur
	// haute-fréquence conserve sa politique historique (clear-on-success uniquement ;
	// c'est le chemin CLI de cli_refresh.go qui marque un RT révoqué).
	result, refreshErr := auth.RefreshFromStoreEntry(auth.WithRefreshXUID(ctx, xuid), r.provider, r.authStore, xuid, user)
	if refreshErr != nil {
		slog.WarnContext(ctx, "halo_auth: refresh store échoué", "xuid", xuid, "err", refreshErr)
	}
	if result != nil {
		// Refresh OK → l'éventuel flag reauth_required est obsolète : on l'efface
		// (auto-guérison de la bannière, symétrique du clear côté CLI). Idempotent,
		// best-effort, non bloquant. Un xuid au RT réellement mort n'atteint jamais
		// ce point → son flag reste posé (pas de faux clear).
		if cerr := r.authStore.ClearReauthRequired(xuid); cerr != nil {
			slog.WarnContext(ctx, "halo_auth: clear reauth_required échoué (non-bloquant)", "xuid", xuid, "err", cerr)
		}
	}
	return result, refreshErr
}

// AnyPlayerTokens retourne les tokens Halo du premier joueur disponible dans le pool.
// Utilisé par les handlers d'assets qui ont besoin de tokens mais ne sont pas
// rattachés à un joueur spécifique.
func (r *ServiceRegistry) AnyPlayerTokens(ctx context.Context) (*domain.HaloTokens, error) {
	var tokens *domain.HaloTokens
	duckdb.IteratePool(func(pdb *duckdb.PlayerDB) bool {
		t, err := r.RefreshTokensForXUID(ctx, pdb.XUID)
		if err == nil && t != nil {
			tokens = t
			return false // stop
		}
		return true // continuer avec le joueur suivant
	})
	if tokens == nil {
		return nil, fmt.Errorf("aucun token Halo disponible")
	}
	return tokens, nil
}

// RefreshTokensForXUID tente un refresh silencieux pour le joueur identifié par son XUID.
// Recherche le PlayerDB dans le pool, puis tente un refresh OAuth v2 depuis le
// MultiUserTokenStore (source unique ADR 0023).
// Met à jour le cache process si le refresh réussit.
// Appelé par PlayerLiveRefresher quand le cache process est expiré.
func (r *ServiceRegistry) RefreshTokensForXUID(ctx context.Context, xuid string) (*domain.HaloTokens, error) {
	if cached := tokencache.GetCachedPlayerTokens(xuid); cached != nil {
		return cached, nil
	}
	tokens, err := r.mintFreshTokensForXUID(ctx, xuid)
	if err != nil {
		return nil, err
	}
	tokencache.SetCachedPlayerTokens(xuid, tokens)
	return tokens, nil
}
