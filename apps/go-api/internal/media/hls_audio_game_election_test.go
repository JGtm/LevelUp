package media

import "testing"

// comp résume une composante telle que la mesure `--analyze` la rapporte : part dans le
// mix complet, activité (non muette), niveau fort (90e centile, dB) et taux de silence.
type comp struct {
	share   float64
	active  bool
	p90     float64
	silence float64
}

// electInput assemble les entrées de electGameComponent depuis des composantes.
func electInput(cs []comp) (fullMixDecision, []float64) {
	dec := fullMixDecision{}
	silence := make([]float64, len(cs))
	for i, c := range cs {
		dec.Shares = append(dec.Shares, c.share)
		dec.Active = append(dec.Active, c.active)
		dec.P90 = append(dec.P90, c.p90)
		silence[i] = c.silence
	}
	return dec, silence
}

// TestElectGameComponent : cas tirés de la mesure des sources du poste
// (`migrate-hls-audio --analyze`) puis cas synthétiques. Une ligne = un clip multipiste
// détecté full-mix ; composantes dans l'ordre 0:a:1, 0:a:2, ... Les cas « ancienne
// règle = 3 » sont ceux où la composante la plus continue était muette.
func TestElectGameComponent(t *testing.T) {
	cases := []struct {
		name   string
		titles []string
		comps  []comp
		want   int
	}{
		// Mesures réelles.
		{"clip 2026-07-03 : voix intermittente forte, jeu continu", nil,
			[]comp{{0.166, true, -30.4, 0.01}, {0.001, true, -23.7, 0.79}, {0.715, true, -30.3, 0.79}}, 1},
		{"clip 2026-07-23 (22-08) : jeu à 15 % du mix", nil,
			[]comp{{0.150, true, -31.3, 0.11}, {0.000, true, -48.1, 0.86}, {0.774, true, -26.5, 0.55}}, 1},
		{"clip 2026-07-24 (21-43) : piste muette parfaitement continue (ancienne règle : 3)", nil,
			[]comp{{0.162, true, -35.8, 0.06}, {0.000, true, -38.2, 0.86}, {0.782, false, -91.0, 0.00}}, 1},
		{"clip 2026-07-28 : piste muette à égalité de continuité", nil,
			[]comp{{0.533, true, -31.4, 0.00}, {0.000, true, -22.8, 0.80}, {0.436, false, -91.0, 0.00}}, 1},
		{"clip 2026-08-27 : jeu à 14 % et 21 dB sous la voix", nil,
			[]comp{{0.138, true, -33.6, 0.12}, {0.004, true, -12.9, 0.65}, {0.831, true, -30.0, 0.77}}, 1},
		{"clip 2026-09-01 (21-46) : jeu à 11 %, voix à 85 %", nil,
			[]comp{{0.112, true, -33.9, 0.02}, {0.004, true, -18.5, 0.77}, {0.847, true, -24.9, 0.74}}, 1},
		{"clip 2026-09-01 (22-54) : piste 3 presque muette élue à tort (ancienne règle : 3)", nil,
			[]comp{{0.715, true, -28.6, 0.18}, {0.005, true, -19.5, 0.65}, {0.175, false, -71.0, 0.00}}, 1},
		{"solo : une seule composante porte le mix", nil,
			[]comp{{0.998, true, -10.4, 0.03}, {0.000, false, -91.0, 0.00}, {0.000, false, -91.0, 0.00}}, 1},

		// Garde de niveau relatif : une piste quasi muette au-dessus du seuil absolu
		// d'activité (-70 dB) reste écartée.
		{"piste à -69 dB, active au sens absolu, écartée par le niveau relatif", nil,
			[]comp{{0.715, true, -28.6, 0.18}, {0.005, true, -19.5, 0.65}, {0.175, true, -69.0, 0.00}}, 1},
		{"candidate à 29 dB sous la plus forte : gardée", nil,
			[]comp{{0.60, true, -20.0, 0.50}, {0.30, true, -49.0, 0.02}}, 2},
		{"candidate à 31 dB sous la plus forte : écartée", nil,
			[]comp{{0.60, true, -20.0, 0.50}, {0.30, true, -51.0, 0.02}}, 1},

		// Le jeu n'est pas la première composante : l'élection reste acoustique.
		{"jeu en 2e position, voix intermittente en 1re", nil,
			[]comp{{0.20, true, -30.0, 0.55}, {0.75, true, -25.0, 0.04}}, 2},
		{"jeu en 3e position, composante 1 hors mix", nil,
			[]comp{{0.004, true, -30.0, 0.02}, {0.30, true, -28.0, 0.70}, {0.60, true, -25.0, 0.05}}, 3},

		// Titre de piste OBS : prioritaire, même contre la continuité et la part.
		{"titre « game » en 2e composante", []string{"", "game", ""},
			[]comp{{0.60, true, -20.0, 0.01}, {0.05, true, -30.0, 0.50}, {0.30, true, -25.0, 0.02}}, 2},
		{"titre « jeu » en 1re composante, composante muette plus continue", []string{"Jeu", "", ""},
			[]comp{{0.30, true, -30.0, 0.40}, {0.10, true, -25.0, 0.30}, {0.50, false, -91.0, 0.00}}, 1},

		// Égalité de continuité : première composante candidate (convention positionnelle).
		{"deux candidates aussi continues : la première", nil,
			[]comp{{0.40, true, -25.0, 0.10}, {0.50, true, -25.0, 0.12}}, 1},
		{"égalité entre 2 et 3, la 1re hors mix : la première candidate", nil,
			[]comp{{0.00, true, -25.0, 0.80}, {0.45, true, -25.0, 0.10}, {0.50, true, -25.0, 0.12}}, 2},

		// Aucune candidate : convention positionnelle.
		{"aucune composante ne pèse : convention", nil,
			[]comp{{0.01, true, -25.0, 0.30}, {0.02, true, -25.0, 0.10}}, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dec, silence := electInput(tc.comps)
			if got := electGameComponent(tc.titles, dec, silence); got != tc.want {
				t.Errorf("electGameComponent = %d, want %d", got, tc.want)
			}
		})
	}
}
