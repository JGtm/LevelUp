package ascension

import (
	"math"
	"sort"
	"time"

	"levelup/go-api/internal/analysis/temporal"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/progression/milestones"
	"levelup/go-api/internal/progression/records"
	"levelup/go-api/internal/progression/streaks"
)

const (
	// journeyLowessAlpha : lissage de la note, celui de la tendance du profil.
	journeyLowessAlpha = 0.3
	// journeyMinTrendDays : sous ce nombre de jours notés, le lissage n'est pas fiable et rien n'est servi.
	journeyMinTrendDays = 3
	// journeyNextMilestonesCount : nombre de jalons proches servis.
	journeyNextMilestonesCount = 3
)

// journeyActivityDays rend, par jour UTC, le nombre de matchs distincts joués, du plus ancien au plus récent ;
// un jour sans match est omis. Un match listé deux fois (lignes de participant dupliquées) compte une fois.
func journeyActivityDays(matches []port.ProfileMatchTime) []domain.ActivityDay {
	perDay := map[string]map[string]struct{}{}
	for _, m := range matches {
		day := m.At.UTC().Format(weekDayLayout)
		if perDay[day] == nil {
			perDay[day] = map[string]struct{}{}
		}
		perDay[day][m.MatchID] = struct{}{}
	}
	days := make([]domain.ActivityDay, 0, len(perDay))
	for day, set := range perDay {
		days = append(days, domain.ActivityDay{Date: day, Count: len(set)})
	}
	sort.Slice(days, func(i, j int) bool { return days[i].Date < days[j].Date })
	return days
}

// journeyRatingYear rend la note LUSR lissée, une valeur par jour noté (la dernière du jour), du plus ancien
// au plus récent. Comme la tendance du profil, elle ne sert que le lissé, jamais la note brute ; sous
// `journeyMinTrendDays` jours notés elle est vide.
func journeyRatingYear(points []port.ProfileLUSRPoint) []domain.AscensionJourneyPoint {
	if len(points) == 0 {
		return []domain.AscensionJourneyPoint{}
	}
	sorted := append([]port.ProfileLUSRPoint(nil), points...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].At.Before(sorted[j].At) })

	var days []string
	var values []float64
	for _, p := range sorted {
		day := p.At.UTC().Format(weekDayLayout)
		if n := len(days); n > 0 && days[n-1] == day {
			values[n-1] = p.Value
			continue
		}
		days = append(days, day)
		values = append(values, p.Value)
	}
	if len(days) < journeyMinTrendDays {
		return []domain.AscensionJourneyPoint{}
	}
	smoothed := temporal.LowessSmooth(values, journeyLowessAlpha)
	out := make([]domain.AscensionJourneyPoint, 0, len(days))
	for i, d := range days {
		if i >= len(smoothed) || math.IsNaN(smoothed[i]) {
			continue
		}
		out = append(out, domain.AscensionJourneyPoint{Date: d, Value: smoothed[i]})
	}
	return out
}

// journeyRecords rend, pour chaque métrique suivie qui a une valeur, le meilleur des 90 derniers jours et le
// record de carrière, dans l'ordre des métriques suivies.
func journeyRecords(bests []records.PersonalRecord, loc i18n.Locale) []domain.AscensionJourneyRecord {
	recent := map[string]float64{}
	career := map[string]float64{}
	for _, pb := range bests {
		switch pb.Period {
		case records.RecordPeriod90d:
			recent[pb.Metric] = pb.Value
		case records.RecordPeriodAllTime:
			career[pb.Metric] = pb.Value
		}
	}
	out := make([]domain.AscensionJourneyRecord, 0, len(recent))
	for _, m := range records.DefaultTrackedMetrics() {
		key := string(m)
		r, hasRecent := recent[key]
		c, hasCareer := career[key]
		if !hasRecent && !hasCareer {
			continue
		}
		rec := domain.AscensionJourneyRecord{Metric: key, Label: journeyMetricLabel(key, loc)}
		if hasRecent {
			rec.RecentBest = &r
		}
		if hasCareer {
			rec.CareerBest = &c
		}
		out = append(out, rec)
	}
	return out
}

// journeyCalendarStreakType : la série qui se trace sous le calendrier, une case par jour joué.
const journeyCalendarStreakType = streaks.StreakTypeDailyPlay

// journeyCalendarStreaks rend les séries de jours joués qui touchent la fenêtre du calendrier : du premier au
// dernier jour compté. Une série rompue s'arrête au dernier jour compté, pas au jour de la rupture.
func journeyCalendarStreaks(list []streaks.Streak, windowStart, now time.Time) []domain.AscensionJourneyStreak {
	out := make([]domain.AscensionJourneyStreak, 0, len(list))
	for _, s := range list {
		if s.Type != journeyCalendarStreakType || s.StartedAt.IsZero() {
			continue
		}
		end := now
		switch {
		case s.LastIncrementAt != nil:
			end = *s.LastIncrementAt
		case s.BrokenAt != nil:
			end = *s.BrokenAt
		}
		if end.Before(windowStart) {
			continue
		}
		item := domain.AscensionJourneyStreak{
			From:   s.StartedAt.UTC().Format(weekDayLayout),
			To:     end.UTC().Format(weekDayLayout),
			Status: string(s.Status),
		}
		if s.Status == streaks.StreakStatusBroken && s.BrokenAt != nil {
			day := s.BrokenAt.UTC().Format(weekDayLayout)
			item.BrokenAt = &day
		}
		out = append(out, item)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].From < out[j].From })
	return out
}

// journeyNextMilestones rend les jalons non obtenus les plus proches de leur seuil en proportion (valeur
// actuelle sur seuil), au plus `journeyNextMilestones`. Un jalon dont la métrique n'a pas de valeur connue
// n'est pas proposé : sa proximité serait inventée.
func journeyNextMilestones(list []port.MilestoneStatus, values map[string]float64, loc i18n.Locale) []domain.AscensionJourneyMilestone {
	type candidate struct {
		entry milestones.CatalogEntry
		value float64
		ratio float64
	}
	var cands []candidate
	for _, m := range list {
		if m.Earned || m.Entry.Threshold <= 0 {
			continue
		}
		v, ok := values[m.Entry.Metric]
		if !ok {
			continue
		}
		cands = append(cands, candidate{entry: m.Entry, value: v, ratio: v / m.Entry.Threshold})
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].ratio != cands[j].ratio {
			return cands[i].ratio > cands[j].ratio
		}
		return cands[i].entry.ID < cands[j].entry.ID
	})
	if len(cands) > journeyNextMilestonesCount {
		cands = cands[:journeyNextMilestonesCount]
	}
	out := make([]domain.AscensionJourneyMilestone, 0, len(cands))
	for _, c := range cands {
		out = append(out, domain.AscensionJourneyMilestone{
			Label:     journeyMilestoneLabel(c.entry, loc),
			Value:     c.value,
			Threshold: c.entry.Threshold,
		})
	}
	return out
}
