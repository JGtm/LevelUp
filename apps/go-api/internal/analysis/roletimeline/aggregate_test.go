package roletimeline

import (
	"testing"
	"time"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/domain"
)

func lotDeTest() map[string]map[string]PlayerTime {
	return map[string]map[string]PlayerTime{
		"m1": {"a": {XUID: "a", MVPMS: 30_000, LVPMS: 0, RankedMS: 90_000}, "b": {XUID: "b", LVPMS: 60_000, RankedMS: 90_000}},
		"m2": {"a": {XUID: "a", MVPMS: 10_000, LVPMS: 20_000, RankedMS: 60_000}},
	}
}

func TestSum_AdditionneLesDureesDesMatchsMesures(t *testing.T) {
	got, ok := Sum(lotDeTest(), []string{"m1", "m2", "m3", "m1"}, "a")
	if !ok {
		t.Fatal("deux matchs mesurés : un total attendu")
	}
	want := domain.RoleTime{MVPMS: 40_000, LVPMS: 20_000, RankedMS: 150_000, Matches: 2}
	if got != want {
		t.Fatalf("total %+v, attendu %+v (m3 non mesuré hors somme, doublon compté une fois)", got, want)
	}
}

func TestSum_AucunMatchMesure_RienAPoser(t *testing.T) {
	if _, ok := Sum(lotDeTest(), []string{"m3"}, "a"); ok {
		t.Fatal("aucun match mesuré : rien à poser, jamais un zéro")
	}
	if _, ok := Sum(lotDeTest(), []string{"m2"}, "b"); ok {
		t.Fatal("joueur absent du seul match mesuré : rien à poser")
	}
}

func TestByPeriod_MemesPeriodesQueLesIssues(t *testing.T) {
	jan := time.Date(2026, 1, 10, 20, 0, 0, 0, time.UTC)
	mar := time.Date(2026, 3, 20, 20, 0, 0, 0, time.UTC)
	matchs := []PeriodMatch{{ID: "m1", Start: jan}, {ID: "m3", Start: jan.Add(48 * time.Hour)}, {ID: "m2", Start: mar}}
	total := analysis.ScopeSpanDays(jan, mar)
	got := ByPeriod(matchs, lotDeTest(), "a", total)
	if got == nil || len(got.Points) != 2 {
		t.Fatalf("deux périodes mesurées attendues, obtenu %+v", got)
	}
	if got.Granularity != analysis.PeriodOf(jan, total).Granularity {
		t.Fatalf("granularité %q, attendu celle de PeriodOf", got.Granularity)
	}
	p0 := got.Points[0]
	if p0.PeriodLabel != analysis.PeriodOf(jan, total).Label || p0.Matches != 1 || p0.MVPMS != 30_000 {
		t.Fatalf("première période %+v : m3 non mesuré n'entre pas", p0)
	}
	if got.Points[1].PeriodLabel != analysis.PeriodOf(mar, total).Label {
		t.Fatalf("périodes non triées : %+v", got.Points)
	}
}

func TestByPeriod_SansMesure_Nil(t *testing.T) {
	matchs := []PeriodMatch{{ID: "m3", Start: time.Now()}}
	if got := ByPeriod(matchs, lotDeTest(), "a", 1); got != nil {
		t.Fatalf("aucune période mesurée : nil attendu, obtenu %+v", got)
	}
}

func TestByMember_OrdreGardeEtMembreNonMesureAbsent(t *testing.T) {
	membres := []Member{{XUID: "b", Gamertag: "B"}, {XUID: "c", Gamertag: "C"}, {XUID: "a", Gamertag: "A"}}
	got := ByMember(lotDeTest(), []string{"m1", "m2"}, membres)
	if len(got) != 2 || got[0].XUID != "b" || got[1].XUID != "a" {
		t.Fatalf("membres %+v : ordre de la liste, c (aucun match mesuré) absent", got)
	}
	if got[0].Gamertag != "B" || got[0].LVPMS != 60_000 || got[0].Matches != 1 || got[1].Matches != 2 {
		t.Fatalf("sommes par membre fausses : %+v", got)
	}
}
