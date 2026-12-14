package wire

// ascension_journey_levels.go — sources du parcours lues dans les notifications du joueur (niveaux de prestige
// gagnés) et conversion de la cible d'un objectif vers l'unité d'affichage de sa métrique. Lecture seule.

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/notifications"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/prestige"
)

// journeyNotificationsSince lit, du plus récent au plus ancien, les notifications d'une catégorie créées
// depuis `since` ; la lecture est bornée à journeyTierMaxPages pages.
func journeyNotificationsSince(
	ctx context.Context, repo *duckdb.NotificationsRepo, cat notifications.Category, since time.Time,
) ([]notifications.Notification, error) {
	var out []notifications.Notification
	var before int64
	for page := 0; page < journeyTierMaxPages; page++ {
		res, err := repo.List(ctx, notifications.ListFilter{Category: cat, Limit: journeyTierPageSize, BeforeID: before})
		if err != nil {
			return nil, err
		}
		for _, n := range res.Items {
			if n.CreatedAt.Before(since) {
				return out, nil
			}
			out = append(out, n)
		}
		if res.NextCursor == nil {
			break
		}
		before = *res.NextCursor
	}
	return out, nil
}

// journeyLevels lit les niveaux de prestige gagnés dans les notifications de montée du joueur : c'est la seule
// trace persistée d'un niveau gagné (les événements de points ne gardent pas la date où un seuil est franchi).
// Un niveau gagné avant l'existence de ces notifications n'a donc pas de ligne.
type journeyLevels struct {
	resolve PlayerResolver
	tuning  prestige.Tuning
}

func (j journeyLevels) LevelGains(ctx context.Context, playerSlug string, since time.Time) ([]port.JourneyLevelGain, error) {
	pdb, err := j.resolve(ctx, playerSlug)
	if err != nil {
		return nil, fmt.Errorf("journey levels: resolve %q: %w", playerSlug, err)
	}
	items, err := journeyNotificationsSince(ctx, duckdb.NewNotificationsRepo(pdb), notifications.CategoryPrestigeLevelGained, since)
	if err != nil {
		return nil, err
	}
	loc := i18n.FromContext(ctx)
	out := make([]port.JourneyLevelGain, 0, len(items))
	for _, n := range items {
		var p struct {
			Level *int `json:"level"`
		}
		if len(n.Params) == 0 || json.Unmarshal(n.Params, &p) != nil || p.Level == nil {
			slog.WarnContext(ctx, "journey levels: prestige_level_gained notification unreadable", "notification_id", n.ID)
			continue
		}
		out = append(out, port.JourneyLevelGain{
			ID: strconv.Itoa(*p.Level), At: n.CreatedAt, Level: *p.Level, Name: prestige.LevelName(j.tuning, *p.Level, loc),
		})
	}
	return out, nil
}
