package analysis

import (
	"math"
	"sort"
	"time"

	"levelup/go-api/internal/domain"
)

// ObjectiveKillsMatch est un match du périmètre vu par la série des éliminations d'objectif : son début,
// et ses éliminations quand elles sont mesurées (domain.ObjectiveMatchKills.Measured).
type ObjectiveKillsMatch struct {
	StartTime time.Time
	Kills     domain.ObjectiveMatchKills
}

// ObjectiveKillsPerPeriod regroupe les matchs du périmètre par période (la granularité de
// [PeriodOf] pour `totalDays`) et rend, par période, les éliminations liées à l'objectif ramenées au
// nombre de matchs à objectif de la période : la courbe ne suit pas le nombre de matchs joués, mais
// ce que le joueur fait à l'objectif quand il y joue. Une période sans match mesuré garde son point, sans
// moyenne (la courbe s'interrompt). Points triés par début de période. Rend nil quand aucun match n'est
// mesuré : il n'y a pas de série à tracer.
func ObjectiveKillsPerPeriod(matches []ObjectiveKillsMatch, totalDays int) *domain.ObjectiveKillsSeries {
	byKey := map[string]*domain.ObjectiveKillsPeriodPoint{}
	granularity := ""
	anyMeasured := false
	for _, m := range matches {
		b := PeriodOf(m.StartTime, totalDays)
		granularity = b.Granularity
		p, ok := byKey[b.Key]
		if !ok {
			p = &domain.ObjectiveKillsPeriodPoint{StartDate: b.Start.Format("2006-01-02")}
			byKey[b.Key] = p
		}
		p.Matches++
		if m.Kills.Measured {
			anyMeasured = true
			p.MeasuredMatches++
			p.Kills += m.Kills.Kills
		}
	}
	if !anyMeasured {
		return nil
	}
	points := make([]domain.ObjectiveKillsPeriodPoint, 0, len(byKey))
	for _, p := range byKey {
		if p.MeasuredMatches > 0 {
			v := math.Round(float64(p.Kills)/float64(p.MeasuredMatches)*100) / 100
			p.PerMatch = &v
		}
		points = append(points, *p)
	}
	sort.Slice(points, func(i, j int) bool { return points[i].StartDate < points[j].StartDate })
	return &domain.ObjectiveKillsSeries{Granularity: granularity, Points: points}
}
