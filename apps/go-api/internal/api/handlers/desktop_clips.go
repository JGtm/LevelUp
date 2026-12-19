// Package handlers — desktop_clips.go : la file des clips des temps forts (application de bureau).
//
//	GET  /api/v1/desktop/clips                              la file, la place occupée, l'espace libre (lecture seule)
//	POST /api/v1/desktop/clips/cancel                       retirer un clip de la file ou abandonner son rendu
//	POST /api/v1/desktop/clips/settings                     régler le seuil d'avertissement du total occupé
//	POST /api/v1/desktop/clips/render/next                  la prochaine tâche de la page de rendu (prise du clip)
//	POST /api/v1/desktop/clips/render/{job_id}/progress     l'avancement du rendu ; `abort` quand la prise est perdue
//	POST /api/v1/desktop/clips/render/{job_id}/fail         l'échec du rendu
//	PUT  /api/v1/desktop/clips/render/{job_id}/video        le MP4 du clip, en flux (desktop_clips_video.go)
//
// Les routes ne sont montées que sous la capacité RenderClips (bureau) et exigent le cookie de la coquille (garde
// racine). La demande de clips (POST /players/{player_slug}/clips) est dans clips_request.go. Le handler décode, appelle
// le port et traduit ; les règles (quand rendre, doublon, reprise) vivent dans `service/clips`. Le texte d'un refus ne
// part jamais au client : il reçoit un code.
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

// Codes des refus de la file des clips.
const (
	codeClipsUnavailable  = "clips_unavailable"
	codeClipNotFound      = "clip_not_found"
	codeClipNotCancel     = "clip_not_cancellable"
	codeClipClaimLost     = "clip_claim_lost"
	codeClipTooLarge      = "clip_too_large"
	codeClipBadType       = "clip_bad_type"
	codeClipInvalid       = "clip_invalid"
	codeClipStoreError    = "clip_store_error"
	codeClipQueueError    = "clips_error"
	probeClipsRequest     = "clips.request"
	clipsMountBase        = "/desktop/clips"
	clipsRenderVideoRoute = clipsMountBase + "/render/{job_id}/video"
)

// DesktopClipsHandler sert la file des clips et le dépôt du MP4.
type DesktopClipsHandler struct {
	queue port.ClipQueue
}

// NewDesktopClipsHandler crée le handler sur la file.
func NewDesktopClipsHandler(queue port.ClipQueue) *DesktopClipsHandler {
	return &DesktopClipsHandler{queue: queue}
}

// Mount enregistre les routes Huma au point de montage de l'appelant ; le dépôt du MP4 (corps brut) se monte à part, par
// [DesktopClipsHandler.MountVideo].
func (h *DesktopClipsHandler) Mount(r chi.Router, opts ...humacore.MountOption) {
	api := humacore.NewAPI(r, opts...)
	huma.Get(api, clipsMountBase, h.handleState,
		humacore.Op("getDesktopClips", "Queue of the highlight clips, space used by the clips and free disk space (desktop app)", "desktop"))
	huma.Post(api, clipsMountBase+"/cancel", h.handleCancel,
		humacore.Op("postDesktopClipsCancel", "Remove a clip from the queue or abandon its rendering (desktop app)", "desktop"))
	huma.Post(api, clipsMountBase+"/settings", h.handleSettings,
		humacore.Op("postDesktopClipsSettings", "Set the warning threshold of the space used by the clips (desktop app)", "desktop"))
	huma.Post(api, clipsMountBase+"/render/next", h.handleNext,
		humacore.Op("postDesktopClipsRenderNext", "Next clip for the rendering page, or why there is none right now (desktop app)", "desktop"))
	huma.Post(api, clipsMountBase+"/render/{job_id}/progress", h.handleProgress,
		humacore.Op("postDesktopClipsRenderProgress", "Report the progress of a clip rendering; abort when the claim is lost (desktop app)", "desktop"))
	huma.Post(api, clipsMountBase+"/render/{job_id}/fail", h.handleFail,
		humacore.Op("postDesktopClipsRenderFail", "Report the failure of a clip rendering (desktop app)", "desktop"),
		humacore.DefaultStatus(http.StatusNoContent))
}

type clipsStateOutput struct {
	Body *domain.ClipQueueState
}

type clipsCancelInput struct {
	Body domain.ClipCancelRequest
}

type clipsSettingsInput struct {
	Body domain.ClipSettingsRequest
}

type clipsNextOutput struct {
	Body *domain.ClipNextResponse
}

type clipsProgressInput struct {
	JobID string `path:"job_id"`
	Body  domain.ClipProgressRequest
}

type clipsProgressOutput struct {
	Body *domain.ClipProgressResponse
}

type clipsFailInput struct {
	JobID string `path:"job_id"`
	Body  domain.ClipFailRequest
}

func (h *DesktopClipsHandler) handleState(ctx context.Context, _ *struct{}) (*clipsStateOutput, error) {
	st, err := h.queue.State(ctx)
	if err != nil {
		return nil, refuseClip(ctx, err)
	}
	return &clipsStateOutput{Body: &st}, nil
}

func (h *DesktopClipsHandler) handleCancel(ctx context.Context, in *clipsCancelInput) (*clipsStateOutput, error) {
	st, err := h.queue.Cancel(ctx, in.Body.JobID)
	if err != nil {
		return nil, refuseClip(ctx, err)
	}
	return &clipsStateOutput{Body: &st}, nil
}

func (h *DesktopClipsHandler) handleSettings(ctx context.Context, in *clipsSettingsInput) (*clipsStateOutput, error) {
	st, err := h.queue.SetWarnBytes(ctx, in.Body.WarnBytes)
	if err != nil {
		return nil, refuseClip(ctx, err)
	}
	return &clipsStateOutput{Body: &st}, nil
}

func (h *DesktopClipsHandler) handleNext(ctx context.Context, _ *struct{}) (*clipsNextOutput, error) {
	next, err := h.queue.NextTask(ctx)
	if err != nil {
		return nil, refuseClip(ctx, err)
	}
	return &clipsNextOutput{Body: &next}, nil
}

func (h *DesktopClipsHandler) handleProgress(ctx context.Context, in *clipsProgressInput) (*clipsProgressOutput, error) {
	ack, err := h.queue.Progress(ctx, in.JobID, in.Body.Claim, in.Body.Progress)
	if err != nil {
		return nil, refuseClip(ctx, err)
	}
	return &clipsProgressOutput{Body: &ack}, nil
}

func (h *DesktopClipsHandler) handleFail(ctx context.Context, in *clipsFailInput) (*struct{}, error) {
	if err := h.queue.Fail(ctx, in.JobID, in.Body.Claim, in.Body.Code, in.Body.Detail); err != nil {
		return nil, refuseClip(ctx, err)
	}
	return &struct{}{}, nil
}

// refuseClip traduit un refus de la file : file non reliée (503), clip inconnu (404), clip terminé (409), prise perdue
// (409), demande invalide (400). Un titre sans temps forts : 503 capability_not_supported. Toute autre erreur : 500.
func refuseClip(ctx context.Context, err error) error {
	if mapped, ok := MapCapabilityError(ctx, err, probeClipsRequest); ok {
		return mapped
	}
	switch {
	case errors.Is(err, domain.ErrClipUnavailable):
		return humacore.NewErrorFrom(ctx, http.StatusServiceUnavailable, codeClipsUnavailable, err)
	case errors.Is(err, domain.ErrClipNotFound):
		return humacore.NewErrorFrom(ctx, http.StatusNotFound, codeClipNotFound, err)
	case errors.Is(err, domain.ErrClipNotCancellable):
		return humacore.NewErrorFrom(ctx, http.StatusConflict, codeClipNotCancel, err)
	case errors.Is(err, domain.ErrClipClaimLost):
		return humacore.NewErrorFrom(ctx, http.StatusConflict, codeClipClaimLost, err)
	case errors.Is(err, domain.ErrClipInvalid):
		return humacore.NewErrorFrom(ctx, http.StatusBadRequest, codeClipInvalid, err)
	}
	return humacore.NewErrorFrom(ctx, http.StatusInternalServerError, codeClipQueueError, err)
}
