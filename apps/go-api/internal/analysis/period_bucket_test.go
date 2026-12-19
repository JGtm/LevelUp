package analysis

import (
	"testing"
	"time"
)

func TestScopeSpanDays_BornesComprisesDansNImporteQuelOrdre(t *testing.T) {
	a := time.Date(2026, 11, 1, 20, 0, 0, 0, time.UTC)
	b := time.Date(2026, 11, 3, 8, 0, 0, 0, time.UTC)
	if got := ScopeSpanDays(a, b); got != 2 {
		t.Errorf("ScopeSpanDays = %d, want 2 (1 jour 12 h arrondi à 1, bornes comprises)", got)
	}
	if got := ScopeSpanDays(b, a); got != 2 {
		t.Errorf("ScopeSpanDays inversé = %d, want 2", got)
	}
}

func TestPeriodOf_GranulariteSelonLaDureeDuPerimetre(t *testing.T) {
	// Mercredi 4 novembre 2026, semaine ISO 45 (lundi 2 novembre).
	at := time.Date(2026, 11, 4, 21, 30, 0, 0, time.UTC)
	cases := []struct {
		name      string
		totalDays int
		key       string
		start     string
	}{
		{"au plus 14 jours : le jour", PeriodDayMaxDays, "2026-11-04", "2026-11-04"},
		{"de 15 à 120 jours : la semaine ISO", PeriodDayMaxDays + 1, "2026-W45", "2026-11-02"},
		{"120 jours : encore la semaine", PeriodWeekMaxDays, "2026-W45", "2026-11-02"},
		{"au-delà : le mois", PeriodWeekMaxDays + 1, "2026-11", "2026-11-01"},
	}
	for _, c := range cases {
		p := PeriodOf(at, c.totalDays)
		if p.Key != c.key || p.Start.Format("2006-01-02") != c.start {
			t.Errorf("%s : %+v, want clé %s début %s", c.name, p, c.key, c.start)
		}
	}
}

// Le début de semaine suit le lundi ISO même quand le 4 janvier de l'année tombe un dimanche (2026) et
// pour un match du dimanche, dernier jour de sa semaine.
func TestPeriodOf_LundiDeLaSemaineIso(t *testing.T) {
	for _, c := range []struct{ at, start string }{
		{"2026-11-02", "2026-11-02"}, // lundi
		{"2026-11-08", "2026-11-02"}, // dimanche
		{"2026-01-01", "2025-12-29"}, // jeudi de la semaine 1 de 2026, qui commence l'année d'avant
		{"2025-01-01", "2024-12-30"},
	} {
		at, _ := time.Parse("2006-01-02", c.at)
		if got := PeriodOf(at, PeriodDayMaxDays+1).Start.Format("2006-01-02"); got != c.start {
			t.Errorf("%s : début de semaine %s, want %s", c.at, got, c.start)
		}
	}
}
