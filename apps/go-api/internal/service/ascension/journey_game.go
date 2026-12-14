package ascension

import (
	"context"
	"log/slog"
	"sort"
	"strconv"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
)

// gameChallengesBlock remplit le bilan hebdomadaire des défis officiels du jeu et rend leurs événements. Sans
// source, ou si la lecture échoue, le bilan reste vide et aucun événement n'est rendu.
func (s *JourneyService) gameChallengesBlock(
	ctx context.Context, out *domain.AscensionJourney, playerSlug string, since, now time.Time, loc i18n.Locale,
) []domain.AscensionJourneyEvent {
	if s.d.GameChallenges == nil {
		return nil
	}
	list, err := s.d.GameChallenges.FinishedGameChallenges(ctx, playerSlug, since)
	if err != nil {
		slog.WarnContext(ctx, "ascension journey: game challenges unavailable", "player", playerSlug, "err", err)
		return nil
	}
	out.GameChallenges = journeyGameWeeks(list, now)
	return journeyGameChallengeEvents(list, loc)
}

// journeyGameChallengeEvents range un événement par défi terminé : l'identifiant est le chemin du défi, le
// libellé son titre, le détail l'XP gagnée.
func journeyGameChallengeEvents(list []port.JourneyGameChallenge, loc i18n.Locale) []domain.AscensionJourneyEvent {
	out := make([]domain.AscensionJourneyEvent, 0, len(list))
	for _, c := range list {
		if c.FinishedAt.IsZero() {
			continue
		}
		label := journeyGameTitle(c, loc)
		if label == "" {
			label = c.Path
		}
		out = append(out, domain.AscensionJourneyEvent{
			ID:     c.Path,
			Kind:   domain.JourneyKindGameChallenge,
			Date:   c.FinishedAt.UTC(),
			Label:  label,
			Detail: i18n.Msg(loc, "ascension.journey.game_challenge.xp", i18n.Params{"xp": strconv.Itoa(c.XP)}),
		})
	}
	return out
}

// journeyGameTitle choisit le titre dans la langue demandée, puis dans la langue par défaut, puis dans
// n'importe quelle capture (la plus petite clé, pour un choix stable).
func journeyGameTitle(c port.JourneyGameChallenge, loc i18n.Locale) string {
	for _, key := range []string{string(loc), string(i18n.Default)} {
		if t := c.Titles[key]; t != "" {
			return t
		}
	}
	keys := make([]string, 0, len(c.Titles))
	for k, t := range c.Titles {
		if t != "" {
			keys = append(keys, k)
		}
	}
	if len(keys) == 0 {
		return ""
	}
	sort.Strings(keys)
	return c.Titles[keys[0]]
}

// journeyGameWeeks compte les défis terminés et l'XP par semaine sur les douze dernières semaines, semaines
// vides comprises.
func journeyGameWeeks(list []port.JourneyGameChallenge, now time.Time) []domain.AscensionJourneyGameWeek {
	start := journeyWindowStart(now)
	weeks := make([]domain.AscensionJourneyGameWeek, journeyWeeks)
	for i := range weeks {
		weeks[i].Week = start.AddDate(0, 0, 7*i).Format(weekDayLayout)
	}
	for _, c := range list {
		at := c.FinishedAt.UTC()
		if at.Before(start) || at.After(now) {
			continue
		}
		idx := int(journeyWeekStart(at).Sub(start) / (7 * 24 * time.Hour))
		if idx < 0 || idx >= journeyWeeks {
			continue
		}
		weeks[idx].Completed++
		weeks[idx].XP += c.XP
	}
	return weeks
}
