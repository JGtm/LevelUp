package playerdims

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestRankPosition(t *testing.T) {
	cases := []struct {
		name   string
		value  float64
		pop    []float64
		higher bool
		want   float64
		ok     bool
	}{
		{"meilleur de quatre", 4, []float64{1, 2, 3, 4}, true, 100, true},
		{"dernier de quatre", 1, []float64{1, 2, 3, 4}, true, 0, true},
		{"median de trois", 2, []float64{1, 2, 3}, true, 50, true},
		{"moins est mieux : la plus petite valeur gagne", 1, []float64{1, 2, 3, 4}, false, 100, true},
		{"moins est mieux : la plus grande perd", 4, []float64{1, 2, 3, 4}, false, 0, true},
		// Ex aequo : un joueur à zéro parmi dix joueurs à zéro est médian, pas dernier.
		{"tous ex aequo", 0, []float64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, true, 50, true},
		{"ex aequo en tete de trois", 5, []float64{5, 5, 1}, true, 75, true},
		{"ex aequo en queue de trois", 1, []float64{5, 1, 1}, true, 25, true},
		{"ex aequo inverses", 1, []float64{1, 1, 5}, false, 75, true},
		{"seul : pas de comparaison", 3, []float64{3}, true, 0, false},
		{"population vide", 3, nil, true, 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := RankPosition(c.value, c.pop, c.higher)
			if ok != c.ok || (ok && !near(got, c.want)) {
				t.Fatalf("RankPosition = (%v, %v), voulu (%v, %v)", got, ok, c.want, c.ok)
			}
		})
	}
}

// La valeur d'une mesure ne dépend pas de l'ordre de parcours des matchs : la somme est faite dans un ordre
// fixe, au bit près.
func TestSummarize_Deterministe(t *testing.T) {
	mv := matchValues{}
	for i := 0; i < 60; i++ {
		id := string(rune('a'+i%26)) + string(rune('A'+i/26))
		mv[id] = []playerValue{{xuid: "me", value: 0.1 * float64(i*i+1)}, {xuid: "o1", value: 1 / float64(i+3)}, {xuid: "o2", value: float64(i%7) * 0.37}}
	}
	def := MeasureDef{Key: "x", HigherIsBetter: true}
	first := summarize(def, mv, "me")
	for n := 0; n < 100; n++ {
		got := summarize(def, mv, "me")
		if got.value != first.value || got.reference != first.reference || *got.position != *first.position {
			t.Fatalf("résultat instable : %+v contre %+v", got, first)
		}
	}
}
