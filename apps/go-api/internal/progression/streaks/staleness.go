package streaks

import "time"

// MaxMissedBuckets : nombre de périodes (jours ou semaines selon le type) écoulées depuis la dernière
// progression au-delà duquel une série non rompue n'est plus en cours. Une période de grâce pour celle qui
// court encore (le joueur n'a pas encore joué aujourd'hui) plus les protections mensuelles : au-delà,
// l'évaluateur la romprait à la prochaine synchronisation.
const MaxMissedBuckets = 1 + MaxShieldsPerMonth

// IsWeekly dit si le type de série compte en semaines ISO (sinon en jours).
func (t StreakType) IsWeekly() bool { return isWeeklyType(t) }

// StaleBreak dit si une série encore active ou en pause à l'instant `now` est en réalité rompue, et rend le
// début de la première période manquée (jour ou lundi de semaine, UTC) : le jour de coupure. L'évaluateur ne
// rompt une série qu'à la synchronisation suivante ; un joueur qui ne joue plus garde donc une série
// « active » en base. Une série déjà rompue, ou dont la dernière progression est récente, rend false.
func (s Streak) StaleBreak(now time.Time) (time.Time, bool) {
	if s.Status == StreakStatusBroken {
		return time.Time{}, false
	}
	ref := s.StartedAt
	if s.LastIncrementAt != nil {
		ref = *s.LastIncrementAt
	}
	if ref.IsZero() {
		return time.Time{}, false
	}
	var elapsed int
	if s.Type.IsWeekly() {
		elapsed = WeeksBetween(ref, now)
	} else {
		elapsed = DaysBetween(ref, now)
	}
	if elapsed <= MaxMissedBuckets {
		return time.Time{}, false
	}
	return nextBucketStart(BucketStart(ref, s.Type), s.Type), true
}
