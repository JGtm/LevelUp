// Package handlers — match_exclusion.go : gestion des matchs non pertinents.
//
// Endpoint :
//
//	PATCH /api/v1/players/{player_slug}/matches/{match_id}/exclusion
//	GET   /api/v1/players/{player_slug}/score-recompute
//
// MIGRÉ vers Huma (Phase 3b) : Mount crée humacore.NewAPI(r) sur le sous-routeur
// (préfixe /players/{player_slug} + middleware ownership/title hérités, lit
// {player_slug} parent) et enregistre le PATCH via huma.Patch. Logique métier
// inchangée (MatchExclusionService), seul le wrapping HTTP change.
//
// NOTE : GET /match-exclusions a été supprimé en revue 2026-04-29 P0.2 Q6
// (orphelin côté front). À réintroduire si une vue admin de listing devient
// nécessaire.
package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// MatchExclusionHandler gère les endpoints d'exclusion de matchs.
type MatchExclusionHandler struct {
	newSvc ServiceFactory[port.MatchExclusionService]
}

// NewMatchExclusionHandler crée un MatchExclusionHandler.
func NewMatchExclusionHandler(newSvc ServiceFactory[port.MatchExclusionService]) *MatchExclusionHandler {
	return &MatchExclusionHandler{newSvc: newSvc}
}

// Mount enregistre les routes via Huma sur le sous-routeur chi (préfixe
// /players/{player_slug} + middleware ownership/title hérités).
func (h *MatchExclusionHandler) Mount(r chi.Router, opts ...humacore.MountOption) {
	api := humacore.NewAPI(r, opts...)
	huma.Patch(api, "/matches/{match_id}/exclusion", h.SetExclusion, humacore.Op("setMatchExclusion", "Marquer ou démarquer un match comme non pertinent", "match-exclusion"))
	huma.Get(api, "/score-recompute", h.GetScoreRecompute, humacore.Op("getScoreRecompute", "Dire si les notes du joueur sont en cours de recalcul", "match-exclusion"))
}

// ─── Inputs/Outputs Huma ─────────────────────────────────────────────────────

// matchExclusionInput : {player_slug} parent + {match_id} + body {excluded}.
type matchExclusionInput struct {
	PlayerSlug string `path:"player_slug"`
	MatchID    string `path:"match_id"`
	Body       domain.SetMatchExclusionRequest
}

// matchExclusionNoContent : réponse 204 sans corps.
type matchExclusionNoContent struct {
	Status int
}

// scoreRecomputeInput : {player_slug} parent.
type scoreRecomputeInput struct {
	PlayerSlug string `path:"player_slug"`
}

// scoreRecomputeOutput : état du recalcul des notes.
type scoreRecomputeOutput struct {
	Body domain.ScoreRecomputeStatus
}

// ─── Endpoint ────────────────────────────────────────────────────────────────

// SetExclusion marque ou démarque un match comme non pertinent.
// PATCH /api/v1/players/{player_slug}/matches/{match_id}/exclusion
// Body: {"excluded": true}
// Réponse: 204 No Content, dès l'état enregistré ; les notes se recalculent en tâche de fond
// (GetScoreRecompute).
func (h *MatchExclusionHandler) SetExclusion(ctx context.Context, in *matchExclusionInput) (*matchExclusionNoContent, error) {
	svc, err := h.resolve(ctx, in.PlayerSlug)
	if err != nil {
		return nil, err
	}

	if err := svc.SetExclusion(ctx, in.MatchID, in.Body.Excluded); err != nil {
		switch {
		case errors.Is(err, domain.ErrMatchNotFound):
			return nil, humacore.NewError(http.StatusNotFound, "match_not_found",
				"Match introuvable dans le registre")
		case errors.Is(err, domain.ErrRankedMatchNotExcludable):
			return nil, humacore.NewError(http.StatusUnprocessableEntity, "ranked_not_excludable",
				"Les matchs classés ne peuvent pas être exclus")
		case isDBBusy(err):
			// Verrou d'écriture du joueur ou bascule de la base partagée pendant une
			// synchronisation : l'exclusion est idempotente, le client réessaie.
			return nil, errDBBusy()
		}
		slog.WarnContext(ctx, "match exclusion: db error",
			"match_id", in.MatchID,
			"err", err,
		)
		return nil, humacore.NewErrorFrom(ctx, http.StatusInternalServerError, "exclusion_error", err)
	}

	slog.InfoContext(ctx, "match exclusion updated",
		"player_slug", in.PlayerSlug,
		"match_id", in.MatchID,
		"excluded", in.Body.Excluded,
	)
	return &matchExclusionNoContent{Status: http.StatusNoContent}, nil
}

// GetScoreRecompute dit si les notes du joueur sont en cours de recalcul : la page qui vient
// d'exclure un match relit ses données à la fin.
// GET /api/v1/players/{player_slug}/score-recompute
func (h *MatchExclusionHandler) GetScoreRecompute(ctx context.Context, in *scoreRecomputeInput) (*scoreRecomputeOutput, error) {
	svc, err := h.resolve(ctx, in.PlayerSlug)
	if err != nil {
		return nil, err
	}
	return &scoreRecomputeOutput{Body: domain.ScoreRecomputeStatus{Running: svc.ScoresRecomputing()}}, nil
}

// resolve résout le slug courant en MatchExclusionService ou renvoie une erreur
// Huma 404 (contrat préservé : {code:player_not_found}).
func (h *MatchExclusionHandler) resolve(ctx context.Context, slug string) (port.MatchExclusionService, error) {
	svc, err := h.newSvc(ctx, slug)
	if err != nil {
		return nil, humacore.NewErrorFrom(ctx, http.StatusNotFound, "player_not_found", err)
	}
	return svc, nil
}
