package prestige

import (
	"testing"

	"levelup/go-api/internal/analysis/playerdims"
)

// Le sens d'une métrique est celui de sa mesure du profil : toute mesure où moins est mieux est « au plus »,
// toute autre (et toute métrique inconnue du profil) « au moins ».
func TestMetricDirection_SuitLeCatalogueDesMesures(t *testing.T) {
	atMost, atLeast := 0, 0
	for _, m := range playerdims.Catalog() {
		want := DirectionAtLeast
		if !m.HigherIsBetter {
			want = DirectionAtMost
			atMost++
		} else {
			atLeast++
		}
		if got := MetricDirection(m.Key); got != want {
			t.Errorf("mesure %s : sens %q, attendu %q", m.Key, got, want)
		}
	}
	if atMost == 0 || atLeast == 0 {
		t.Fatalf("auto-preuve : %d mesures au plus, %d au moins", atMost, atLeast)
	}
	for _, metric := range []string{"FieldKDA", "kills_vs_expected", "win_rate", " teammate_distance "} {
		want := DirectionAtLeast
		if metric == " teammate_distance " {
			want = DirectionAtMost
		}
		if got := MetricDirection(metric); got != want {
			t.Errorf("métrique %q : sens %q, attendu %q", metric, got, want)
		}
	}
}

func TestDirection_ReachedProgressHarder(t *testing.T) {
	cases := []struct {
		name          string
		d             Direction
		value, target float64
		reached       bool
		progress      float64
	}{
		{"au moins, sous la cible", DirectionAtLeast, 5, 10, false, 0.5},
		{"au moins, à la cible", DirectionAtLeast, 10, 10, true, 1},
		{"au moins, valeur nulle", DirectionAtLeast, 0, 10, false, 0},
		{"au plus, au-dessus", DirectionAtMost, 20, 10, false, 0.5},
		{"au plus, à la cible", DirectionAtMost, 10, 10, true, 1},
		{"au plus, sous la cible", DirectionAtMost, 4, 10, true, 1},
		{"au plus, valeur nulle (pas mesuré)", DirectionAtMost, 0, 10, true, 0},
		{"cible nulle", DirectionAtMost, 3, 0, false, 0},
	}
	for _, c := range cases {
		if got := c.d.Reached(c.value, c.target); got != c.reached {
			t.Errorf("%s : atteinte %v, attendu %v", c.name, got, c.reached)
		}
		if got := c.d.Progress(c.value, c.target); got != c.progress {
			t.Errorf("%s : avancement %v, attendu %v", c.name, got, c.progress)
		}
	}
	if !DirectionAtLeast.Harder(2, 1) || DirectionAtLeast.Harder(1, 2) {
		t.Error("au moins : 2 est plus dur que 1")
	}
	if !DirectionAtMost.Harder(1, 2) || DirectionAtMost.Harder(2, 1) {
		t.Error("au plus : 1 est plus dur que 2")
	}
}
