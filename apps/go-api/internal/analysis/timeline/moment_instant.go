package timeline

import "time"

// MomentInstantKind dit ce que porte la date rendue par [MomentInstant].
type MomentInstantKind int

const (
	// MomentUnknown : le début du match n'est pas connu, aucune date.
	MomentUnknown MomentInstantKind = iota
	// MomentAtMatchDate : le décalage du moment n'est pas lu ; la date est celle du match (son début canonique).
	MomentAtMatchDate
	// MomentAtClock : la date est celle du moment lui-même (coup d'envoi et décalage compris).
	MomentAtClock
)

// MomentInstant rend la date d'un moment de match : le début canonique du match (startUTC), plus le coup d'envoi
// rangé (t0Ms, nil = inconnu, voir [ForMatch]), plus le décalage du moment sur l'horloge du match (offsetMs : le coup
// d'envoi se lit 0, comme `start_match_ms` des temps forts). Sans décalage, la date du match seule ; sans début de
// match, aucune date (zéro).
func MomentInstant(startUTC time.Time, t0Ms, offsetMs *int64) (time.Time, MomentInstantKind) {
	if startUTC.IsZero() {
		return time.Time{}, MomentUnknown
	}
	if offsetMs == nil {
		return startUTC.UTC(), MomentAtMatchDate
	}
	gameplay := ForMatch(startUTC.UTC(), 0, t0Ms).GameplayStartUTC()
	return gameplay.Add(time.Duration(*offsetMs) * time.Millisecond), MomentAtClock
}
