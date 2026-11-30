// Package handlers — replay_3d.go : la préparation du rejeu 3D d'un match (application de bureau).
//
//	GET  /players/{player_slug}/matches/{match_id}/replay/3d/state      200  état aux deux qualités
//	POST /players/{player_slug}/matches/{match_id}/replay/3d/prepare    200  demande du joueur {quality}
//	POST /players/{player_slug}/matches/{match_id}/replay/3d/cancel     200  annulation {quality}
//	GET  /players/{player_slug}/matches/{match_id}/replay/3d/document   200  document complet pour la scène
//
// Monté sous le groupe du rejeu (titre actif, auth des écritures, propriété du joueur, capacité de rejeu du titre,
// participation au match), sous la capacité de déploiement UseGameInstall, et seulement pour un titre qui porte la
// capacité fine `film.replay_3d` (404 sinon). Le handler décode, appelle le port et traduit ; les règles
// vivent dans `service/replay3d`. Le texte d'un refus ne part jamais au client : il reçoit un code. Un refus faute
// de place n'est pas un refus : c'est l'état `no_space`, rendu en 200.
package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
)

// Codes des refus de la préparation 3D.
const (
	codeReplay3DSceneUnavailable = "replay_3d_unavailable_scene"
	codeReplay3DInvalidQuality   = "replay_3d_invalid_quality"
	codeReplay3DUnknownMatch     = "replay_3d_unknown_match"
	codeReplay3DNoReplay         = "replay_3d_needs_replay"
	codeReplay3DError            = "replay_3d_error"
	codeReplay3DBusy             = "replay_3d_building"
	codeReplay3DJobNotFound      = "replay_3d_job_not_found"
	codeReplay3DPlayerNoXUID     = "replay_3d_player_unknown"
	probeReplay3D                = "replay.3d"
)

// Replay3DHandler sert l'état et les commandes de la préparation 3D d'un match, et le document complet.
type Replay3DHandler struct {
	control       port.Replay3DControl
	xuid          PlayerXUIDResolver
	newDoc        ServiceFactory[port.ReplayFullDocument]
	titleSupports func(titleSlug string) bool
}

// NewReplay3DHandler construit le handler. titleSupports dit si un titre porte la capacité `film.replay_3d` ; xuid
// donne le joueur du chemin, dont le jeton sert aux lectures de l'API Halo.
func NewReplay3DHandler(control port.Replay3DControl, xuid PlayerXUIDResolver,
	newDoc ServiceFactory[port.ReplayFullDocument], titleSupports func(titleSlug string) bool,
) *Replay3DHandler {
	return &Replay3DHandler{control: control, xuid: xuid, newDoc: newDoc, titleSupports: titleSupports}
}

// Mount enregistre les quatre routes sur le sous-routeur chi (préfixe /players/{player_slug}).
func (h *Replay3DHandler) Mount(r chi.Router, opts ...humacore.MountOption) {
	api := humacore.NewAPI(r, opts...)
	huma.Get(api, "/matches/{match_id}/replay/3d/state", h.handleState,
		humacore.Op("getPlayerMatchReplay3DState", "State of the 3D replay preparation of a match, at both qualities (desktop app)", "replay"))
	huma.Post(api, "/matches/{match_id}/replay/3d/prepare", h.handlePrepare,
		humacore.Op("postPlayerMatchReplay3DPrepare", "Prepare the 3D replay of a match, ahead of the automatic queue (desktop app)", "replay"))
	huma.Post(api, "/matches/{match_id}/replay/3d/cancel", h.handleCancel,
		humacore.Op("postPlayerMatchReplay3DCancel", "Cancel the 3D replay preparation of a match (desktop app)", "replay"))
	huma.Get(api, "/matches/{match_id}/replay/3d/document", h.handleDocument,
		humacore.Op("getPlayerMatchReplay3DDocument", "Full stored replay document of a match plus kill causes, for the 3D scene (desktop app)", "replay"))
}

type replay3DInput struct {
	PlayerSlug string `path:"player_slug"`
	MatchID    string `path:"match_id"`
}

type replay3DCommandInput struct {
	PlayerSlug string `path:"player_slug"`
	MatchID    string `path:"match_id"`
	Body       domain.Replay3DPrepareRequest
}

type replay3DStateOutput struct {
	Body *domain.Replay3DMatchState
}

type replay3DDocumentOutput struct {
	Body json.RawMessage
}

func (h *Replay3DHandler) handleState(ctx context.Context, in *replay3DInput) (*replay3DStateOutput, error) {
	ref, err := h.ref(ctx, in.PlayerSlug, in.MatchID)
	if err != nil {
		return nil, err
	}
	st, err := h.control.MatchState(ctx, ref)
	if err != nil {
		return nil, refuseReplay3D(ctx, err)
	}
	return &replay3DStateOutput{Body: &st}, nil
}

func (h *Replay3DHandler) handlePrepare(ctx context.Context, in *replay3DCommandInput) (*replay3DStateOutput, error) {
	ref, err := h.ref(ctx, in.PlayerSlug, in.MatchID)
	if err != nil {
		return nil, err
	}
	st, err := h.control.Prepare(ctx, ref, in.Body.Quality)
	if err != nil {
		return nil, refuseReplay3D(ctx, err)
	}
	return &replay3DStateOutput{Body: &st}, nil
}

func (h *Replay3DHandler) handleCancel(ctx context.Context, in *replay3DCommandInput) (*replay3DStateOutput, error) {
	ref, err := h.ref(ctx, in.PlayerSlug, in.MatchID)
	if err != nil {
		return nil, err
	}
	st, err := h.control.Cancel(ctx, ref, in.Body.Quality)
	if err != nil {
		return nil, refuseReplay3D(ctx, err)
	}
	return &replay3DStateOutput{Body: &st}, nil
}

// handleDocument sert le document stocké du match, avec ses causes des frags : la scène 3D le lit, la page 2D
// garde son document servi. 404 `replay_not_available` sans rejeu.
func (h *Replay3DHandler) handleDocument(ctx context.Context, in *replay3DInput) (*replay3DDocumentOutput, error) {
	if _, err := h.ref(ctx, in.PlayerSlug, in.MatchID); err != nil {
		return nil, err
	}
	svc, err := h.newDoc(ctx, in.PlayerSlug)
	if err != nil {
		return nil, humacore.NewErrorFrom(ctx, http.StatusNotFound, "player_not_found", err)
	}
	raw, err := svc.GetFullReplay(ctx, in.MatchID)
	if errors.Is(err, port.ErrReplayNotAvailable) {
		return nil, humacore.NewErrorFrom(ctx, http.StatusNotFound, "replay_not_available", err)
	}
	if err != nil {
		return nil, humacore.NewErrorFrom(ctx, http.StatusInternalServerError, "replay_error", err)
	}
	return &replay3DDocumentOutput{Body: raw}, nil
}

// ref valide la requête : capacité du titre, forme du match, joueur du chemin et son xuid.
func (h *Replay3DHandler) ref(ctx context.Context, playerSlug, matchID string) (port.Replay3DRef, error) {
	slug := ctxkeys.TitleSlug(ctx)
	if slug == "" {
		slug = title.DefaultSlug
	}
	if !h.titleSupports(slug) {
		err := fmt.Errorf("%w: %s for title %s", games.ErrCapabilityNotSupported, games.CapFilmReplay3D, slug)
		return port.Replay3DRef{}, humacore.NewErrorFrom(ctx, http.StatusNotFound, codeReplay3DSceneUnavailable, err)
	}
	if !title.IsValidMatchID(matchID) {
		return port.Replay3DRef{}, humacore.NewErrorFrom(ctx, http.StatusBadRequest, codeInvalidMatchID, errReplayGenerationInvalidMatchID)
	}
	xuid, ok := h.xuid(ctx, playerSlug)
	if !ok || xuid == "" {
		return port.Replay3DRef{}, humacore.NewErrorFrom(ctx, http.StatusNotFound, codeReplay3DPlayerNoXUID,
			fmt.Errorf("player %q has no xuid", playerSlug))
	}
	return port.Replay3DRef{TitleSlug: slug, MatchID: matchID, XUID: xuid}, nil
}

// refuseReplay3D traduit un refus du service : qualité inconnue (400), match inconnu (404), sans rejeu 2D (409),
// scène fermée (503), demande des travaux introuvable (404). Toute autre erreur passe par [mapServiceError].
func refuseReplay3D(ctx context.Context, err error) error {
	if mapped, ok := MapCapabilityError(ctx, err, probeReplay3D); ok {
		return mapped
	}
	switch {
	case errors.Is(err, domain.ErrReplay3DInvalidQuality):
		return humacore.NewErrorFrom(ctx, http.StatusBadRequest, codeReplay3DInvalidQuality, err)
	case errors.Is(err, domain.ErrReplay3DUnknownMatch):
		return humacore.NewErrorFrom(ctx, http.StatusNotFound, codeReplay3DUnknownMatch, err)
	case errors.Is(err, domain.ErrReplay3DNoReplay):
		return humacore.NewErrorFrom(ctx, http.StatusConflict, codeReplay3DNoReplay, err)
	case errors.Is(err, domain.ErrReplay3DUnavailable):
		return humacore.NewErrorFrom(ctx, http.StatusServiceUnavailable, codeReplay3DSceneUnavailable, err)
	case errors.Is(err, domain.ErrReplay3DJobNotFound):
		return humacore.NewErrorFrom(ctx, http.StatusNotFound, codeReplay3DJobNotFound, err)
	case errors.Is(err, domain.ErrReplay3DBuilding):
		return humacore.NewErrorFrom(ctx, http.StatusConflict, codeReplay3DBusy, err)
	}
	return mapServiceError(ctx, err, codeReplay3DError)
}
