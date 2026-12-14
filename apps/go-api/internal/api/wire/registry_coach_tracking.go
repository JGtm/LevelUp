// Package api — registry_coach_tracking.go : suivi des propositions du coach pour l'administration
// (port.CoachTrackingReader). Lecture seule, best-effort par joueur : une base illisible est journalisée et
// ignorée, jamais un échec global. Le comptage d'un joueur est duckdb.CollectCoachTracking, le même que
// celui de l'outil prestige-tuning-analyze ; ici on fusionne et on résout les libellés dans la langue de la
// requête.
package wire

import (
	"context"
	"fmt"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/port"
)

var _ port.CoachTrackingReader = (*ServiceRegistry)(nil)

// CoachTracking calcule le suivi des propositions du coach de tous les joueurs suivis d'un titre.
func (r *ServiceRegistry) CoachTracking(ctx context.Context, titleSlug, period string) (domain.CoachTracking, error) {
	days, ok := domain.CoachTrackingDays(period)
	if !ok {
		return domain.CoachTracking{}, fmt.Errorf("période inconnue %q", period)
	}
	since := domain.CoachTrackingSince(time.Now(), days)
	players, err := r.cfg.LoadPlayers(titleSlug)
	if err != nil {
		return domain.CoachTracking{}, err
	}
	parts := make([]domain.CoachTrackingCounts, 0, len(players))
	for _, p := range players {
		handles, errMsg := r.resolveMonitoringDBs(ctx, titleSlug, p.Gamertag, p.XUID)
		if errMsg != "" {
			monitoringLog.WarnContext(ctx, "admin_monitoring: suivi du coach, joueur ignoré",
				"gamertag", p.Gamertag, "title", titleSlug, "reason", errMsg)
			continue
		}
		counts, err := duckdb.CollectCoachTracking(ctx, handles.Player, titleSlug, since)
		handles.Release()
		if err != nil {
			monitoringLog.WarnContext(ctx, "admin_monitoring: suivi du coach, comptage échoué",
				"gamertag", p.Gamertag, "title", titleSlug, "err", err)
			continue
		}
		parts = append(parts, counts)
	}
	merged := domain.MergeCoachTracking(parts...)
	loc := i18n.FromContext(ctx)
	rows := merged.Rows()
	for i := range rows {
		rows[i].Label = coachTrackingLabel(loc, rows[i])
	}
	return domain.CoachTracking{
		TitleSlug: titleSlug, Period: period, Since: since.Format(time.RFC3339),
		PlayersScanned: len(parts), Funnel: merged.Funnel, ByMeasure: rows, ReachFilter: merged.ReachFilter,
	}, nil
}

// coachTrackingLabel résout le libellé d'une ligne : la mesure du profil, ou le signal d'origine.
func coachTrackingLabel(loc i18n.Locale, s domain.CoachMeasureStat) string {
	if s.Kind == domain.CoachTrackingKindMeasure {
		return i18n.Msg(loc, "ascension.measure."+s.Key, nil)
	}
	return i18n.Msg(loc, "coach.tracking.signal."+s.Key, nil)
}
