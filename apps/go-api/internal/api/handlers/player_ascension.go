// Package handlers — player_ascension.go : la route du profil par dimensions de la page Ascension.
//
// Route (sous /api/v1/players/{player_slug}/) :
//   - GET /ascension/profile?window=30d|90d|season|12m&scope=all|ranked|social : position du joueur par mesure et par dimension,
//     points forts et à travailler, prochain palier, contextes marquants, courbe de session.
//
// Le handler ne porte aucune logique : la fenêtre, les capacités du titre et les calculs vivent dans
// service/ascension, derrière port.PlayerAscensionService.
package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// PlayerAscensionHandler regroupe la route /ascension/profile.
type PlayerAscensionHandler struct {
	svc port.PlayerAscensionService
}

// NewPlayerAscensionHandler construit le handler.
func NewPlayerAscensionHandler(svc port.PlayerAscensionService) *PlayerAscensionHandler {
	return &PlayerAscensionHandler{svc: svc}
}

// Mount enregistre la route via Huma sur le sous-routeur chi (préfixe /players/{player_slug} et middlewares
// de propriété et de titre hérités).
func (h *PlayerAscensionHandler) Mount(r chi.Router, opts ...humacore.MountOption) {
	api := humacore.NewAPI(r, opts...)
	huma.Get(api, "/ascension/profile", h.handleGetProfile, humacore.Op("getPlayerAscensionProfile",
		"Dimension profile: position among the human players of the same matches, strengths and weaknesses, next tier", "progression"))
}

type ascensionProfileInput struct {
	PlayerSlug string `path:"player_slug"`
	Window     string `query:"window" enum:"30d,90d,season,12m" default:"90d" doc:"Analysis window; season starts at the current season start"`
	Scope      string `query:"scope" enum:"all,ranked,social" default:"all" doc:"Match scope: every part of the profile except the next tiers is computed on the matches of this scope only"`
}

type ascensionProfileOutput struct{ Body *domain.AscensionProfile }

func (h *PlayerAscensionHandler) handleGetProfile(ctx context.Context, in *ascensionProfileInput) (*ascensionProfileOutput, error) {
	prof, err := h.svc.ProfileInScope(ctx, in.PlayerSlug, in.Window, in.Scope, time.Now().UTC())
	switch {
	case err == nil:
		return &ascensionProfileOutput{Body: prof}, nil
	case isPlayerNotFound(err):
		return nil, progressionHTTPError(ctx, err)
	case errors.Is(err, port.ErrAscensionWindow):
		return nil, humacore.NewErrorFrom(ctx, http.StatusBadRequest, "invalid_window", err)
	case errors.Is(err, port.ErrAscensionScope):
		return nil, humacore.NewErrorFrom(ctx, http.StatusBadRequest, "invalid_scope", err)
	}
	slog.WarnContext(ctx, "ascension: profil", "player_slug", in.PlayerSlug, "err", err)
	return nil, humacore.NewErrorFrom(ctx, http.StatusInternalServerError, "ascension_profile_error", err)
}
