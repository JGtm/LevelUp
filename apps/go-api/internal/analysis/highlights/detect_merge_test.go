package highlights

import (
	"slices"
	"testing"
)

// detect_merge_test.go — la fusion de deux moments proches d'un même joueur (début à moins de MinSpacingS,
// ou fenêtres qui se chevauchent) : un seul moment, début du premier, fin du dernier, signaux réunis, note la
// plus haute plus le bonus de fusion ; au-delà de MaxMergedS on garde la coupure.

func TestFusion_DeuxMomentsADixSecondes(t *testing.T) {
	in := newMatch()
	kill(&in, pX, e1X, 100)
	kill(&in, pX, e2X, 102)
	kill(&in, pX, e1X, 110) // 8 s après la série : autre enchaînement, début à 10 s du premier
	kill(&in, pX, e2X, 112)
	ms := detect(t, in, pX)
	if len(ms) != 1 {
		t.Fatalf("deux moments à 10 s : un seul moment fusionné attendu, %+v", ms)
	}
	m := ms[0]
	w := DefaultParams().Weights
	if m.Kills != 4 || m.FocusFrame != sec(100) || m.StartFrame != sec(97) || m.EndFrame != sec(114) {
		t.Errorf("fusion = %+v, attendu 4 éliminations, du début du premier (97 s) à la fin du dernier (114 s)", m)
	}
	if want := w.SeriesBase + w.MergeBonus; m.Score != want {
		t.Errorf("note %v, attendu la plus haute (%v) plus le bonus de fusion (%v)", m.Score, w.SeriesBase, w.MergeBonus)
	}
	if m.Kind != KindSeries || !hasSignal(m, SignalSeries) {
		t.Errorf("nature et signaux : %+v", m)
	}
}

func TestFusion_ADouzeSecondesEtPlusLesMomentsRestentSepares(t *testing.T) {
	in := newMatch()
	kill(&in, pX, e1X, 100)
	kill(&in, pX, e2X, 102)
	kill(&in, pX, e1X, 113) // début à 13 s du premier, fenêtres disjointes
	kill(&in, pX, e2X, 115)
	if ms := detect(t, in, pX); len(ms) != 2 {
		t.Fatalf("deux moments à 13 s restent séparés : %+v", ms)
	}
}

func TestFusion_UneFusionTropLongueGardeLaCoupure(t *testing.T) {
	in := newMatch()
	kill(&in, pX, e1X, 100)
	kill(&in, pX, e2X, 102)
	// seconde série de cinq éliminations, début à 9 s : la fenêtre fusionnée (97 s à 119 s) dépasse la borne
	for i, at := range []float64{109, 111, 113, 115, 117} {
		victim := e1X
		if i%2 == 1 {
			victim = e2X
		}
		kill(&in, pX, victim, at)
	}
	ms := detect(t, in, pX)
	if len(ms) != 2 {
		t.Fatalf("fusion au-delà de MaxMergedS : la coupure est gardée, %+v", ms)
	}
	for _, m := range ms {
		if got := float64(m.EndFrame-m.StartFrame) / framesPerSecond; got > DefaultParams().MaxMergedS {
			t.Errorf("moment de %v s", got)
		}
	}
}

func TestFusion_ReunitLesSignauxEtRecalculeLaNature(t *testing.T) {
	in := newMatch()
	farVictims(&in, 55)
	kill(&in, pX, e1X, 100) // tir à 55 m seul
	kill(&in, pX, e2X, 108)
	kill(&in, pX, e1X, 110) // série, 8 s plus tard
	ms := detect(t, in, pX)
	if len(ms) != 1 {
		t.Fatalf("%+v", ms)
	}
	m := ms[0]
	if m.Kind != KindSeries || !hasSignal(m, SignalSeries) || !hasSignal(m, SignalLongShotFar) {
		t.Errorf("signaux réunis attendus (série, tir à 50 m), %+v", m)
	}
	idx := func(s Signal) int { return slices.Index(m.Signals, s) }
	if idx(SignalSeries) > idx(SignalLongShotFar) {
		t.Errorf("signaux hors de l'ordre de force : %v", m.Signals)
	}
}

func TestFusion_LePlafondDeMomentsSAppliqueApresFusion(t *testing.T) {
	in := newMatch()
	// six paires fusionnées (deux séries à 8 s), espacées de 60 s : six moments après fusion, cinq gardés
	for i := 0; i < 6; i++ {
		at := float64(100 + 60*i)
		kill(&in, pX, e1X, at)
		kill(&in, pX, e2X, at+2)
		kill(&in, pX, e1X, at+10)
		kill(&in, pX, e2X, at+12)
	}
	ms := detect(t, in, pX)
	if len(ms) != DefaultParams().MaxMoments {
		t.Fatalf("%d moments, attendu le plafond %d après fusion", len(ms), DefaultParams().MaxMoments)
	}
	for _, m := range ms {
		if m.Kills != 4 {
			t.Errorf("chaque moment est une fusion de 4 éliminations : %+v", m)
		}
	}
}
