package narrative

import (
	"reflect"
	"testing"

	"levelup/go-api/internal/domain"
)

func TestObjectiveKillColumns_LesCinqColonnes(t *testing.T) {
	want := []string{"flag_carriers_killed", "flag_returners_killed", "zone_offensive_kills", "zone_defensive_kills", "skull_carriers_killed"}
	if got := ObjectiveKillColumns(); !reflect.DeepEqual(got, want) {
		t.Errorf("colonnes = %v, want %v", got, want)
	}
	// Une copie : la modifier ne change pas la source.
	c := ObjectiveKillColumns()
	c[0] = "x"
	if ObjectiveKillColumns()[0] != want[0] {
		t.Error("ObjectiveKillColumns rend la liste elle-même")
	}
}

func TestObjectiveKillsOf_SommeSansLesAides(t *testing.T) {
	v := map[string]float64{
		"flag_carriers_killed": 2, "zone_defensive_kills": 3, "skull_carriers_killed": 1,
		"vip_assists": 9, "power_seed_carriers_killed": 4, "flag_captures": 5,
	}
	if got := ObjectiveKillsOf(v); got != 6 {
		t.Errorf("somme = %d, want 6 (ni aides sur le VIP, ni porteurs de graine, ni captures)", got)
	}
	if ObjectiveKillsOf(nil) != 0 {
		t.Error("une feuille vide vaut zéro")
	}
}

// Les familles dont un match a ses éliminations mesurées : drapeau, zones, crâne.
func TestObjectiveFamilyMeasuresKills(t *testing.T) {
	for fam, want := range map[ObjectiveFamily]bool{
		FamilyCTF: true, FamilyZonesKOTH: true, FamilyZonesStrongholds: true, FamilyOddball: true,
		FamilyStockpile: false, FamilyExtraction: false, FamilyVIP: false,
	} {
		if got := ObjectiveFamilyMeasuresKills(fam); got != want {
			t.Errorf("%s : %v, want %v", fam, got, want)
		}
	}
}

func TestAddObjectiveValues_CumulCommunAvecLesSeriesTemporelles(t *testing.T) {
	var agg domain.ObjectiveAggregate
	AddObjectiveValues(&agg, map[string]float64{"flag_captures": 2, "time_as_skull_carrier_seconds": 8, "vip_assists": 1, "flag_carriers_killed": 3})
	AddObjectiveValues(&agg, map[string]float64{"flag_captures": 1, "zone_offensive_kills": 4, "time_in_zones_seconds": 0.75})
	want := domain.ObjectiveAggregate{
		FlagCaptures: 3, SkullCarrierSeconds: 8, VipAssists: 1, FlagCarriersKilled: 3, ZoneOffensiveKills: 4, ZoneSeconds: 0.75,
	}
	if agg != want {
		t.Errorf("cumul = %+v, want %+v", agg, want)
	}
}
