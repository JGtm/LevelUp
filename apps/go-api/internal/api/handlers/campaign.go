// Package handlers — campaign.go : endpoints HTTP de la campagne d'amélioration (le cap).
//
// Routes (sous /api/v1/players/{player_slug}/) :
//
//	POST   /campaigns                  → StartCampaign
//	POST   /campaigns/{id}/pause       → PauseCampaign
//	POST   /campaigns/{id}/resume      → ResumeCampaign
//	POST   /campaigns/{id}/close       → CloseCampaign
//
// MIGRÉ vers Huma (Phase 3b) : Mount crée humacore.NewAPI(r) sur le sous-routeur
// (hérite ownership/title + lit {player_slug} parent) et enregistre via huma.*.
// Logique métier inchangée (campaign.Service), seul le wrapping HTTP change.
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
	"levelup/go-api/internal/campaign"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/port"
)

// CampaignHandler regroupe les endpoints campagne.
type CampaignHandler struct {
	svc       port.CampaignService
	titleSlug string
}

// NewCampaignHandler construit le handler.
func NewCampaignHandler(svc port.CampaignService, titleSlug string) *CampaignHandler {
	if titleSlug == "" {
		titleSlug = title.DefaultSlug
	}
	return &CampaignHandler{svc: svc, titleSlug: titleSlug}
}

// Mount enregistre les routes via Huma sur le sous-routeur chi (préfixe
// /players/{player_slug} + middleware ownership/title hérités).
func (h *CampaignHandler) Mount(r chi.Router, opts ...humacore.MountOption) {
	api := humacore.NewAPI(r, opts...)
	huma.Post(api, "/campaigns", h.handleStart, humacore.Op("startCampaign", "Démarrer une campagne d'amélioration (cap) sur une dimension du profil (snapshot des 100 derniers matchs)", "progression"),
		humacore.DefaultStatus(http.StatusCreated))
	huma.Post(api, "/campaigns/{id}/pause", h.handlePause, humacore.Op("pauseCampaign", "Mettre une campagne active en pause", "progression"))
	huma.Post(api, "/campaigns/{id}/resume", h.handleResume, humacore.Op("resumeCampaign", "Reprendre une campagne en pause", "progression"))
	huma.Post(api, "/campaigns/{id}/close", h.handleClose, humacore.Op("closeCampaign", "Clôturer une campagne (status=completed)", "progression"))
}

// ─── Inputs/Outputs Huma ─────────────────────────────────────────────────────

// campaignPlayerInput : path param parent {player_slug} (active).
type campaignPlayerInput struct {
	PlayerSlug string `path:"player_slug"`
}

// campaignIDInput : {player_slug} + {id} (id passé tel quel au service).
type campaignIDInput struct {
	PlayerSlug string `path:"player_slug"`
	ID         string `path:"id"`
}

// startCampaignInput : {player_slug} + body de création.
type startCampaignInput struct {
	PlayerSlug string `path:"player_slug"`
	Body       startCampaignRequest
}

type startCampaignRequest struct {
	Axis          string `json:"axis" doc:"Key of a profile dimension: shooting, survival, duels, teamplay, objective or resources."`
	PlaylistGroup string `json:"playlist_group,omitempty" doc:"Matches the cap is measured on: all (default), ranked or social."`
}

// campaignCreatedOutput : 201 Created avec la campagne créée (le 201 est posé par
// humacore.DefaultStatus au montage — source unique, runtime ET document).
type campaignCreatedOutput struct {
	Body campaign.ImprovementCampaign
}

// campaignNoContent : réponse 204 sans corps (transitions pause/resume/close/abandon).
type campaignNoContent struct {
	Status int
}

// ─── Endpoints ─────────────────────────────────────────────────────────────

// handleStart : POST /campaigns → crée une nouvelle campagne sur axe ciblé (201).
// NB contrat (Phase 3b) : un corps JSON malformé/invalide est désormais rejeté par
// la validation Huma en 422 validation_error (au lieu de l'ancien 400 invalid_body) —
// seul écart délibéré de la migration, sans incidence pour un client bien formé.
func (h *CampaignHandler) handleStart(ctx context.Context, in *startCampaignInput) (*campaignCreatedOutput, error) {
	c, err := h.svc.Start(ctx, in.PlayerSlug, campaign.StartParams{
		TitleSlug:     requestTitleSlug(ctx, h.titleSlug),
		Axis:          in.Body.Axis,
		PlaylistGroup: in.Body.PlaylistGroup,
	}, time.Now().UTC())
	if err != nil {
		switch {
		case isPlayerNotFound(err):
			return nil, progressionHTTPError(ctx, err)
		case errors.Is(err, campaign.ErrInvalidAxis):
			return nil, humacore.NewErrorFrom(ctx, http.StatusBadRequest, "invalid_axis", err)
		case errors.Is(err, campaign.ErrInvalidScope):
			return nil, humacore.NewErrorFrom(ctx, http.StatusBadRequest, "invalid_playlist_group", err)
		case errors.Is(err, campaign.ErrNoMeasure):
			return nil, humacore.NewErrorFrom(ctx, http.StatusConflict, "dimension_without_measure", err)
		case isDBBusy(err):
			return nil, errDBBusy()
		default:
			slog.WarnContext(ctx, "campaign: start", "err", err)
			return nil, humacore.NewErrorFrom(ctx, http.StatusInternalServerError, "start_campaign_error", err)
		}
	}
	return &campaignCreatedOutput{Body: c}, nil
}

// handlePause : POST /campaigns/{id}/pause → 204.
func (h *CampaignHandler) handlePause(ctx context.Context, in *campaignIDInput) (*campaignNoContent, error) {
	return h.runTransition(ctx, in, func(slug, id string) error {
		return h.svc.Pause(ctx, slug, id)
	})
}

// handleResume : POST /campaigns/{id}/resume → 204.
func (h *CampaignHandler) handleResume(ctx context.Context, in *campaignIDInput) (*campaignNoContent, error) {
	return h.runTransition(ctx, in, func(slug, id string) error {
		return h.svc.Resume(ctx, slug, id)
	})
}

// handleClose : POST /campaigns/{id}/close → 204.
func (h *CampaignHandler) handleClose(ctx context.Context, in *campaignIDInput) (*campaignNoContent, error) {
	now := time.Now().UTC()
	return h.runTransition(ctx, in, func(slug, id string) error {
		return h.svc.Close(ctx, slug, id, now)
	})
}

// ─── Helpers ───────────────────────────────────────────────────────────────

// isPlayerNotFound : le service n'a pas résolu le joueur (404 player_not_found, contrat préservé).
func isPlayerNotFound(err error) bool {
	var pe *port.ProgressionError
	return errors.As(err, &pe) && pe.Kind == port.ProgErrPlayerNotFound
}

// runTransition factorise les 4 transitions d'état (pause/resume/close),
// chacune renvoyant 204 No Content en succès. Contrat d'erreur identique à
// l'ancien handler chi (404 campaign_not_found, 409 invalid_status_transition).
func (h *CampaignHandler) runTransition(ctx context.Context, in *campaignIDInput, fn func(playerSlug, id string) error) (*campaignNoContent, error) {
	if err := fn(in.PlayerSlug, in.ID); err != nil {
		switch {
		case isPlayerNotFound(err):
			return nil, progressionHTTPError(ctx, err)
		case errors.Is(err, campaign.ErrNotFound):
			return nil, humacore.NewErrorFrom(ctx, http.StatusNotFound, "campaign_not_found", err)
		case errors.Is(err, campaign.ErrInvalidStatus):
			return nil, humacore.NewErrorFrom(ctx, http.StatusConflict, "invalid_status_transition", err)
		case isDBBusy(err):
			return nil, errDBBusy()
		default:
			slog.WarnContext(ctx, "campaign: transition", "err", err)
			return nil, humacore.NewErrorFrom(ctx, http.StatusInternalServerError, "campaign_transition_error", err)
		}
	}
	return &campaignNoContent{Status: http.StatusNoContent}, nil
}
