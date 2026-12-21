package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/api/middleware"
	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
)

// decodeCreatePlayerRequest lit le corps de POST /setup/players : JSON valide, gamertag
// non vide de 50 caractères au plus, limite d'historique valide (comme PATCH
// …/history-limit, avant toute création), mode de profil par défaut « xbox ».
func decodeCreatePlayerRequest(ctx context.Context, raw []byte) (domain.CreatePlayerProfileRequest, *domain.HistoryLimit, error) {
	var req domain.CreatePlayerProfileRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return req, nil, humacore.NewError(http.StatusBadRequest, "invalid_body", "Corps de requête JSON invalide.")
	}
	req.Gamertag = strings.TrimSpace(req.Gamertag)
	if req.Gamertag == "" || len(req.Gamertag) > 50 {
		return req, nil, humacore.NewError(http.StatusBadRequest, "invalid_gamertag", "Le gamertag est vide ou trop long.")
	}
	historyLimit, err := normalizeCreateHistoryLimit(ctx, req)
	if err != nil {
		return req, nil, err
	}
	if req.ProfileMode == "" {
		req.ProfileMode = authModeXbox
	}
	return req, historyLimit, nil
}

// pinToProvisioningGrant épingle la requête à l'identité du porteur d'un droit de
// provisioning, quel que soit profile_mode. Sans cela un invité pouvait envoyer
// profile_mode "azure_manual" (ou un xuid vide) et sauter le contrôle d'identité, donc
// écrire dans db_profiles.json un profil pour un gamertag et un xuid étrangers. Le droit
// ne vaut que pour SON premier profil : gamertag et xuid du compte, mode xbox. Sans
// porteur (grantHolder nil), la requête reste inchangée.
func pinToProvisioningGrant(ctx context.Context, req *domain.CreatePlayerProfileRequest, grantHolder *domain.User) error {
	if grantHolder == nil {
		return nil
	}
	if !strings.EqualFold(req.Gamertag, grantHolder.Gamertag) ||
		(req.XUID != "" && req.XUID != grantHolder.XUID) {
		slog.WarnContext(ctx, "setup: droit de provisioning refusé — identité étrangère",
			"username", grantHolder.Username, "gamertag", req.Gamertag, "xuid", req.XUID)
		return humacore.NewError(http.StatusConflict, "identity_mismatch",
			"Le droit de provisioning ne vaut que pour votre propre compte Xbox.")
	}
	req.XUID = grantHolder.XUID
	req.ProfileMode = authModeXbox
	return nil
}

// resolveCreateTitleSlug choisit le titre cible : priorité au corps (onboarding
// multi-titre, un profil par titre choisi), sinon le titre du contexte (en-tête ou
// session), sinon le titre par défaut.
func resolveCreateTitleSlug(ctx context.Context, bodySlug string) string {
	titleSlug := strings.TrimSpace(bodySlug)
	if titleSlug == "" {
		titleSlug = ctxkeys.TitleSlug(ctx)
	}
	if titleSlug == "" {
		titleSlug = title.DefaultSlug
	}
	return titleSlug
}

// closeCreatePlayer clôt une création réussie : efface le droit de provisioning qui a
// servi (pour qu'il ne soit pas rejouable ; un échec est journalisé, la création reste
// acquise) puis pose le joueur créé comme joueur courant de la session, sauf keepCurrent
// (coéquipier à suivre : l'appelant reste sur son propre profil).
func (h *SetupHandler) closeCreatePlayer(ctx context.Context, grantHolder *domain.User, playerKey string, keepCurrent bool) {
	if grantHolder != nil && h.grantClearer != nil {
		if err := h.grantClearer.SetProvisionGrant(grantHolder.Username, ""); err != nil {
			slog.ErrorContext(ctx, "setup: effacement du droit de provisioning échoué",
				"username", grantHolder.Username, "err", err)
		}
	}
	if keepCurrent {
		return
	}
	if sess := middleware.GetSession(ctx); sess != nil {
		slug := playerKey
		sess.CurrentPlayerSlug = &slug
		if err := h.sessionStore.Touch(sess); err != nil {
			slog.WarnContext(ctx, "setup: session non rafraîchie après création du joueur", "err", err)
		}
	}
}
