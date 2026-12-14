// Package handlers — ascension_journey.go : endpoint HTTP du parcours Ascension.
//
// Route exposée (sous /api/v1/players/{player_slug}/) :
//   - GET /ascension/journey?kinds=&limit= : journal des événements, note sur 12 mois, records, calendrier,
//     séries, prochains jalons et bloc Prestige.
//
// Lecture seule : tout est assemblé à la demande par le service du parcours.
package handlers

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/port"
)

// AscensionJourneyHandler sert le parcours d'un joueur.
type AscensionJourneyHandler struct {
	svc       port.AscensionJourneyService
	titleSlug string
}

// NewAscensionJourneyHandler construit le handler.
func NewAscensionJourneyHandler(svc port.AscensionJourneyService, titleSlug string) *AscensionJourneyHandler {
	if titleSlug == "" {
		titleSlug = title.DefaultSlug
	}
	return &AscensionJourneyHandler{svc: svc, titleSlug: titleSlug}
}

// Mount enregistre la route sur le sous-routeur du joueur.
func (h *AscensionJourneyHandler) Mount(r chi.Router, opts ...humacore.MountOption) {
	api := humacore.NewAPI(r, opts...)
	huma.Get(api, "/ascension/journey", h.handleJourney,
		humacore.Op("getAscensionJourney", "Player journey: event log, 12-month rating, records, calendar, streaks, milestones, Prestige", "progression"))
}

// ascensionJourneyInput : {player_slug} parent, `kinds` (genres séparés par des virgules, tous si absent) et
// `limit` (nombre d'événements ; la valeur par défaut et le plafond sont ceux du service).
type ascensionJourneyInput struct {
	PlayerSlug string `path:"player_slug"`
	Kinds      string `query:"kinds" doc:"Comma-separated event kinds: objectif, arc, record, jalon, serie, palier, defi, niveau, cap. All kinds when absent."`
	Limit      int    `query:"limit" minimum:"0" maximum:"200" doc:"Maximum number of events (default 50, at most 200)."`
}

type ascensionJourneyOutput struct{ Body domain.AscensionJourney }

// handleJourney : GET /ascension/journey.
func (h *AscensionJourneyHandler) handleJourney(ctx context.Context, in *ascensionJourneyInput) (*ascensionJourneyOutput, error) {
	kinds, bad := parseJourneyKinds(in.Kinds)
	if bad != "" {
		return nil, humacore.NewError(http.StatusBadRequest, "invalid_kinds", "unknown event kind: "+bad)
	}
	out, err := h.svc.Journey(ctx, in.PlayerSlug, requestTitleSlug(ctx, h.titleSlug),
		port.AscensionJourneyQuery{Kinds: kinds, Limit: in.Limit}, time.Now().UTC())
	if err != nil {
		if isPlayerNotFound(err) {
			return nil, progressionHTTPError(ctx, err)
		}
		slog.WarnContext(ctx, "ascension journey: build", "player", in.PlayerSlug, "err", err)
		return nil, humacore.NewErrorFrom(ctx, http.StatusInternalServerError, "ascension_journey_error", err)
	}
	return &ascensionJourneyOutput{Body: out}, nil
}

// parseJourneyKinds découpe la liste des genres demandés. Le premier genre inconnu est rendu pour que
// l'appelant le refuse ; une liste vide donne tous les genres.
func parseJourneyKinds(raw string) (kinds []string, unknown string) {
	if strings.TrimSpace(raw) == "" {
		return nil, ""
	}
	known := map[string]struct{}{}
	for _, k := range domain.AllJourneyKinds() {
		known[k] = struct{}{}
	}
	for _, part := range strings.Split(raw, ",") {
		k := strings.TrimSpace(part)
		if k == "" {
			continue
		}
		if _, ok := known[k]; !ok {
			return nil, k
		}
		kinds = append(kinds, k)
	}
	return kinds, ""
}
