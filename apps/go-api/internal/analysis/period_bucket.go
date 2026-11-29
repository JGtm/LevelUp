package analysis

import (
	"fmt"
	"time"
)

// Seuils de granularité des séries par période d'un périmètre de matchs : jusqu'à PeriodDayMaxDays
// jours de durée, une période par jour ; jusqu'à PeriodWeekMaxDays, une par semaine ISO ; au-delà,
// une par mois.
const (
	PeriodDayMaxDays  = 14
	PeriodWeekMaxDays = 120
)

// Granularités d'une période de [PeriodOf] (valeurs de domain.ObjectiveKillsSeries.Granularity).
const (
	PeriodDay   = "day"
	PeriodWeek  = "week"
	PeriodMonth = "month"
)

// PeriodBucket est la période (jour, semaine ISO ou mois, UTC) qui contient un match : sa granularité,
// sa clé de regroupement, son premier jour et son libellé court.
type PeriodBucket struct {
	Granularity string
	Key         string
	Start       time.Time
	Label       string
}

// ScopeSpanDays est la durée, en jours entiers (bornes comprises), d'un périmètre dont le premier et le
// dernier match sont donnés dans n'importe quel ordre. Elle choisit la granularité de [PeriodOf].
func ScopeSpanDays(first, last time.Time) int {
	if last.Before(first) {
		first, last = last, first
	}
	return int(last.Sub(first).Hours()/24) + 1
}

// PeriodOf rend la période de `t` pour un périmètre de `totalDays` jours (voir [ScopeSpanDays]). Toutes
// les séries par période d'une même page (issues, éliminations d'objectif) passent par elle : leurs
// axes coïncident.
func PeriodOf(t time.Time, totalDays int) PeriodBucket {
	switch {
	case totalDays <= PeriodDayMaxDays:
		d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
		return PeriodBucket{Granularity: PeriodDay, Key: d.Format("2006-01-02"), Start: d, Label: d.Format("02 Jan")}
	case totalDays <= PeriodWeekMaxDays:
		y, w := t.ISOWeek()
		// Le lundi de la semaine ISO : on recule du nombre de jours écoulés depuis lundi (dimanche = 6).
		start := time.Date(t.Year(), t.Month(), t.Day()-(int(t.Weekday())+6)%7, 0, 0, 0, 0, time.UTC)
		label := fmt.Sprintf("%d-W%02d", y, w)
		return PeriodBucket{Granularity: PeriodWeek, Key: label, Start: start, Label: label}
	default:
		d := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
		return PeriodBucket{Granularity: PeriodMonth, Key: d.Format("2006-01"), Start: d, Label: d.Format("Jan 06")}
	}
}
