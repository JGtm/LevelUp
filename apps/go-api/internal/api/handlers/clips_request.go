package handlers

// clips_request.go — la demande de clips : POST /api/v1/players/{player_slug}/clips. Une liste de moments (match et
// identité du moment) ; la file garde chaque moment une fois (un doublon est sans effet) et rend un résultat par moment.
// Monté sous le groupe du joueur (titre actif, authentification des écritures, propriété du joueur), sous la capacité de
// titre `highlights` et seulement sous la capacité de déploiement RenderClips : hors du bureau la route n'existe pas.

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/port"
)

// ClipsRequestHandler reçoit les demandes de clips d'un joueur.
type ClipsRequestHandler struct {
	queue port.ClipQueue
}

// NewClipsRequestHandler crée le handler sur la file.
func NewClipsRequestHandler(queue port.ClipQueue) *ClipsRequestHandler {
	return &ClipsRequestHandler{queue: queue}
}

// Mount enregistre la route sur le sous-routeur chi (préfixe /players/{player_slug}).
func (h *ClipsRequestHandler) Mount(r chi.Router, opts ...humacore.MountOption) {
	api := humacore.NewAPI(r, opts...)
	huma.Post(api, "/clips", h.handleRequest,
		humacore.Op("postPlayerClips", "Queue the clips of highlight moments, rendered from the 3D replay (desktop app)", "highlights"),
		humacore.DefaultStatus(http.StatusAccepted))
}

type clipsRequestInput struct {
	PlayerSlug string `path:"player_slug"`
	Body       domain.ClipRequest
}

type clipsRequestOutput struct {
	Body *domain.ClipRequestResponse
}

// handleRequest met en file les moments demandés. Un moment refusé porte son code dans son résultat (200 sur la
// demande) ; une file non reliée est un 503, un titre sans temps forts un 503 capability_not_supported.
func (h *ClipsRequestHandler) handleRequest(ctx context.Context, in *clipsRequestInput) (*clipsRequestOutput, error) {
	slug := ctxkeys.TitleSlug(ctx)
	if slug == "" {
		slug = title.DefaultSlug
	}
	results, err := h.queue.Request(ctx, port.ClipRequestCall{TitleSlug: slug, PlayerSlug: in.PlayerSlug, Items: in.Body.Items})
	if err != nil {
		return nil, refuseClip(ctx, err)
	}
	return &clipsRequestOutput{Body: &domain.ClipRequestResponse{Items: results}}, nil
}
