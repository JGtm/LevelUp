package weaponprecision

import (
	"testing"

	"levelup/go-api/internal/domain"
)

func zoneRow(t *testing.T, rows []domain.TrendsZoneRow, zone string) domain.TrendsZoneRow {
	t.Helper()
	for _, r := range rows {
		if r.Zone == zone {
			return r
		}
	}
	t.Fatalf("zone %q absente", zone)
	return domain.TrendsZoneRow{}
}

func TestTrendsZoneRows_SixLignesEtParts(t *testing.T) {
	ms, rows := matchesDaysAgo(1, 2, 3, 4, 5)
	got := trendsZoneRows(infinite(ms, rows, nil), "", TrendsOptions{Now: trendsNow})
	if len(got) != len(domain.TrendsZoneKeys) {
		t.Fatalf("lignes : %d", len(got))
	}
	for i, key := range domain.TrendsZoneKeys {
		if got[i].Zone != key || len(got[i].Cells.Months) != 12 || len(got[i].Cells.Horizons) != 4 {
			t.Errorf("ligne %d : %q, %d mois", i, got[i].Zone, len(got[i].Cells.Months))
		}
	}
	// 5 matchs de 40 touches : tête 4, torse 30, sans zone 6.
	head := zoneRow(t, got, domain.PrecisionZoneHead).Cells.Months[11]
	if head.Value == nil || head.Matches != 5 || head.Hits != 20 || head.Shots != 500 {
		t.Fatalf("case tête : %+v", head)
	}
	near(t, "part de la tête", *head.Value, 0.1)
	near(t, "part du torse", *zoneRow(t, got, domain.PrecisionZoneChest).Cells.Months[11].Value, 0.75)
	near(t, "part sans zone", *zoneRow(t, got, domain.PrecisionZoneNone).Cells.Months[11].Value, 0.15)
	if v := zoneRow(t, got, domain.PrecisionZoneArms).Cells.Months[11].Value; v == nil || *v != 0 {
		t.Errorf("zone mesurée à 0 : %v", v)
	}
	sum := 0.0
	for _, r := range got {
		sum += *r.Cells.Months[11].Value
	}
	near(t, "somme des parts", sum, 1)
}

func TestTrendsZoneRows_BrasEtJambesReunis(t *testing.T) {
	ms, rows := matchesDaysAgo(1, 2, 3, 4, 5)
	for i := range rows {
		// 40 touches : tête 4, torse 16, bras 3 + 5, jambes 2 + 6, sans zone 4.
		rows[i].Zones = &domain.WeaponZoneHits{
			Head: 4, Chest: 16, LeftArm: 3, RightArm: 5, LeftLeg: 2, RightLeg: 6, Unknown: 4,
		}
	}
	got := trendsZoneRows(infinite(ms, rows, nil), "", TrendsOptions{Now: trendsNow})
	arms := zoneRow(t, got, domain.PrecisionZoneArms).Cells.Months[11]
	legs := zoneRow(t, got, domain.PrecisionZoneLegs).Cells.Months[11]
	if arms.Value == nil || arms.Hits != 40 || legs.Value == nil || legs.Hits != 40 {
		t.Fatalf("touches réunies : bras %+v, jambes %+v", arms, legs)
	}
	near(t, "part des bras", *arms.Value, 0.2)
	near(t, "part des jambes", *legs.Value, 0.2)
	sum := 0.0
	for _, r := range got {
		sum += *r.Cells.Months[11].Value
	}
	near(t, "somme des parts", sum, 1)
}

func TestTrendsZoneRows_MoisSousCinqMatchsEtHorizonSousDix(t *testing.T) {
	// Novembre : 5 matchs ; décembre : 4 matchs.
	ms, rows := matchesDaysAgo(20, 21, 22, 23, 24, 1, 2, 3, 4)
	got := zoneRow(t, trendsZoneRows(infinite(ms, rows, nil), "", TrendsOptions{Now: trendsNow}),
		domain.PrecisionZoneHead).Cells
	if dec, nov := got.Months[11], got.Months[10]; dec.Matches != 4 || dec.Value != nil || nov.Matches != 5 || nov.Value == nil {
		t.Errorf("seuil de 5 matchs : déc. %+v, nov. %+v", dec, nov)
	}
	// 7 jours : 4 matchs, aucun avant : valeur sans comparaison (moins de 10 de part et d'autre).
	if week := got.Horizons[3]; week.Value == nil || week.Matches != 4 || week.PrevValue != nil || week.Z != nil {
		t.Errorf("horizon sous 10 matchs : %+v", week)
	}
}

func TestTrendsZoneRows_PerimetreMelePartsSurMatchsConnus(t *testing.T) {
	ms, rows := matchesDaysAgo(1, 2, 3, 4, 5, 6)
	rows[5].Zones = nil // un match sans zone : hors des cases de zones
	got := zoneRow(t, trendsZoneRows(infinite(ms, rows, nil), "", TrendsOptions{Now: trendsNow}),
		domain.PrecisionZoneHead).Cells.Months[11]
	if got.Matches != 5 || got.Hits != 20 {
		t.Errorf("seuls les matchs aux zones connues comptent : %+v", got)
	}
}

func TestTrendsZoneRows_ArmeChoisieEtSansAucuneZone(t *testing.T) {
	ms, rows := matchesDaysAgo(1, 2, 3, 4, 5)
	m41 := "0xM41"
	for i := range ms {
		rows = append(rows, row(ms[i].ID, m41, 20, 10, zh(0, 0, 10)), row(ms[i].ID, needler, 20, 5, zh(1, 3, 1)))
	}
	in := infinite(ms, rows, nil)
	m := trendsZoneRows(in, m41, TrendsOptions{Now: trendsNow})
	near(t, "100 % sans zone", *zoneRow(t, m, domain.PrecisionZoneNone).Cells.Months[11].Value, 1)
	near(t, "tête à 0", *zoneRow(t, m, domain.PrecisionZoneHead).Cells.Months[11].Value, 0)
	n := trendsZoneRows(in, needler, TrendsOptions{Now: trendsNow})
	near(t, "tête du Needler", *zoneRow(t, n, domain.PrecisionZoneHead).Cells.Months[11].Value, 0.2)
	// Arme jamais utilisée : six lignes aux cases sans valeur, jamais 0.
	for _, r := range trendsZoneRows(in, "0xABSENT", TrendsOptions{Now: trendsNow}) {
		if hasValue(r.Cells) || r.Cells.Months[11].Matches != 0 {
			t.Errorf("arme absente : %+v", r)
		}
	}
}

func TestBuildTrendsZones_EtatsEtListeDArmes(t *testing.T) {
	ms, rows := matchesDaysAgo(1, 2, 3, 4, 5)
	for i := range ms {
		rows = append(rows, row(ms[i].ID, needler, 20, 5, zh(1, 3, 1)))
	}
	got := BuildTrendsZones(infinite(ms, rows, nil), needler, TrendsOptions{Now: trendsNow})
	if got.State != domain.PrecisionZonesKnown || got.SelectedWeaponID != needler || len(got.Rows) != len(domain.TrendsZoneKeys) ||
		len(got.Weapons) != 2 || got.Weapons[0].WeaponID != br75 || got.Weapons[0].Label != br75 {
		t.Errorf("carte : %+v", got)
	}

	// Aucun match aux zones connues : état « unknown », huit lignes vides.
	for i := range rows {
		rows[i].Zones = nil
	}
	none := BuildTrendsZones(infinite(ms, rows, nil), "", TrendsOptions{Now: trendsNow})
	if none.State != domain.PrecisionZonesUnknown || len(none.Rows) != len(domain.TrendsZoneKeys) || zoneRowsHaveValue(none.Rows) {
		t.Errorf("zones inconnues : %+v", none)
	}

	// Un titre sans zones n'arrive jamais ici : le service rend alors une carte absente (TestTrendsZones_TitreSansZones).
	if empty := BuildTrendsZones(infinite(nil, nil, nil), "", TrendsOptions{Now: trendsNow}); empty.Weapons == nil ||
		empty.State != domain.PrecisionZonesUnknown {
		t.Errorf("périmètre vide : %+v", empty)
	}
}

// trendsZoneRows : les huit lignes de zones d'une arme, telles que la carte les sert.
func trendsZoneRows(in Input, weaponID string, opts TrendsOptions) []domain.TrendsZoneRow {
	return BuildTrendsZones(in, weaponID, opts).Rows
}
