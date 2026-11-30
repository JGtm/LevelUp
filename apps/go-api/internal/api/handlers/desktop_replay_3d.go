// Package handlers — desktop_replay_3d.go : l'état d'ensemble de la préparation du rejeu 3D et la libération de la
// place (application de bureau) :
//
//	GET  /api/v1/desktop/replay-3d/state   la file, la place occupée, le plafond, l'espace libre, les bibliothèques
//	POST /api/v1/desktop/replay-3d/purge   « Libérer l'espace » : une carte, un match, ou les cartes les plus anciennes
//
// Les routes ne sont montées que sous la capacité UseGameInstall et exigent le cookie de la coquille (garde racine).
// La libération est une commande de l'utilisateur : le serveur ne retire jamais de lui-même autre chose que ce que
// le plafond du cache lui fait retirer.
package handlers

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// DesktopReplay3DHandler sert l'état d'ensemble et la libération de la place.
type DesktopReplay3DHandler struct {
	control port.Replay3DControl
}

// NewDesktopReplay3DHandler crée le handler sur la préparation 3D.
func NewDesktopReplay3DHandler(control port.Replay3DControl) *DesktopReplay3DHandler {
	return &DesktopReplay3DHandler{control: control}
}

// Mount enregistre les deux routes au point de montage de l'appelant.
func (h *DesktopReplay3DHandler) Mount(r chi.Router, opts ...humacore.MountOption) {
	api := humacore.NewAPI(r, opts...)
	huma.Get(api, "/desktop/replay-3d/state", h.handleState,
		humacore.Op("getDesktopReplay3DState", "Queue, disk usage, cap, free space and shared libraries of the 3D replay preparation (desktop app)", "desktop"))
	huma.Post(api, "/desktop/replay-3d/purge", h.handlePurge,
		humacore.Op("postDesktopReplay3DPurge", "Free disk space taken by the 3D replay files (desktop app)", "desktop"))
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

func (h *DesktopReplay3DHandler) handleState(ctx context.Context, _ *struct{}) (*desktopReplay3DStateOutput, error) {
	st, err := h.control.DesktopState(ctx)
	if err != nil {
		return nil, refuseReplay3D(ctx, err)
	}
	return &desktopReplay3DStateOutput{Body: &st}, nil
}

func (h *DesktopReplay3DHandler) handlePurge(ctx context.Context, in *desktopReplay3DPurgeInput) (*desktopReplay3DPurgeOutput, error) {
	res, err := h.control.Purge(ctx, in.Body)
	if err != nil {
		return nil, refuseReplay3D(ctx, err)
	}
	return &desktopReplay3DPurgeOutput{Body: &res}, nil
}
