package service

import (
	"testing"
	"time"

	"levelup/go-api/internal/legacymatch"
)

func TestExtractSessionLabels_Empty(t *testing.T) {
	got := extractSessionLabels(nil)
	if len(got) != 0 {
		t.Errorf("expected 0, got %d", len(got))
	}
}

func TestExtractSessionLabels_Dedup(t *testing.T) {
	lbl := "2025-01-15"
	matches := []legacymatch.StatsMatchRow{
		{SessionLabel: &lbl},
		{SessionLabel: &lbl},
	}
	got := extractSessionLabels(matches)
	if len(got) != 1 {
		t.Errorf("expected 1 unique, got %d", len(got))
	}
}

func TestExtractSessionLabels_Sorted(t *testing.T) {
	l1, l2 := "2025-02-01", "2025-01-01"
	matches := []legacymatch.StatsMatchRow{
		{SessionLabel: &l1},
		{SessionLabel: &l2},
	}
	got := extractSessionLabels(matches)
	if got[0] != "2025-01-01" {
		t.Errorf("expected sorted, got %v", got)
	}
}

func TestExtractSessionLabels_NilSkipped(t *testing.T) {
	lbl := "S1"
	matches := []legacymatch.StatsMatchRow{
		{SessionLabel: nil},
		{SessionLabel: &lbl},
	}
	got := extractSessionLabels(matches)
	if len(got) != 1 || got[0] != "S1" {
		t.Errorf("expected [S1], got %v", got)
	}
}

// Une période à cheval sur deux mois : l'ordre alphabétique des libellés jour/mois/année
// place le 30 après le 04 et le 10 ; la plus récente doit rester la dernière.
func TestExtractSessionLabels_ChronologiqueSurDeuxMois(t *testing.T) {
	l30, l04, l10 := "30/11/2026 20:00–21:00 (3)", "04/12/2026 20:00–21:00 (3)", "10/12/2026 20:00–21:00 (3)"
	matches := []legacymatch.StatsMatchRow{
		{SessionLabel: &l30, StartTime: time.Date(2026, 11, 30, 20, 5, 0, 0, time.UTC)},
		{SessionLabel: &l04, StartTime: time.Date(2026, 12, 4, 20, 5, 0, 0, time.UTC)},
		{SessionLabel: &l10, StartTime: time.Date(2026, 12, 10, 20, 5, 0, 0, time.UTC)},
		{SessionLabel: &l10, StartTime: time.Date(2026, 12, 10, 20, 30, 0, 0, time.UTC)},
	}
	got := extractSessionLabels(matches)
	want := []string{l30, l04, l10}
	if len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("ordre = %v, attendu %v", got, want)
	}
	if cur := lastOrNil(got, nil); cur != l10 {
		t.Fatalf("session ouverte = %q, attendu la plus récente %q", cur, l10)
	}
}
