package timeline

import (
	"testing"
	"time"
)

// MomentInstant : la date d'un moment de match est le début du match, plus le coup d'envoi quand il est connu, plus le
// décalage du moment sur l'horloge du match (le coup d'envoi se lit 0) ; sans décalage, la date du match seule.
func TestMomentInstant(t *testing.T) {
	start := time.Date(2026, 11, 10, 19, 30, 0, 0, time.UTC)
	i64 := func(v int64) *int64 { return &v }
	for _, c := range []struct {
		name       string
		start      time.Time
		t0, offset *int64
		want       time.Time
		wantKind   MomentInstantKind
	}{
		{"coup d'envoi et décalage", start, i64(25_000), i64(754_000), start.Add(779 * time.Second), MomentAtClock},
		{"coup d'envoi inconnu : l'horloge part du début", start, nil, i64(754_000), start.Add(754 * time.Second), MomentAtClock},
		{"décalage absent : la date du match seule", start, i64(25_000), nil, start, MomentAtMatchDate},
		{"décalage nul", start, i64(25_000), i64(0), start.Add(25 * time.Second), MomentAtClock},
		{"début du match inconnu", time.Time{}, i64(25_000), i64(754_000), time.Time{}, MomentUnknown},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, kind := MomentInstant(c.start, c.t0, c.offset)
			if kind != c.wantKind || !got.Equal(c.want) {
				t.Errorf("MomentInstant = %v (%v), attendu %v (%v)", got, kind, c.want, c.wantKind)
			}
		})
	}
}
