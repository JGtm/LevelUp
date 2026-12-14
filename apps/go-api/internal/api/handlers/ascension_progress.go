// Package handlers — ascension_progress.go : endpoint HTTP de l'onglet Progresser d'Ascension.
//
// Route exposée (sous /api/v1/players/{player_slug}/) :
//   - GET /ascension/progress : cap du moment, objectifs en cours, suggestions du coach, arc en cours.
//
// Lecture seule : tout est assemblé à la demande par le service de l'onglet.
package handlers

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/port"
)

// AscensionProgressHandler sert l'onglet Progresser d'un joueur.
type AscensionProgressHandler struct {
	svc       port.AscensionProgressService
	titleSlug string
}

// NewAscensionProgressHandler construit le handler.
func NewAscensionProgressHandler(svc port.AscensionProgressService, titleSlug string) *AscensionProgressHandler {
	if titleSlug == "" {
		titleSlug = title.DefaultSlug
	}
	return &AscensionProgressHandler{svc: svc, titleSlug: titleSlug}
}

// Mount enregistre la route sur le sous-routeur du joueur.
func (h *AscensionProgressHandler) Mount(r chi.Router, opts ...humacore.MountOption) {
	api := humacore.NewAPI(r, opts...)
	huma.Get(api, "/ascension/progress", h.handleProgress,
		humacore.Op("getAscensionProgress", "Player progress: current focus, running objectives, coach suggestions, current arc", "progression"))
}

type ascensionProgressInput struct {
	PlayerSlug string `path:"player_slug"`
}

type ascensionProgressOutput struct{ Body domain.AscensionProgress }

// handleProgress : GET /ascension/progress.
func (h *AscensionProgressHandler) handleProgress(ctx context.Context, in *ascensionProgressInput) (*ascensionProgressOutput, error) {
	out, err := h.svc.Progress(ctx, in.PlayerSlug, requestTitleSlug(ctx, h.titleSlug), time.Now().UTC())
	if err != nil {
		if isPlayerNotFound(err) {
			return nil, progressionHTTPError(ctx, err)
		}
		slog.WarnContext(ctx, "ascension progress: build", "player", in.PlayerSlug, "err", err)
		return nil, humacore.NewErrorFrom(ctx, http.StatusInternalServerError, "ascension_progress_error", err)
	}
	return &ascensionProgressOutput{Body: out}, nil
}
