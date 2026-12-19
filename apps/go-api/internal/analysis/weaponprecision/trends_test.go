package weaponprecision

import (
	"fmt"
	"testing"
	"time"

	"levelup/go-api/internal/analysis/trends"
	"levelup/go-api/internal/domain"
)

var trendsNow = time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)

// matchesDaysAgo crée des matchs à n jours avant trendsNow, un par entrée.
func matchesDaysAgo(days ...int) ([]ScopeMatch, []domain.WeaponPrecisionRow) {
	ms := make([]ScopeMatch, len(days))
	rows := make([]domain.WeaponPrecisionRow, len(days))
	for i, d := range days {
		id := matchID(i)
		ms[i] = ScopeMatch{ID: id, MapLabel: id, Start: trendsNow.AddDate(0, 0, -d)}
		rows[i] = row(id, br75, 100, 40, zh(4, 30, 6))
	}
	return ms, rows
}

func TestBuildTrendsRows_MoisSousCinqMatchs(t *testing.T) {
	// Novembre : 5 matchs ; décembre : 4 matchs.
	ms, rows := matchesDaysAgo(20, 21, 22, 23, 24, 1, 2, 3, 4)
	got := BuildTrendsRows(infinite(ms, rows, nil), TrendsOptions{Now: trendsNow})
	if len(got) != 2 || got[0].WeaponID != "" || got[1].WeaponID != br75 {
		t.Fatalf("lignes : %+v", got)
	}
	months := got[1].Accuracy.Months
	if len(months) != 12 {
		t.Fatalf("mois : %d", len(months))
	}
	dec, nov := months[11], months[10]
	if dec.Matches != 4 || dec.Value != nil || nov.Matches != 5 || nov.Value == nil {
		t.Errorf("seuil de 5 matchs : déc. %+v, nov. %+v", dec, nov)
	}
	if dec.Shots != 400 || dec.Hits != 160 {
		t.Errorf("tirs et touches d'un mois sous le seuil : %+v", dec)
	}
	if trends.MinMatchesMonth != 5 {
		t.Errorf("seuil du cadre : %d", trends.MinMatchesMonth)
	}
	near(t, "précision du mois", *nov.Value, 0.4)
}

func TestBuildTrendsRows_HorizonSousDixMatchs(t *testing.T) {
	// 7 jours : 3 matchs, avant : 3 matchs. 30 jours : 12 matchs, avant : 12 matchs.
	days := []int{1, 2, 3, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19}
	for d := 31; d <= 42; d++ {
		days = append(days, d)
	}
	ms, rows := matchesDaysAgo(days...)
	for i := range rows {
		if days[i] > 30 {
			rows[i].Hits = 30
		}
	}
	got := BuildTrendsRows(infinite(ms, rows, nil), TrendsOptions{Now: trendsNow})
	hz := got[1].Accuracy.Horizons
	if len(hz) != 4 || hz[0].Days != 365 || hz[3].Days != 7 {
		t.Fatalf("horizons : %+v", hz)
	}
	week, month := hz[3], hz[2]
	if week.Value == nil || week.Matches != 3 || week.PrevValue != nil || week.Z != nil {
		t.Errorf("7 jours (sous 10 matchs) : %+v", week)
	}
	if month.Matches != 15 || month.PrevValue == nil || month.Z == nil {
		t.Fatalf("30 jours : %+v", month)
	}
	near(t, "valeur d'avant", *month.PrevValue, 0.3)
	if *month.Z > TrendsZLimit || *month.Z < -TrendsZLimit {
		t.Errorf("z non borné : %v", *month.Z)
	}
}

func TestBuildTrendsRows_TetesLuesDansLesZonesEtLignesOmises(t *testing.T) {
	ms, rows := matchesDaysAgo(1, 2, 3, 4, 5)
	for i := range rows {
		rows[i] = row(rows[i].MatchID, br75, 100, 40, zh(4, 30, 6))
		rows = append(rows, row(rows[i].MatchID, needler, 20, 5, zh(1, 3, 1)))
	}
	in := infinite(ms, rows, nil)
	got := BuildTrendsRows(in, TrendsOptions{Now: trendsNow})
	if len(got) != 3 {
		t.Fatalf("lignes : %d", len(got))
	}
	br := got[1]
	if br.Heads == nil {
		t.Fatalf("têtes : %+v", br)
	}
	near(t, "part des têtes", *br.Heads.Months[11].Value, 0.1)
	if br.Heads.Months[11].Hits != 200 {
		t.Errorf("touches de la case de têtes : %+v", br.Heads.Months[11])
	}

	if got[2].Heads == nil {
		t.Fatalf("Needler : %+v", got[2])
	}
	near(t, "part des têtes du Needler", *got[2].Heads.Months[11].Value, 0.2)

	h5 := infinite(ms, rows, nil)
	h5.ZonesAvailable = false
	for _, r := range BuildTrendsRows(h5, TrendsOptions{Now: trendsNow}) {
		if r.Heads != nil {
			t.Errorf("Halo 5 : %+v", r)
		}
	}
	if got := BuildTrendsRows(infinite(nil, nil, nil), TrendsOptions{Now: trendsNow}); len(got) != 0 {
		t.Errorf("périmètre vide : %+v", got)
	}
}

// D-13 : une arme dont toutes les touches sont « sans zone » (le M41) n'a pas de tête mesurable : les cases de
// têtes sont vides, jamais 0 ; la précision garde ses valeurs.
func TestBuildTrendsRows_ArmeSansAucuneZoneNommee_TetesVides(t *testing.T) {
	ms, rows := matchesDaysAgo(1, 2, 3, 4, 5)
	m41 := "0xM41"
	for i := range ms {
		rows[i] = row(ms[i].ID, m41, 100, 40, zh(0, 0, 40))
	}
	got := BuildTrendsRows(infinite(ms, rows, nil), TrendsOptions{Now: trendsNow})
	if len(got) != 2 {
		t.Fatalf("lignes : %d", len(got))
	}
	for _, r := range got {
		if r.Accuracy.Months[11].Value == nil {
			t.Errorf("%q : précision attendue : %+v", r.Label, r.Accuracy.Months[11])
		}
		if r.Heads == nil {
			t.Fatalf("%q : grille des têtes absente", r.Label)
		}
		if hasValue(*r.Heads) {
			t.Errorf("%q : têtes sans zone nommée, aucune valeur attendue : %+v", r.Label, r.Heads.Months[11])
		}
	}
}

// Aucun plafond : toutes les armes à MinWeaponShots tirs ou plus ont leur ligne, celles en dessous n'en ont pas.
func TestBuildTrendsRows_SansPlafondDArmes(t *testing.T) {
	ms, base := matchesDaysAgo(1, 2, 3, 4, 5)
	var rows []domain.WeaponPrecisionRow
	for i, r := range base {
		for w := range 20 {
			rows = append(rows, row(r.MatchID, fmt.Sprintf("0xW%02d", w), 10, 4, nil))
		}
		if i < MinWeaponShots-1 {
			rows = append(rows, row(r.MatchID, "0xRARE", 1, 1, nil))
		}
	}
	got := BuildTrendsRows(infinite(ms, rows, nil), TrendsOptions{Now: trendsNow})
	if len(got) != 1+20 {
		t.Fatalf("lignes : %d, attendu 21 (Toutes armes et 20 armes, sans l'arme sous le seuil)", len(got))
	}
}
