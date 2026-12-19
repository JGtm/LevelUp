package highlights

import "testing"

// detect_untrusted_test.go : sur un film dont l'origine n'est pas résolue, le calque de score est décalé d'un
// écart inconnu ; aucun signal de score ne s'y lit.

// matchUntrusted pose un match sans origine de score établie, dont le score donnerait un clutch, une fin
// serrée et un écart très serré sur le joueur "p".
func matchUntrusted() Input {
	in := newMatch()
	in.ScoreUntrusted = true
	scoreFinDePartie(&in, [][2]float64{{500, 44}, {540, 48}, {580, 49}, {600, 50}}, [][2]float64{{500, 45}, {570, 49}})
	kill(&in, pX, e1X, 580)
	return in
}

func TestScoreNonFiable_AucunSignalDeScore(t *testing.T) {
	ms := detect(t, matchUntrusted(), pX)
	for _, m := range ms {
		for _, s := range []Signal{SignalClutch, SignalTightFinish, SignalTightGap, SignalEndOfTime} {
			if hasSignal(m, s) {
				t.Errorf("signal %q lu sur un score non fiable : %+v", s, m)
			}
		}
	}
	if len(ms) != 0 {
		t.Fatalf("une élimination seule sur score non fiable ne fait pas un moment : %+v", ms)
	}
}

func TestScoreNonFiable_EcartTresSerreNeDepartagePas(t *testing.T) {
	in := newMatch()
	in.ScoreUntrusted = true
	score(&in, 0, [2]float64{50, 20})
	score(&in, 1, [2]float64{50, 21})
	kill(&in, pX, e1X, 100)
	kill(&in, pX, e2X, 102)
	ms := detect(t, in, pX)
	if len(ms) != 1 || hasSignal(ms[0], SignalTightGap) {
		t.Fatalf("une série reste un moment, sans bonus d'écart serré : %+v", ms)
	}
}

func TestScoreNonFiable_LesSignauxSansScoreRestent(t *testing.T) {
	in := newMatch()
	in.ScoreUntrusted = true
	kill(&in, pX, e1X, 100)
	kill(&in, pX, e2X, 102)
	if ms := detect(t, in, pX); len(ms) != 1 || ms[0].Kind != KindSeries {
		t.Fatalf("la série ne lit pas le score : %+v", ms)
	}
}
