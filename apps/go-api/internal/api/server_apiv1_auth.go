// server_apiv1_auth.go — montage /api/v1 : authentification (code d'appareil, connexion par le
// navigateur, SSO Xbox, comptes locaux), groupes, mise en commun du jeton et scène du rejeu 3D.
package api

import (
	"context"
	"log/slog"

	"levelup/go-api/internal/platform/readbudget"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/api/middleware"
	"levelup/go-api/internal/domain"
	auth_platform "levelup/go-api/internal/platform/auth"
	"levelup/go-api/internal/service"
)

// mountAuth monte les routes d'authentification Halo. Rend le handler OAuth Xbox (nil hors mode "xbox"
// avec redirect URI) et l'achèvement des connexions par code d'appareil, que l'annuaire des joueurs
// réutilise.
func (m *apiV1Mount) mountAuth() (*handlers.XboxOAuthHandler, *service.AuthCompletion) {
	d := m.d
	// Sprint 15 : Device Code Flow + authentification Halo
	// D3 cohabitation (cf. SPRINT_XBOX_SSO §0bis) : en mode "xbox", la LinkStrategy
	// est XboxSSOLinkStrategy (login direct via XUID + création user si nouveau).
	// Hors mode xbox, c'est PasswordLinkStrategy (LinkIdentity sur user déjà connecté).
	authHandler := handlers.NewAuthHandler(d.sessionStore, d.attemptStore, d.tokenProvider)
	deviceCodeCompletion, deviceCodeProfileGate := m.buildDeviceCodeCompletion()
	xboxLinkStrategy := m.linkAuthStrategy(authHandler, deviceCodeCompletion, deviceCodeProfileGate)
	authHandler.MountDeviceFlow(m.r, m.apiOpt) // POST /auth/device-flow/start + GET /auth/device-flow/{attempt_id} (Huma)
	mountBrowserLoginStart(m.r, d.browserLogin, m.apiOpt)
	return m.mountXboxOAuthAliases(xboxLinkStrategy), deviceCodeCompletion
}

// buildDeviceCodeCompletion construit l'achèvement des connexions par code d'appareil (porte des jetons,
// accord local de mise en commun, première synchronisation) et rend la porte « profil suivi » que la
// stratégie SSO Xbox réutilise.
func (m *apiV1Mount) buildDeviceCodeCompletion() (*service.AuthCompletion, domain.ProfileGate) {
	cfg := m.cfg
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
	deviceCodeCompletion := service.NewAuthCompletion(m.d.authStore, deviceCodeTokenGate).
		WithLocalPoolGrant(cfg.Capabilities.PoolGrantedToLocalUser)
	// Jeton écrit = le joueur entre dans le pool et sa première synchronisation part tout de
	// suite (détachée de la requête : le re-scan et le cycle font du réseau).
	if sched := m.d.autoSyncScheduler; sched != nil {
		deviceCodeCompletion = deviceCodeCompletion.WithOnCredentialsWritten(func(ctx context.Context, xuid string) {
			slog.InfoContext(ctx, "auth_completion: jeton écrit — entrée dans le pool et cycle d'auto-sync", "xuid", xuid)
			go sched.OnCredentialsWritten(readbudget.Detach(ctx))
		})
	}
	return deviceCodeCompletion, deviceCodeProfileGate
}

// linkAuthStrategy pose sur authHandler la stratégie de liaison de l'identité Halo selon le mode
// d'authentification. Rend la stratégie SSO Xbox (nil hors mode "xbox"), que le flux OAuth réutilise.
func (m *apiV1Mount) linkAuthStrategy(authHandler *handlers.AuthHandler, deviceCodeCompletion *service.AuthCompletion,
	deviceCodeProfileGate domain.ProfileGate,
) auth_platform.LinkStrategy {
	d := m.d
	daemon := d.daemon
	var xboxLinkStrategy auth_platform.LinkStrategy
	if m.cfg.AuthMode == "xbox" {
		// PR 2.5b : daemonGetter retourne le daemon courant (capturé par closure).
		// Nil si le watcher n'est pas démarré (watcher_presence_enabled=false ou
		// pas de tokens initiaux). XboxSSOLinkStrategy résout lazy à chaque login.
		daemonGetter := func() service.WatcherDaemon {
			if daemon == nil {
				return nil
			}
			return daemon
		}
		xboxLinkStrategy = service.NewXboxSSOLinkStrategy(d.users).
			WithTokenStore(d.authStore).
			WithDaemonGetter(daemonGetter).
			WithInstanceLock(m.instanceLockedFn).
			WithProfileGate(deviceCodeProfileGate).
			WithInviteStore(d.invites).
			WithGroupStore(d.groupStore)
		authHandler.WithLinkStrategy(xboxLinkStrategy)
	} else {
		// Mode "none" / mot de passe : la stratégie historique lie l'identité Halo à
		// un compte déjà connecté ; la connexion réussie persiste en plus le jeton
		// (profil suivi) ou le garde jusqu'à la création du profil.
		authHandler.WithLinkStrategy(service.NewAuthLinkStrategy(
			auth_platform.NewPasswordLinkStrategy(d.users), deviceCodeCompletion))
	}
	return xboxLinkStrategy
}

// mountXboxOAuthAliases construit le handler du SSO Xbox et monte ses alias /api/v1 (mode "xbox" avec
// redirect URI seulement) ; rend le handler, nil sinon.
func (m *apiV1Mount) mountXboxOAuthAliases(xboxLinkStrategy auth_platform.LinkStrategy) *handlers.XboxOAuthHandler {
	cfg, d := m.cfg, m.d
	var xboxOAuthRoot *handlers.XboxOAuthHandler
	// PR 4 — Authorization Code Flow SSO Xbox (UX redirect, plus aboutie que
	// le Device Code). Enregistré uniquement en mode "xbox" + redirect URI
	// configuré. Sans la config Azure (plateforme "Web" + redirect URI dans
	// le portail), /authorize retourne AADSTS50011.
	if cfg.AuthMode == "xbox" && cfg.OAuthRedirectURI != "" {
		xboxOAuthHandler := handlers.NewXboxOAuthHandler(d.sessionStore, d.tokenProvider, cfg.DemoMode, cfg.OAuthRedirectURI).
			WithLinkStrategy(xboxLinkStrategy).
			WithAuthStore(d.authStore).
			WithInviteStore(d.invites)
		// Lie les routes racine /auth/xbox/* déclarées avant ce groupe (cf. supra) :
		// le redirect_uri Azure pointe sur le chemin racine, pas /api/v1.
		xboxOAuthRoot = xboxOAuthHandler
		// Alias /api/v1 conservés (le front initie via /api/v1/auth/xbox/login).
		m.r.Get("/auth/xbox/login", xboxOAuthHandler.LoginRedirect)
		m.r.Get("/auth/xbox/callback", xboxOAuthHandler.Callback)
	}
	return xboxOAuthRoot
}

// mountUserAuthAndGroups monte l'authentification locale, les groupes, la mise en commun du jeton et la
// scène du rejeu 3D.
func (m *apiV1Mount) mountUserAuthAndGroups() {
	r, cfg, d, apiOpt := m.r, m.cfg, m.d, m.apiOpt
	// Auth locale : login/register/logout (mode password).
	// D3 cohabitation : en mode "xbox", login réservé aux admins, register au bootstrap.
	userAuthHandler := handlers.NewUserAuthHandler(d.users, d.invites, d.sessionStore, cfg.RegistrationMode).
		WithAuthMode(cfg.AuthMode).
		WithInstanceLock(m.instanceLockedFn)
	userAuthHandler.Mount(r, apiOpt) // login/register/logout/password migrés vers Huma (Phase 3b)

	// Groupes/familles : gestion end-user (tout user authentifié + lié à une
	// identité Halo). Inviter à un groupe = générer un code "rejoindre le groupe"
	// (consommé via le login Xbox SSO, cf. XboxSSOLinkStrategy). RequireAuth seul
	// (pas RequireAdmin) : c'est de la fonction utilisateur, pas de l'ops.
	groupsHandler := handlers.NewGroupsHandler(d.groupStore, d.invites, d.users)
	// Mise en commun du jeton du user connecté (pool de synchro) : décision personnelle,
	// RequireAuth seul. nil-safe : sans scheduler, la décision est seulement persistée.
	var poolApplier handlers.PoolSharingApplier
	if d.autoSyncScheduler != nil {
		poolApplier = d.autoSyncScheduler
	}
	poolSharingHandler := handlers.NewPoolSharingHandler(d.authStore, poolApplier, d.users)
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth(cfg.DemoMode, cfg.AuthMode))
		groupsHandler.Mount(r, apiOpt) // 7 routes /groups migrées vers Huma (V72-01 / H5)
		poolSharingHandler.Mount(r, apiOpt)
		// Scène du rejeu 3D (bureau) : sous la même session que les routes du groupe.
		mountScene3D(r, cfg, m.reg.Replay3D(), titleSupportsReplay3D(d.fieldMappingsRegistry))
	})
}
