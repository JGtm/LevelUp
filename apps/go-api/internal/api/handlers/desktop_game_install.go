// Package handlers — desktop_game_install.go : POST /api/v1/desktop/game-install/search, la recherche de
// l'installation locale de Halo Infinite pour la boutique choisie (application de bureau).
//
// La route ne lit le disque qu'à ce POST : rien n'est cherché avant que l'utilisateur ait cliqué. Elle
// n'écrit rien ; le choix passe par PATCH /settings (clé `replay_3d`). Elle n'est montée que sous la
// capacité UseGameInstall et exige le cookie de la coquille (garde racine).
package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// codeGameInstallUnknownStore : la boutique demandée n'est ni steam ni xbox.
const codeGameInstallUnknownStore = "game_install_unknown_store"

// DesktopGameInstallHandler sert la recherche de l'installation du jeu.
type DesktopGameInstallHandler struct {
	svc port.GameInstallService
}

// NewDesktopGameInstallHandler crée le handler sur le service de recherche.
func NewDesktopGameInstallHandler(svc port.GameInstallService) *DesktopGameInstallHandler {
	return &DesktopGameInstallHandler{svc: svc}
}

// Mount enregistre la route au point de montage de l'appelant.
func (h *DesktopGameInstallHandler) Mount(r chi.Router, opts ...humacore.MountOption) {
	api := humacore.NewAPI(r, opts...)
	huma.Post(api, "/desktop/game-install/search", h.handleSearch,
		humacore.Op("postDesktopGameInstallSearch", "Search the local Halo Infinite installation for a store (desktop app)", "desktop"))
}

type gameInstallSearchInput struct {
	Body domain.GameInstallSearchRequest
}

type gameInstallSearchOutput struct {
	Body *domain.GameInstallSearchResult
}

func (h *DesktopGameInstallHandler) handleSearch(ctx context.Context, in *gameInstallSearchInput) (*gameInstallSearchOutput, error) {
	res, err := h.svc.Search(ctx, in.Body.Store)
	switch {
	case err == nil:
		return &gameInstallSearchOutput{Body: &res}, nil
	case errors.Is(err, domain.ErrGameInstallUnknownStore):
		return nil, humacore.NewErrorFrom(ctx, http.StatusBadRequest, codeGameInstallUnknownStore, err)
	default:
		return nil, humacore.NewErrorFrom(ctx, http.StatusInternalServerError, "game_install_search_error", err)
	}
}
