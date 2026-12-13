// Package auth — refresh_loop.go : goroutine de refresh automatique des tokens XSTS.
//
// Vérifie toutes les checkInterval (5 min) :
//   - Si l'access_token OAuth expire dans < oauthMargin (10 min) → refresh via refresh_token
//   - Si le token XSTS expire dans < xstsMargin (15 min) → re-générer XBL + XSTS
//
// Notifie via un callback quand le XSTS est renouvelé (pour reconnecter le WebSocket RTA).
package auth

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"levelup/go-api/internal/observability/logging"
)

const (
	// refreshCheckInterval est l'intervalle de vérification des expirations.
	refreshCheckInterval = 5 * time.Minute
	// oauthRefreshMargin : refresh l'access_token si expire dans < 10 min.
	oauthRefreshMargin = 10 * time.Minute
	// xstsRefreshMargin : refresh le XSTS si expire dans < 20 min.
	// Marge volontairement large : un XSTS Xbox Live expire après ~60 min et
	// un subscribe refusé (status=3) survient si le token expire entre deux reconnexions.
	xstsRefreshMargin = 20 * time.Minute
	// xstsDefaultTTL est utilisé comme fallback si NotAfter est absent de la réponse XSTS.
	// Valeur conservatrice : un XSTS Xbox Live expire en pratique après 60 min.
	xstsDefaultTTL = 55 * time.Minute
	// oauthDefaultTTL est la durée de vie d'un access_token OAuth (~1h).
	oauthDefaultTTL = 60 * time.Minute
)

// RefreshCallback est appelé quand le XSTS est renouvelé.
// Le XSTSResult contient le nouveau token + userhash.
type RefreshCallback func(result *XSTSResult)

// XSTSAcquireFn est une fonction qui acquiert un token XSTS à partir d'un access_token.
// Utilisé pour faciliter les tests unitaires (injection de dépendance).
type XSTSAcquireFn func(ctx context.Context, accessToken string) (*XSTSResult, error)

// RefreshLoop gère le refresh automatique des tokens.
type RefreshLoop struct {
	store         *TokenStore
	multiMirror   *MultiUserTokenStore // PR 2.5b : mirror writes vers multi-user store (nullable)
	onXSTS        RefreshCallback
	interval      time.Duration
	acquireXSTSFn XSTSAcquireFn // nil → AcquireXSTSForRTA (prod)

	// onReauthNotify est invoqué UNE fois (transition) quand le refresh_token meurt
	// (reauth requise). Nullable. Sert au ping Discord opt-in (PR-B). Le marquage
	// d'état est fait directement sur multiMirror (MarkReauthRequired).
	onReauthNotify func(xuid, gamertag string)

	// onConsentLost est invoqué UNE fois quand l'accord du tracker est retiré (nullable).
	onConsentLost func(xuid string)
}

// NewRefreshLoop crée un RefreshLoop.
// onXSTSRefreshed est appelé quand un nouveau XSTS est obtenu (pour reconnecter RTA).
func NewRefreshLoop(store *TokenStore, onXSTSRefreshed RefreshCallback) *RefreshLoop {
	return &RefreshLoop{
		store:    store,
		onXSTS:   onXSTSRefreshed,
		interval: refreshCheckInterval,
	}
}

// WithMultiUserMirror branche le MultiUserTokenStore. Il joue deux rôles :
//   - SOURCE du refresh_token du tracker (unique depuis ADR 0023 Phase 5) ;
//   - destination miroir des écritures XSTS + access_token du tracker.
//
// nil → la boucle ne peut plus rafraîchir (aucune source de refresh_token) :
// elle skip proprement en Debug.
func (r *RefreshLoop) WithMultiUserMirror(multi *MultiUserTokenStore) *RefreshLoop {
	r.multiMirror = multi
	return r
}

// WithReauthNotify injecte le callback de notification (ping Discord opt-in)
// invoqué une seule fois lors de la transition « refresh_token mort » (PR-B).
func (r *RefreshLoop) WithReauthNotify(fn func(xuid, gamertag string)) *RefreshLoop {
	r.onReauthNotify = fn
	return r
}

// WithConsentLost branche le rappel invoqué UNE fois quand le compte du tracker n'a plus d'accord de
// mise en commun (ADR 0038, amendement du 2026-12-08) : la boucle s'arrête alors d'elle-même, sans
// avoir utilisé le jeton, et l'appelant arrête ce que le tracker alimente.
func (r *RefreshLoop) WithConsentLost(fn func(xuid string)) *RefreshLoop {
	r.onConsentLost = fn
	return r
}

// Run démarre la boucle de refresh. Bloquant — à lancer dans une goroutine.
// S'arrête quand ctx est annulé. L'annulation interrompt un échange HTTP en cours (les requêtes
// portent ctx) mais jamais une écriture de jeton : une fois la réponse lue, le refresh_token
// tourné et l'access_token sont persistés (écritures atomiques, sans ctx) avant que check ne
// rende la main, donc avant que l'appelant qui attend Run ne ferme les bases.
func (r *RefreshLoop) Run(ctx context.Context) {
	// Sprint B1 commit 17 : event_id sur la loop globale (un id pour toute
	// la vie du process). Chaque check() crée son propre sous-event_id pour
	// granularité par tick.
	ctx, loopID := logging.WithEvent(ctx, "auth.token_refresh_loop")
	slog.InfoContext(ctx, "refresh_loop: démarré",
		"check_interval", r.interval,
		"oauth_margin", oauthRefreshMargin,
		"xsts_margin", xstsRefreshMargin,
		"event", loopID,
	)

	// Vérification initiale immédiate
	if !r.check(ctx) {
		return
	}

	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.InfoContext(ctx, "refresh_loop: arrêté")
			return
		case <-ticker.C:
			if !r.check(ctx) {
				return
			}
		}
	}
}

// check effectue une vérification et un refresh si nécessaire. Rend false quand la boucle doit
// s'arrêter : l'accord de mise en commun du compte du tracker est retiré.
func (r *RefreshLoop) check(ctx context.Context) bool {
	tokens, err := r.store.Load()
	if err != nil {
		slog.WarnContext(ctx, "refresh_loop: erreur lecture token store", "err", err)
		return true
	}

	// ADR 0038 (amendement du 2026-12-08) : l'accord est relu à chaque contrôle, avant tout usage du
	// jeton. Retiré : la boucle s'arrête. Illisible : ce n'est pas un retrait, le jeton ne sert pas ce
	// tour-ci et le prochain contrôle relit.
	switch r.trackerConsent(ctx, tokens) {
	case consentWithdrawn:
		return false
	case consentUnknown:
		return true
	}

	// ADR 0023 Phase 5 (2026-08-25) : le refresh_token vient du
	// MultiUserTokenStore (source unique), plus du fichier watcher_tokens.json.
	refreshToken := r.trackerRefreshToken(tokens)
	if refreshToken == "" {
		slog.DebugContext(ctx, "refresh_loop: pas de refresh_token dans le store, skip",
			"xuid", tokens.XSTSXUID)
		return true
	}

	// Étape 1 : refresh access_token si nécessaire
	if !tokens.IsOAuthValid(oauthRefreshMargin) {
		slog.InfoContext(ctx, "refresh_loop: access_token expiré ou proche expiration, refresh...")
		if err := r.refreshOAuth(ctx, tokens, refreshToken); err != nil {
			if ctx.Err() != nil {
				// Arrêt demandé : l'échange a été interrompu AVANT toute réponse, le refresh_token
				// stocké reste celui qui était valide ; rien n'a été écrit.
				slog.InfoContext(ctx, "refresh_loop: refresh OAuth interrompu par l'arrêt", "err", err)
				return true
			}
			slog.ErrorContext(ctx, "refresh_loop: échec refresh OAuth", "err", err)
			return true
		}
		// Recharger après update
		tokens, err = r.store.Load()
		if err != nil {
			slog.WarnContext(ctx, "refresh_loop: erreur relecture après OAuth refresh", "err", err)
			return true
		}
	}

	// Étape 2 : refresh XSTS si nécessaire
	if !tokens.IsXSTSValid(xstsRefreshMargin) {
		slog.InfoContext(ctx, "refresh_loop: XSTS expiré ou proche expiration, refresh...")
		r.refreshXSTS(ctx, tokens)
	}
	return true
}

// consentVerdict est le résultat d'une relecture de l'accord du tracker.
type consentVerdict int

const (
	// consentGranted : accord enregistré et non retiré, le jeton peut servir.
	consentGranted consentVerdict = iota
	// consentWithdrawn : retrait ou absence de décision, le jeton ne sert plus.
	consentWithdrawn
	// consentUnknown : le fichier de jetons ne se lit pas, ni accord ni retrait prouvé.
	consentUnknown
)

// trackerConsent relit dans le magasin l'accord du compte du tracker (par son xuid). Sans magasin
// miroir ni xuid, rien ne désigne un compte : accordé, la boucle n'a alors aucun jeton à utiliser
// (trackerRefreshToken rend ""). Sur un retrait, journalise la cause et prévient l'appelant une fois.
func (r *RefreshLoop) trackerConsent(ctx context.Context, tokens *StoredTokens) consentVerdict {
	if r.multiMirror == nil || tokens.XSTSXUID == "" {
		return consentGranted
	}
	granted, err := r.multiMirror.PoolConsent(tokens.XSTSXUID)
	switch {
	case err == nil && granted:
		return consentGranted
	case err == nil || errors.Is(err, ErrUserTokensNotFound):
		slog.WarnContext(ctx, "refresh_loop: accord de mise en commun retiré ou absent, le jeton du suivi de présence ne sert plus, suivi arrêté",
			"xuid", tokens.XSTSXUID, "hint", "un accord redonné dans les réglages (onglet Synchronisation) ne reprend le suivi qu'au prochain démarrage du serveur")
		r.eraseTrackerState(ctx, tokens.XSTSXUID)
		if r.onConsentLost != nil {
			r.onConsentLost(tokens.XSTSXUID)
		}
		return consentWithdrawn
	default:
		slog.ErrorContext(ctx, "refresh_loop: lecture de l'accord de mise en commun échouée, jeton non utilisé ce tour-ci",
			"xuid", tokens.XSTSXUID, "err", err)
		return consentUnknown
	}
}

// eraseTrackerState efface l'état du tracker rangé sur disque (XSTS, access_token, identité) quand son
// accord est prouvé retiré : le jeton ne reste pas lisible jusqu au démarrage suivant. Les jetons du
// compte, dans le magasin multi-utilisateur, ne sont pas touchés. Un échec d effacement est journalisé ;
// le démarrage suivant efface de toute façon l'état d'un compte sans accord.
func (r *RefreshLoop) eraseTrackerState(ctx context.Context, xuid string) {
	if err := r.store.Save(&StoredTokens{}); err != nil {
		slog.ErrorContext(ctx, "refresh_loop: effacement de l'état du tracker après retrait d'accord échoué", "xuid", xuid, "err", err)
	}
}

// trackerRefreshToken lit le refresh_token du tracker dans le MultiUserTokenStore
// (source unique ADR 0023, keyé par le xuid du tracker). "" si indisponible.
func (r *RefreshLoop) trackerRefreshToken(tokens *StoredTokens) string {
	if r.multiMirror == nil || tokens.XSTSXUID == "" {
		return ""
	}
	u, err := r.multiMirror.Load(tokens.XSTSXUID)
	if err != nil || u == nil {
		return ""
	}
	return u.OAuthRefreshToken
}

// refreshOAuth utilise le refresh_token pour obtenir un nouvel access_token.
func (r *RefreshLoop) refreshOAuth(ctx context.Context, tokens *StoredTokens, refreshToken string) error {
	// D3-03 (revue 2026-06-01) : variante AVEC rotation. Microsoft tourne le
	// refresh_token à CHAQUE usage ; l'ancienne ExchangeRefreshToken (sans rotation)
	// jetait le RT rotaté → l'ancien RT stocké finissait par devenir invalide
	// (classe incident invalid_grant, ADR 0023). On propage le RT rotaté au store.
	accessToken, rotatedRT, _, err := ExchangeRefreshTokenWithRotation(
		WithRefreshXUID(ctx, tokens.XSTSXUID), refreshToken)
	if err != nil {
		return err
	}
	if accessToken == "" {
		slog.WarnContext(ctx, "refresh_loop: refresh_token révoqué ou expiré")
		r.signalReauthRequired(ctx, tokens)
		return nil
	}
	// Rotation persistée dans le MultiUserTokenStore (source unique) ; le store
	// mono-user ne reçoit QUE l'access_token (état propre du watcher).
	if rotatedRT != "" && rotatedRT != refreshToken && tokens.XSTSXUID != "" {
		if werr := r.multiMirror.UpdateOAuthRefreshToken(tokens.XSTSXUID, rotatedRT); werr != nil {
			slog.ErrorContext(ctx, "refresh_loop: persistance RT rotaté échouée — chaîne auth à risque",
				"xuid", tokens.XSTSXUID, "err", werr)
		}
	}
	if err := r.store.UpdateOAuth(accessToken, oauthDefaultTTL); err != nil {
		return err
	}
	slog.InfoContext(ctx, "refresh_loop: access_token renouvelé")
	// Refresh OK → l'éventuel flag reauth_required du tracker est obsolète.
	r.clearReauthRequired(ctx, tokens)
	// PR 2.5b — mirror OAuth refresh vers multi-user store si configuré.
	r.mirrorTrackerToMultiUser(ctx)
	return nil
}

// signalReauthRequired marque reauth_required (mirror multi-user) et notifie une
// seule fois (transition) — refresh_token du tracker mort. Best-effort.
func (r *RefreshLoop) signalReauthRequired(ctx context.Context, tokens *StoredTokens) {
	if r.multiMirror == nil || tokens.XSTSXUID == "" {
		return
	}
	newly, err := r.multiMirror.MarkReauthRequired(tokens.XSTSXUID, tokens.XSTSGamertag)
	if err != nil {
		slog.WarnContext(ctx, "refresh_loop: marquage reauth_required échoué", "xuid", tokens.XSTSXUID, "err", err)
		return
	}
	if newly {
		slog.WarnContext(ctx, "refresh_loop: reauth_required — reconnexion Xbox nécessaire",
			"xuid", tokens.XSTSXUID, "gamertag", tokens.XSTSGamertag)
		if r.onReauthNotify != nil {
			r.onReauthNotify(tokens.XSTSXUID, tokens.XSTSGamertag)
		}
	}
}

// clearReauthRequired efface le flag reauth_required du tracker après un refresh OK.
func (r *RefreshLoop) clearReauthRequired(ctx context.Context, tokens *StoredTokens) {
	if r.multiMirror == nil || tokens.XSTSXUID == "" {
		return
	}
	if err := r.multiMirror.ClearReauthRequired(tokens.XSTSXUID); err != nil {
		slog.WarnContext(ctx, "refresh_loop: clear reauth_required échoué", "xuid", tokens.XSTSXUID, "err", err)
	}
}

// refreshXSTS obtient un nouveau token XSTS pour RTA.
func (r *RefreshLoop) refreshXSTS(ctx context.Context, tokens *StoredTokens) {
	if tokens.AccessToken == "" {
		slog.WarnContext(ctx, "refresh_loop: pas d'access_token pour refresh XSTS")
		return
	}

	acquireFn := r.acquireXSTSFn
	if acquireFn == nil {
		acquireFn = AcquireXSTSForRTA
	}
	result, err := acquireFn(ctx, tokens.AccessToken)
	if err != nil {
		if ctx.Err() != nil {
			slog.InfoContext(ctx, "refresh_loop: acquisition XSTS interrompue par l'arrêt", "err", err)
			return
		}
		slog.ErrorContext(ctx, "refresh_loop: échec acquisition XSTS", "err", err)
		return
	}

	if err := r.store.UpdateXSTS(result, xstsDefaultTTL); err != nil {
		slog.ErrorContext(ctx, "refresh_loop: échec sauvegarde XSTS", "err", err)
		return
	}

	// Utiliser la vraie date d'expiration si NotAfter est renseigné.
	expiresAt := result.NotAfter
	if expiresAt.IsZero() {
		expiresAt = time.Now().Add(xstsDefaultTTL)
	}
	slog.InfoContext(ctx, "refresh_loop: XSTS renouvelé",
		"gamertag", result.Gamertag,
		"xuid", result.XUID,
		"expires_at", expiresAt,
	)

	// PR 2.5b — mirror XSTS vers multi-user store si configuré.
	r.mirrorTrackerToMultiUser(ctx)

	if r.onXSTS != nil {
		r.onXSTS(result)
	}
}

// mirrorTrackerToMultiUser copie l'état tracker actuel (legacy TokenStore)
// vers MultiUserTokenStore[XSTSXUID]. Best-effort : log WARN sur échec mais
// pas de propagation. Skip silencieux si multiMirror nil ou tokens incomplets.
func (r *RefreshLoop) mirrorTrackerToMultiUser(ctx context.Context) {
	if r.multiMirror == nil {
		return
	}
	tokens, err := r.store.Load()
	if err != nil {
		slog.DebugContext(ctx, "refresh_loop: mirror — Load legacy échoué", "err", err)
		return
	}
	if tokens.XSTSXUID == "" {
		slog.DebugContext(ctx, "refresh_loop: mirror — xuid vide, skip")
		return
	}
	// Read-modify-write : PRÉSERVER le refresh_token + les flags reauth
	// déjà dans le store (ex. RT e1cb35ab frais semé par le callback SSO). Upsert
	// remplace TOUTE l'entrée ; un UserTokens neuf (sans RT) écraserait le RT du
	// store à vide → la migration boot le re-remplirait avec un RT env legacy
	// périmé → AADSTS70000 en boucle (incident 2026-06-13). Le mirror ne pousse
	// QUE les champs XSTS/access issus du tracker.
	mirror, lerr := r.multiMirror.Load(tokens.XSTSXUID)
	if lerr != nil || mirror == nil {
		mirror = &UserTokens{XUID: tokens.XSTSXUID}
	}
	if tokens.XSTSGamertag != "" {
		mirror.Gamertag = tokens.XSTSGamertag
	}
	mirror.XSTSToken = tokens.XSTSToken
	mirror.XSTSUserHash = tokens.XSTSUserHash
	mirror.XSTSExpiresAt = tokens.XSTSExpiresAt
	mirror.AccessToken = tokens.AccessToken
	mirror.OAuthExpiresAt = tokens.OAuthExpiresAt
	if err := r.multiMirror.Upsert(mirror); err != nil {
		slog.WarnContext(ctx, "refresh_loop: mirror vers multi-user store échoué (non-bloquant)",
			"xuid", tokens.XSTSXUID, "err", err)
		return
	}
	slog.DebugContext(ctx, "refresh_loop: mirror tracker -> multi-user OK",
		"xuid", tokens.XSTSXUID, "gamertag", tokens.XSTSGamertag)
}
