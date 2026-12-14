package ascension

import (
	"context"
	"errors"
	"testing"
	"time"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
)

func testDimensionSamples(f *fakeDims) *DimensionSamples {
	return NewDimensionSamples(Scope{XUID: me, Dims: f, Has: func(games.CapabilityKey) bool { return false }})
}

// Le joueur a la meilleure précision de chaque match : la valeur de Tir de chaque match est 100, du plus
// ancien au plus récent, sur la seule fenêtre demandée.
func TestDimensionSamples_ShootingPerMatchInWindow(t *testing.T) {
	f := &fakeDims{n: 10}
	got, err := testDimensionSamples(f).LoadAxisSamples(context.Background(), me, "halo_infinite", "shooting", "all",
		testNow.AddDate(0, 0, -5), testNow)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 5 {
		t.Fatalf("got %d samples (%v), want 5 (one per day in the window)", len(got), got)
	}
	for _, v := range got {
		if v != 100 {
			t.Errorf("sample %v, want 100 (best accuracy of the match)", v)
		}
	}
}

// Le Jeu d'équipe mesure les assistances : le joueur en a le moins, sa valeur est 0.
func TestDimensionSamples_OtherDimensionUsesItsOwnMeasures(t *testing.T) {
	f := &fakeDims{n: 4}
	got, err := testDimensionSamples(f).LoadAxisSamples(context.Background(), me, "halo_infinite", "teamplay", "",
		testNow.AddDate(0, 0, -30), testNow)
	if err != nil || len(got) != 4 {
		t.Fatalf("got %v, %v, want 4 samples", got, err)
	}
	for _, v := range got {
		if v != 0 {
			t.Errorf("sample %v, want 0", v)
		}
	}
}

// Un axe qui n'est pas une dimension (ancien cap) n'a aucun échantillon, sans erreur.
func TestDimensionSamples_NotADimension(t *testing.T) {
	got, err := testDimensionSamples(&fakeDims{n: 4}).LoadAxisSamples(context.Background(), me, "halo_infinite", "combat", "all",
		testNow.AddDate(0, 0, -30), testNow)
	if err != nil || len(got) != 0 {
		t.Errorf("got %v, %v, want no sample and no error", got, err)
	}
}

// Le périmètre du cap filtre les matchs par nature ; un périmètre inconnu est refusé.
func TestDimensionSamples_ScopeFiltersMatchKind(t *testing.T) {
	f := &fakeDims{n: 6, kind: func(i int) playerdims.MatchKind {
		if i%2 == 0 {
			return playerdims.MatchKindRanked
		}
		return playerdims.MatchKindSocial
	}}
	s := testDimensionSamples(f)
	got, err := s.LoadAxisSamples(context.Background(), me, "halo_infinite", "shooting", "ranked", testNow.AddDate(0, 0, -30), testNow)
	if err != nil || len(got) != 3 {
		t.Errorf("ranked: got %v, %v, want 3 samples", got, err)
	}
	if _, err := s.LoadAxisSamples(context.Background(), me, "halo_infinite", "shooting", "btb", testNow.AddDate(0, 0, -30), testNow); err == nil {
		t.Error("unknown scope: want an error")
	}
}

// Les mesures ne remontent pas au-delà de douze mois : une fenêtre plus ancienne est rognée.
func TestDimensionSamples_ClampedToLookback(t *testing.T) {
	f := &fakeDims{times: []time.Time{testNow.AddDate(-2, 0, 0), testNow.AddDate(0, 0, -1)}}
	got, err := testDimensionSamples(f).LoadAxisSamples(context.Background(), me, "halo_infinite", "shooting", "all",
		testNow.AddDate(-3, 0, 0), testNow)
	if err != nil || len(got) != 1 {
		t.Errorf("got %v, %v, want 1 sample (the 2-year-old match is out of reach)", got, err)
	}
}

// Une famille de mesures en échec ne donne pas, en silence, une série calculée sur moins de mesures : la
// lecture de la mesure du cap échoue, et la série du cap, l'évaluation et le départ ne s'appuient pas sur elle.
// Le profil, lui, reste servi sur les familles lues (TestObservations_FamilleIllisibleLaisseLeProfilServi).
func TestDimensionSamples_FamilleIllisibleEstUneErreur(t *testing.T) {
	has := func(k games.CapabilityKey) bool {
		return k == games.CapFilmWeaponAccuracy || k == games.CapMatchEventsTimeline
	}
	for name, f := range map[string]*fakeDims{
		"famille de mesures": {n: 6, failFamily: port.DimFamilyWeaponAccuracy},
		"événements de frag": {n: 6, killEventsErr: errors.New("boom")},
	} {
		s := NewDimensionSamples(Scope{XUID: me, Dims: f, Has: has})
		got, err := s.LoadAxisSamples(context.Background(), me, "halo_infinite", "shooting", "all", testNow.AddDate(0, 0, -30), testNow)
		if err == nil {
			t.Errorf("%s : série de %d points rendue sans erreur, attendu une erreur", name, len(got))
		}
	}
	// Une famille que le titre ne produit pas n'est pas un échec.
	ok := NewDimensionSamples(Scope{XUID: me, Dims: &fakeDims{n: 6}, Has: has})
	if got, err := ok.LoadAxisSamples(context.Background(), me, "halo_infinite", "shooting", "all", testNow.AddDate(0, 0, -30), testNow); err != nil || len(got) != 6 {
		t.Errorf("famille non produite : %d points, %v ; attendu 6 points sans erreur", len(got), err)
	}
}

// Le profil se sert sur les familles lues : une famille en échec est journalisée et laissée de côté.
func TestObservations_FamilleIllisibleLaisseLeProfilServi(t *testing.T) {
	sc := Scope{XUID: me, Dims: &fakeDims{n: 3, failFamily: port.DimFamilyWeaponAccuracy},
		Has: func(k games.CapabilityKey) bool { return k == games.CapFilmWeaponAccuracy }}
	if got := observations(context.Background(), sc, []string{"m000", "m001"}); len(got) == 0 {
		t.Error("le tableau des scores lu doit rester servi quand une famille de film est illisible")
	}
}
