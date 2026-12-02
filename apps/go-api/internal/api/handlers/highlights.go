// Package handlers — HighlightsHandler : les temps forts des matchs.
//
//	GET  /players/{player_slug}/matches/{match_id}/highlights   les temps forts d'un match : le joueur et ses amis
//	POST /players/{player_slug}/pages/highlights/query          les temps forts d'un périmètre de matchs (Médias)
//
// Le corps de la POST est lu en brut (`RawBody`, décodé par `decodeRawBody`), comme celui de l'Explorer : un corps typé
// par Huma refusait en 422 l'objet de filtres que le web envoie. Le schéma publié est dans le fragment OpenAPI manuel.
// La POST est une LECTURE (périmètre = liste de filtres, qui ne tient pas dans une query string), exemptée de la
// garde d'écriture par le préfixe `/pages/`. Les deux routes se montent sous la capacité de titre `highlights` et,
// pour la route d'un match, sous la garde de participation au match.
package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// HighlightsHandler sert les temps forts d'un match et ceux d'un périmètre.
type HighlightsHandler struct {
	newMatchSvc ServiceFactory[port.MatchHighlightsService]
	newScopeSvc ServiceFactory[port.HighlightsScopeService]
}

// NewHighlightsHandler construit le handler avec les factories des deux services (liées au joueur du chemin).
func NewHighlightsHandler(
	newMatchSvc ServiceFactory[port.MatchHighlightsService],
	newScopeSvc ServiceFactory[port.HighlightsScopeService],
) *HighlightsHandler {
	return &HighlightsHandler{newMatchSvc: newMatchSvc, newScopeSvc: newScopeSvc}
}

// MountMatch enregistre la route d'un match. L'appelant la monte sous la garde de participation au match.
func (h *HighlightsHandler) MountMatch(r chi.Router, opts ...humacore.MountOption) {
	api := humacore.NewAPI(r, opts...)
	huma.Get(api, "/matches/{match_id}/highlights", h.handleGetMatchHighlights,
		humacore.Op("getMatchHighlights", "Highlights of a match, the player and their friends", "match-view"))
}

// MountScope enregistre la route d'un périmètre de matchs.
func (h *HighlightsHandler) MountScope(r chi.Router, opts ...humacore.MountOption) {
	api := humacore.NewAPI(r, opts...)
	huma.Post(api, "/pages/highlights/query", h.handleQueryScope,
		humacore.Op("queryHighlights", "Highlights of the matches in a scope (paginated list)", "highlights"))
}

type matchHighlightsInput struct {
	PlayerSlug string `path:"player_slug"`
	MatchID    string `path:"match_id"`
}

type matchHighlightsOutput struct{ Body domain.MatchHighlightsPage }

// handleGetMatchHighlights rend les temps forts du match : 404 `highlights_not_available` quand le match n'a pas
// de fichier de temps forts (rejeu pas généré ou calcul pas passé), 200 avec une liste vide quand le fichier
// existe sans moment.
func (h *HighlightsHandler) handleGetMatchHighlights(ctx context.Context, in *matchHighlightsInput) (*matchHighlightsOutput, error) {
	svc, err := h.newMatchSvc(ctx, in.PlayerSlug)
	if err != nil {
		return nil, humacore.NewErrorFrom(ctx, http.StatusNotFound, "player_not_found", err)
	}
	matchID := strings.TrimSpace(in.MatchID)
	if matchID == "" {
		return nil, humacore.NewError(http.StatusBadRequest, "missing_match_id", "match_id est requis")
	}
	page, err := svc.GetMatchHighlights(ctx, matchID)
	if errors.Is(err, port.ErrHighlightsNotAvailable) {
		return nil, humacore.NewError(http.StatusNotFound, "highlights_not_available", "aucun temps fort pour ce match")
	}
	if err != nil {
		if mapped, ok := MapCapabilityError(ctx, err, "match.highlights"); ok {
			return nil, mapped
		}
		return nil, humacore.NewErrorFrom(ctx, http.StatusInternalServerError, "match_highlights_error", err)
	}
	return &matchHighlightsOutput{Body: page}, nil
}

type highlightsScopeInput struct {
	PlayerSlug string `path:"player_slug"`
	RawBody    []byte
}

type highlightsScopeOutput struct {
	Body domain.HighlightsScopeResponse
}

// handleQueryScope rend une page des temps forts du périmètre. Un périmètre vide rend une page vide.
func (h *HighlightsHandler) handleQueryScope(ctx context.Context, in *highlightsScopeInput) (*highlightsScopeOutput, error) {
	svc, err := h.newScopeSvc(ctx, in.PlayerSlug)
	if err != nil {
		return nil, humacore.NewErrorFrom(ctx, http.StatusNotFound, "player_not_found", err)
	}
	req, err := decodeRawBody[domain.HighlightsScopeQuery](ctx, in.RawBody)
	if err != nil {
		return nil, err
	}
	if err := req.Validate(); err != nil {
		return nil, humacore.NewErrorFrom(ctx, http.StatusBadRequest, "invalid_request", err)
	}
	page, err := svc.QueryScope(ctx, req)
	if err != nil {
		if mapped, ok := MapCapabilityError(ctx, err, "highlights.scope"); ok {
			return nil, mapped
		}
		return nil, humacore.NewErrorFrom(ctx, http.StatusInternalServerError, "highlights_scope_error", err)
	}
	items := make([]domain.HighlightsScopeRow, len(page.Records))
	for i, rec := range page.Records {
		items[i] = domain.HighlightsScopeRow{Match: BuildExplorerRowFromMatchHistory(rec.Match), Moment: rec.Moment}
	}
	return &highlightsScopeOutput{Body: domain.HighlightsScopeResponse{
		Summary:             page.Summary,
		Table:               domain.HighlightsScopeTable{Items: items, Pagination: page.Pagination},
		AvailableSortFields: domain.HighlightsSortFields,
	}}, nil
}
