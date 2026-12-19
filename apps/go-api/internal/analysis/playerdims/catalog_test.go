package playerdims

import "testing"

// Les distances de frag et de mort viennent des positions du film, en unités du jeu ; la distance au
// coéquipier est lue en mètres par la requête.
func TestCatalog_UnitesDesDistances(t *testing.T) {
	want := map[string]Unit{
		MeasureKillDistance: UnitGameUnits, MeasureDeathDistance: UnitGameUnits, MeasureTeammateDistance: UnitMeters,
	}
	for _, d := range Catalog() {
		if u, ok := want[d.Key]; ok && d.Unit != u {
			t.Errorf("%s : unité %q, attendu %q", d.Key, d.Unit, u)
		}
	}
}

// Utilisations par équipement pris : un rapport (une prise peut servir plusieurs fois), jamais une fraction
// affichée en pourcentage.
func TestCatalog_EquipementUtiliseEstUnRapport(t *testing.T) {
	for _, d := range Catalog() {
		if d.Key == MeasureEquipmentUsedShare {
			if d.Unit != UnitRatio {
				t.Errorf("%s : unité %q, attendu %q", d.Key, d.Unit, UnitRatio)
			}
			return
		}
	}
	t.Fatalf("mesure %s absente du catalogue", MeasureEquipmentUsedShare)
}

func TestDimensionOfMeasure(t *testing.T) {
	for _, d := range Catalog() {
		got, ok := DimensionOfMeasure(d.Key)
		if !ok || got != d.Dimension {
			t.Errorf("%s : %q %v, attendu %q", d.Key, got, ok, d.Dimension)
		}
	}
	if dim, ok := DimensionOfMeasure("kills_vs_expected"); ok {
		t.Errorf("une clé hors catalogue ne donne pas de dimension : %q", dim)
	}
}
