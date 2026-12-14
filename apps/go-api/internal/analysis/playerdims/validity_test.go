package playerdims

import "testing"

func TestServed_MesureGardeeSansVerdictEcartee(t *testing.T) {
	guarded := MeasureDef{Key: "test_guarded", Guarded: true}
	if Served(guarded) {
		t.Fatal("une mesure gardée sans verdict ne se sert pas")
	}
	if !Served(MeasureDef{Key: "test_plain"}) {
		t.Fatal("une mesure non gardée se sert toujours")
	}
	verdicts["test_guarded"] = Verdict{Kept: false}
	t.Cleanup(func() { delete(verdicts, "test_guarded") })
	if Served(guarded) {
		t.Fatal("un verdict défavorable écarte la mesure")
	}
	verdicts["test_guarded"] = Verdict{Kept: true}
	if !Served(guarded) {
		t.Fatal("un verdict favorable sert la mesure")
	}
}

func TestCatalog_MesuresNouvellesGardees(t *testing.T) {
	// clé -> « plus est mieux ».
	want := map[string]bool{
		MeasureOutnumberedDeathShare: false, MeasureLostDuelShield: true, MeasureIsolatedKillShare: false,
	}
	seen := map[string]bool{}
	for _, d := range Catalog() {
		higher, expected := want[d.Key]
		if d.Guarded != expected {
			t.Errorf("%s : gardée = %v, attendu %v", d.Key, d.Guarded, expected)
		}
		if !expected {
			continue
		}
		seen[d.Key] = true
		if d.Source != SourceFilm || d.HigherIsBetter != higher {
			t.Errorf("%s : doit être issue du film, de sens %v (%+v)", d.Key, higher, d)
		}
	}
	if len(seen) != len(want) {
		t.Errorf("mesures nouvelles au catalogue : %v, attendu %d", seen, len(want))
	}
}
