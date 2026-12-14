package roletimeline

import (
	"testing"
	"time"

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

func TestBySession_UnPointParSessionMesuree(t *testing.T) {
	jan := time.Date(2026, 1, 10, 20, 0, 0, 0, time.UTC)
	mar := time.Date(2026, 3, 20, 20, 0, 0, 0, time.UTC)
	matchs := []SessionMatch{
		{ID: "m2", Session: "s2", Start: mar},
		{ID: "m3", Session: "s1", Start: jan.Add(-time.Hour)}, // non mesuré : ne date pas la session
		{ID: "m1", Session: "s1", Start: jan},
		{ID: "m3", Session: "s3", Start: mar.Add(time.Hour)}, // session sans match mesuré : absente
	}
	got := BySession(matchs, lotDeTest(), "a")
	if len(got) != 2 || got[0].Label != "s1" || got[1].Label != "s2" {
		t.Fatalf("deux sessions mesurées attendues, de la plus ancienne à la plus récente : %+v", got)
	}
	if !got[0].Start.Equal(jan) {
		t.Errorf("session datée par son premier match mesuré : %v, attendu %v", got[0].Start, jan)
	}
	want := domain.RoleTime{MVPMS: 30_000, RankedMS: 90_000, Matches: 1}
	if got[0].Time != want {
		t.Errorf("première session %+v, attendu %+v", got[0].Time, want)
	}
	if got := BySession(matchs, lotDeTest(), "c"); len(got) != 0 {
		t.Fatalf("joueur jamais classé : aucun point, obtenu %+v", got)
	}
}

func TestRollup_AdditionneParPeriode(t *testing.T) {
	jan := time.Date(2026, 1, 10, 20, 0, 0, 0, time.UTC)
	points := []TimePoint{
		{Label: "s3", Start: jan.AddDate(0, 2, 0), Time: domain.RoleTime{MVPMS: 5, RankedMS: 50, Matches: 1}},
		{Label: "s1", Start: jan, Time: domain.RoleTime{MVPMS: 10, LVPMS: 20, RankedMS: 100, Matches: 2}},
		{Label: "s2", Start: jan.AddDate(0, 0, 5), Time: domain.RoleTime{MVPMS: 1, LVPMS: 2, RankedMS: 10, Matches: 1}},
	}
	parMois := func(t time.Time) (string, time.Time) {
		d := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
		return d.Format("2006-01"), d
	}
	got := Rollup(points, parMois)
	if len(got) != 2 || got[0].Label != "2026-01" || got[1].Label != "2026-03" {
		t.Fatalf("janvier puis mars attendus : %+v", got)
	}
	want := domain.RoleTime{MVPMS: 11, LVPMS: 22, RankedMS: 110, Matches: 3}
	if got[0].Time != want || !got[0].Start.Equal(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("janvier %+v, attendu %+v daté du premier du mois", got[0], want)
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
