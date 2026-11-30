// Package handlers — desktop_replay_3d.go : l'état d'ensemble de la préparation du rejeu 3D, la libération de la
// place et les commandes de la page « Travaux » de l'administration (application de bureau) :
//
//	GET  /api/v1/desktop/replay-3d/state                 la file, la place occupée, le plafond, l'espace libre, les bibliothèques
//	POST /api/v1/desktop/replay-3d/purge                 « Libérer l'espace » : une carte, un match, ou les cartes les plus anciennes
//	POST /api/v1/desktop/replay-3d/jobs/promote          passer une demande de la file devant
//	POST /api/v1/desktop/replay-3d/jobs/cancel           retirer une demande de la file ou arrêter sa construction
//	POST /api/v1/desktop/replay-3d/jobs/retry            réessayer un échec, ou tous les échecs réessayables
//	POST /api/v1/desktop/replay-3d/jobs/clear-failures   effacer la liste des échecs récents
//
// L'état d'ensemble porte aussi le détail des travaux (en cours, file ordonnée, échecs récents, derniers prêts) ; les
// quatre commandes de la page rendent l'état mis à jour. Les routes ne sont montées que sous la capacité
// UseGameInstall et exigent le cookie de la coquille (garde racine). La libération est une commande de l'utilisateur :
// le serveur ne retire jamais de lui-même autre chose que ce que le plafond du cache lui fait retirer.
package handlers

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// DesktopReplay3DHandler sert l'état d'ensemble, la libération de la place et les commandes des travaux.
type DesktopReplay3DHandler struct {
	control port.Replay3DControl
}

// NewDesktopReplay3DHandler crée le handler sur la préparation 3D.
func NewDesktopReplay3DHandler(control port.Replay3DControl) *DesktopReplay3DHandler {
	return &DesktopReplay3DHandler{control: control}
}

// Mount enregistre les routes au point de montage de l'appelant.
func (h *DesktopReplay3DHandler) Mount(r chi.Router, opts ...humacore.MountOption) {
	api := humacore.NewAPI(r, opts...)
	huma.Get(api, "/desktop/replay-3d/state", h.handleState,
		humacore.Op("getDesktopReplay3DState", "Queue, jobs, disk usage, cap, free space and shared libraries of the 3D replay preparation (desktop app)", "desktop"))
	huma.Post(api, "/desktop/replay-3d/purge", h.handlePurge,
		humacore.Op("postDesktopReplay3DPurge", "Free disk space taken by the 3D replay files (desktop app)", "desktop"))
	huma.Post(api, "/desktop/replay-3d/jobs/promote", h.handlePromote,
		humacore.Op("postDesktopReplay3DJobPromote", "Move a queued 3D replay preparation to the front of the queue (desktop app)", "desktop"))
	huma.Post(api, "/desktop/replay-3d/jobs/cancel", h.handleCancelJob,
		humacore.Op("postDesktopReplay3DJobCancel", "Remove a 3D replay preparation from the queue or stop its build (desktop app)", "desktop"))
	huma.Post(api, "/desktop/replay-3d/jobs/retry", h.handleRetry,
		humacore.Op("postDesktopReplay3DJobRetry", "Retry one failed 3D replay preparation, or every retryable one (desktop app)", "desktop"))
	huma.Post(api, "/desktop/replay-3d/jobs/clear-failures", h.handleClearFailures,
		humacore.Op("postDesktopReplay3DJobClearFailures", "Clear the list of recent 3D replay preparation failures (desktop app)", "desktop"))
}

type desktopReplay3DStateOutput struct {
	Body *domain.Replay3DDesktopState
}

type desktopReplay3DPurgeInput struct {
	Body domain.Replay3DPurgeRequest
}

type desktopReplay3DPurgeOutput struct {
	Body *domain.Replay3DPurgeResult
}

type desktopReplay3DJobInput struct {
	Body domain.Replay3DJobRef
}

type desktopReplay3DRetryInput struct {
	Body domain.Replay3DRetryRequest
}

func (h *DesktopReplay3DHandler) handleState(ctx context.Context, _ *struct{}) (*desktopReplay3DStateOutput, error) {
	st, err := h.control.DesktopState(ctx)
	return h.stateOutput(ctx, st, err)
}

func (h *DesktopReplay3DHandler) handlePurge(ctx context.Context, in *desktopReplay3DPurgeInput) (*desktopReplay3DPurgeOutput, error) {
	res, err := h.control.Purge(ctx, in.Body)
	if err != nil {
		return nil, refuseReplay3D(ctx, err)
	}
	return &desktopReplay3DPurgeOutput{Body: &res}, nil
}

func (h *DesktopReplay3DHandler) handlePromote(ctx context.Context, in *desktopReplay3DJobInput) (*desktopReplay3DStateOutput, error) {
	st, err := h.control.PromoteJob(ctx, in.Body)
	return h.stateOutput(ctx, st, err)
}

func (h *DesktopReplay3DHandler) handleCancelJob(ctx context.Context, in *desktopReplay3DJobInput) (*desktopReplay3DStateOutput, error) {
	st, err := h.control.CancelJob(ctx, in.Body)
	return h.stateOutput(ctx, st, err)
}

func (h *DesktopReplay3DHandler) handleRetry(ctx context.Context, in *desktopReplay3DRetryInput) (*desktopReplay3DStateOutput, error) {
	st, err := h.control.RetryFailed(ctx, in.Body.Job)
	return h.stateOutput(ctx, st, err)
}

func (h *DesktopReplay3DHandler) handleClearFailures(ctx context.Context, _ *struct{}) (*desktopReplay3DStateOutput, error) {
	st, err := h.control.ClearFailures(ctx)
	return h.stateOutput(ctx, st, err)
}

// stateOutput rend l'état d'ensemble que la commande ou la lecture vient de produire, ou son refus.
func (h *DesktopReplay3DHandler) stateOutput(ctx context.Context, st domain.Replay3DDesktopState, err error) (*desktopReplay3DStateOutput, error) {
	if err != nil {
		return nil, refuseReplay3D(ctx, err)
	}
	return &desktopReplay3DStateOutput{Body: &st}, nil
}
