package ascension

import (
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/prestige"
)

// journeyWeeks est le nombre de semaines de points servies, la semaine en cours comprise.
const journeyWeeks = 12

// weekDayLayout : format d'un jour UTC servi au front.
const weekDayLayout = "2006-01-02"

// journeyWeekStart rend le lundi 00:00 UTC de la semaine de `t`.
func journeyWeekStart(t time.Time) time.Time {
	t = t.UTC()
	offset := (int(t.Weekday()) + 6) % 7 // lundi = 0
	d := t.AddDate(0, 0, -offset)
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
}

// journeyWindowStart rend le premier lundi de la fenêtre de points : `journeyWeeks` semaines, dont la courante.
func journeyWindowStart(now time.Time) time.Time {
	return journeyWeekStart(now).AddDate(0, 0, -7*(journeyWeeks-1))
}

// journeyWeeklyPoints répartit les événements de points par semaine et par source ; la réussite d'un objectif
// d'escouade se range avec les objectifs. Les semaines sans événement valent zéro. Les points d'une source qui n'est ni un objectif, ni un arc, ni un bonus de série
// (match, médaille) sont comptés à part : ils ne se rangent dans aucune des trois colonnes du contrat.
func journeyWeeklyPoints(events []prestige.PrestigeEvent, now time.Time) []domain.AscensionJourneyWeek {
	start := journeyWindowStart(now)
	weeks := make([]domain.AscensionJourneyWeek, journeyWeeks)
	for i := range weeks {
		weeks[i].Week = start.AddDate(0, 0, 7*i).Format(weekDayLayout)
	}
	for _, ev := range events {
		at := ev.CreatedAt.UTC()
		if at.Before(start) || at.After(now) {
			continue
		}
		idx := int(journeyWeekStart(at).Sub(start) / (7 * 24 * time.Hour))
		if idx < 0 || idx >= journeyWeeks {
			continue
		}
		switch ev.SourceType {
		case prestige.SourceChallenge, prestige.SourceSquadChallenge:
			weeks[idx].Objectives += ev.PPAmount
		case prestige.SourceArc:
			weeks[idx].Arcs += ev.PPAmount
		case prestige.SourceStreak:
			weeks[idx].StreakBonus += ev.PPAmount
		default:
			weeks[idx].OtherSources += ev.PPAmount
		}
	}
	return weeks
}

// journeyPrestigeBlock assemble le bloc Prestige : niveau, points, seuil suivant, bonus de série, points par
// semaine et points des amis.
func journeyPrestigeBlock(
	state port.JourneyPrestigeState, friends []domain.AscensionJourneyFriend, bonus float64, now time.Time,
) *domain.AscensionJourneyPrestige {
	out := &domain.AscensionJourneyPrestige{
		Level:     state.Level.Index,
		LevelName: state.Level.Name,
		Points:    state.Points,
		Bonus:     bonus,
		Weekly:    journeyWeeklyPoints(state.Events, now),
		Friends:   friends,
		Levels:    journeyLevels(state.Levels),
	}
	if out.Friends == nil {
		out.Friends = []domain.AscensionJourneyFriend{}
	}
	if state.Level.NextThresholdPP > 0 {
		next := state.Level.NextThresholdPP
		out.NextThreshold = &next
	}
	return out
}

// journeyLevels projette les niveaux de la configuration ; toujours une liste, jamais nil.
func journeyLevels(levels []prestige.LevelThreshold) []domain.AscensionJourneyLevel {
	out := make([]domain.AscensionJourneyLevel, 0, len(levels))
	for _, l := range levels {
		out = append(out, domain.AscensionJourneyLevel{Label: l.Name, Threshold: l.Threshold})
	}
	return out
}
