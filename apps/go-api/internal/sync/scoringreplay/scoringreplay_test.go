package scoringreplay

import (
	"testing"
	"time"
)

// La décision de report : seule une marque récente, parc en construction et révision à jour, se reporte.
func TestDeferMark(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	recente := now.Add(-10 * time.Minute)
	ancienne := now.Add(-StallLimit - time.Second)
	cas := []struct {
		nom                      string
		posee                    time.Time
		connue, construit, perim bool
		attendu                  bool
	}{
		{"marque récente, parc en construction", recente, true, true, false, true},
		{"parc construit", recente, true, false, false, false},
		{"révision différente : jamais reportée", recente, true, true, true, false},
		{"marque trop ancienne", ancienne, true, true, false, false},
		{"instant de pose illisible", time.Time{}, false, true, false, false},
	}
	for _, c := range cas {
		if got := DeferMark(c.posee, c.connue, now, c.construit, c.perim); got != c.attendu {
			t.Errorf("%s : report=%v, attendu %v", c.nom, got, c.attendu)
		}
	}
}
