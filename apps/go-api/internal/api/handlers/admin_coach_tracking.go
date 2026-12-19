// Package handlers — admin_coach_tracking.go : suivi des propositions du coach
// (GET /admin/monitoring/coach-tracking?title=&period=), lecture seule : entonnoir (proposées,
// acceptées, ignorées, expirées, abouties), découpage par mesure du profil et part des candidates
// écartées par la règle d'atteignabilité. Le calcul est celui de l'outil prestige-tuning-analyze.
package handlers

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// AdminCoachTrackingHandler sert le suivi des propositions du coach.
type AdminCoachTrackingHandler struct {
	reader port.CoachTrackingReader
}

// NewAdminCoachTrackingHandler construit le handler.
func NewAdminCoachTrackingHandler(reader port.CoachTrackingReader) *AdminCoachTrackingHandler {
	return &AdminCoachTrackingHandler{reader: reader}
}

// Mount enregistre la route Huma sur le sous-routeur /admin (RequireAuth + RequireAdmin hérités).
func (h *AdminCoachTrackingHandler) Mount(r chi.Router, opts ...humacore.MountOption) {
	api := humacore.NewAPI(r, opts...)
	huma.Get(api, "/monitoring/coach-tracking", h.handleGet, humacore.Op(
		"getAdminMonitoringCoachTracking",
		"Monitoring dashboard - coach proposal tracking over 30 days, 90 days or 12 months: funnel, breakdown by profile measure "+
			"and reachability filter (admin auth required)",
		"admin"))
}

type adminCoachTrackingInput struct {
	Title  string `query:"title"`
	Period string `query:"period" enum:"30d,90d,12m" default:"90d" doc:"Period: 30d, 90d (default) or 12m"`
}

type adminCoachTrackingOutput struct {
	Body domain.CoachTracking
}

// handleGet — GET /admin/monitoring/coach-tracking?title={slug}&period={30d|90d|12m}.
func (h *AdminCoachTrackingHandler) handleGet(ctx context.Context, in *adminCoachTrackingInput) (*adminCoachTrackingOutput, error) {
	titleSlug := titleOrDefaultSlug(in.Title)
	period := in.Period
	if period == "" {
		period = domain.CoachTrackingPeriod90d
	}
	resp, err := h.reader.CoachTracking(ctx, titleSlug, period)
	if err != nil {
		slog.ErrorContext(ctx, "admin_monitoring: coach tracking failed", "title", titleSlug, "period", period, "err", err)
		return nil, humacore.NewError(http.StatusInternalServerError, "coach_tracking_error",
			"Unable to compute the coach proposal tracking.")
	}
	return &adminCoachTrackingOutput{Body: resp}, nil
}
