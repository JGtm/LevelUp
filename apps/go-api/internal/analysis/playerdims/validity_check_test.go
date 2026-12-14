package playerdims

import (
	"fmt"
	"math"
	"testing"
	"time"
)

var validityT0 = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

// players joueurs de n matchs : la valeur d'un joueur est base(joueur) + bruit(match), gagnée ou perdue en
// alternance ; liftWin ajoute cet écart aux matchs gagnés.
func series(players, n int, base func(p int) float64, noise func(p, i int) float64, liftWin func(p int) float64) []ValiditySample {
	var out []ValiditySample
	for p := 0; p < players; p++ {
		for i := 0; i < n; i++ {
			o := OutcomeLoss
			v := base(p) + noise(p, i)
			if i%3 != 0 {
				o = OutcomeWin
				v += liftWin(p)
			}
			out = append(out, ValiditySample{
				XUID: fmt.Sprintf("p%d", p), MatchID: fmt.Sprintf("m%d-%d", p, i),
				StartedAt: validityT0.Add(time.Duration(i) * time.Hour), Value: v, Outcome: o,
			})
		}
	}
	return out
}

func smallNoise(p, i int) float64 { return 0.01 * float64((p*7+i*13)%5) }

func TestCheckValidity_MesureFidelEtLieeAuResultatGardee(t *testing.T) {
	rep := CheckValidity("k", series(8, 40, func(p int) float64 { return float64(p) }, smallNoise,
		func(int) float64 { return 0.5 }))
	if !rep.Kept || rep.ParityPlayers != 8 || rep.ParityCorrelation < 0.9 || rep.GapSign() != 1 || rep.OutcomePlayers != 8 {
		t.Fatalf("rapport = %+v, attendu gardée (corrélation forte, écart positif chez les 8 joueurs)", rep)
	}
	if rep.PooledGap <= 0 {
		t.Errorf("écart global = %v, attendu positif", rep.PooledGap)
	}
}

func TestCheckValidity_BruitPurEcarte(t *testing.T) {
	// Même niveau pour tous les joueurs, valeurs sans structure : aucune fidélité.
	noise := func(p, i int) float64 { return float64((p*31+i*17+p*i)%11) / 11 }
	rep := CheckValidity("k", series(8, 40, func(int) float64 { return 0 }, noise, func(int) float64 { return 0 }))
	if rep.Kept {
		t.Fatalf("une mesure sans structure ne doit pas être gardée : %+v", rep)
	}
	if rep.ParityCorrelation >= ParityCorrelationMin && rep.GapSign() != 0 {
		t.Errorf("ni la corrélation (%v) ni le signe (%d) ne devraient passer", rep.ParityCorrelation, rep.GapSign())
	}
}

func TestCheckValidity_SigneQuiChangeEcarte(t *testing.T) {
	lift := func(p int) float64 {
		if p%2 == 0 {
			return 0.5
		}
		return -0.5
	}
	rep := CheckValidity("k", series(8, 40, func(p int) float64 { return float64(p) }, smallNoise, lift))
	if rep.Kept || rep.GapSign() != 0 || rep.PositiveGaps == 0 || rep.NegativeGaps == 0 {
		t.Fatalf("rapport = %+v, attendu écartée pour un signe qui change", rep)
	}
}

func TestCheckValidity_PeuDeJoueursOuDeMatchsEcarte(t *testing.T) {
	rep := CheckValidity("k", series(2, 40, func(p int) float64 { return float64(p) }, smallNoise, func(int) float64 { return 0.5 }))
	if rep.Kept || len(rep.Reasons) != 2 {
		t.Fatalf("deux joueurs seulement : rapport = %+v, attendu écartée pour les deux épreuves", rep)
	}
	rep = CheckValidity("k", series(8, MinMatchesPerMeasure-1, func(p int) float64 { return float64(p) }, smallNoise, func(int) float64 { return 0.5 }))
	if rep.Kept || rep.ParityPlayers != 0 {
		t.Fatalf("sous %d matchs : aucun joueur compté, reçu %+v", MinMatchesPerMeasure, rep)
	}
	if CheckValidity("k", nil).Kept {
		t.Fatal("aucune observation : jamais gardée")
	}
}

func TestPearson(t *testing.T) {
	if got := pearson([]float64{1, 2, 3}, []float64{2, 4, 6}); math.Abs(got-1) > 1e-12 {
		t.Errorf("pearson parfaite = %v", got)
	}
	if got := pearson([]float64{1, 2, 3}, []float64{3, 2, 1}); math.Abs(got+1) > 1e-12 {
		t.Errorf("pearson inverse = %v", got)
	}
	if pearson([]float64{1, 1, 1}, []float64{1, 2, 3}) != 0 || pearson([]float64{1}, []float64{1}) != 0 {
		t.Error("série constante ou trop courte : zéro")
	}
}
