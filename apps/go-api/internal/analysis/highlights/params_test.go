package highlights

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
)

// params_test.go — la table des poids et des seuils : ses valeurs, son ordre et son empreinte.

// empreintes range, par révision du détecteur, l'empreinte de sa table de paramètres. Changer une valeur
// de DefaultParams sans monter Revision (et sans ajouter ici l'empreinte de la nouvelle révision) fait
// rougir TestRevisionTientLesParametres : un fichier de temps forts calculé avec l'ancienne table serait
// pris pour courant. L'empreinte ne voit pas un changement de RÈGLE sans changement de nombre : la
// révision se monte alors à la main.
var empreintes = map[int]string{
	1: "08749de98a5a7f7a",
	2: "210a62c9328b24ae",
	3: "210a62c9328b24ae",
	4: "210a62c9328b24ae", // règle : aucun signal de score sur un score non fiable ; table de classes : porteur du crâne arrêté
}

func empreinteDesParametres() string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%#v", DefaultParams())))
	return hex.EncodeToString(sum[:8])
}

func TestRevisionTientLesParametres(t *testing.T) {
	want, ok := empreintes[Revision]
	if !ok {
		t.Fatalf("Revision = %d : ajouter son empreinte %q à `empreintes`", Revision, empreinteDesParametres())
	}
	if got := empreinteDesParametres(); got != want {
		t.Fatalf("la table de paramètres a changé (empreinte %s, attendue %s pour la révision %d) : monter Revision, "+
			"puis ajouter la nouvelle empreinte à `empreintes`", got, want, Revision)
	}
}

// TestPoidsRangentLesSignauxParPaliers : les poids suivent l'ordre de force de signalOrder (clutch,
// puis série, geste et tir à 50 m, puis objectif, fin de temps et fin serrée, puis précision et tir à
// 30 m), et le départage ne vaut jamais un palier.
func TestPoidsRangentLesSignauxParPaliers(t *testing.T) {
	m := newMatchCtx(Input{}, DefaultParams())
	prev := -1.0
	for i, info := range signalOrder {
		w := m.weightOf(info.signal, 2)
		if w <= 0 {
			t.Errorf("le signal %q n'a pas de poids", info.signal)
		}
		if i > 0 && w > prev {
			t.Errorf("le signal %q (%v) pèse plus que le précédent (%v) : signalOrder doit rester décroissant",
				info.signal, w, prev)
		}
		prev = w
	}
	w := DefaultParams().Weights
	if !(w.Clutch > w.SeriesBase && w.SeriesBase >= w.ObjectiveGesture && w.ObjectiveGesture > w.Precision) {
		t.Errorf("paliers rompus : %+v", w)
	}
	if w.ShieldZeroCombo >= w.Precision || w.TightGap >= w.ShieldZeroCombo {
		t.Errorf("le bouclier combiné et l'écart serré ne font que départager : %+v", w)
	}
}

// TestSerieGagneParElimination : chaque élimination de plus ajoute son poids, jusqu'au plafond.
func TestSerieGagneParElimination(t *testing.T) {
	m := newMatchCtx(Input{}, DefaultParams())
	w := DefaultParams().Weights
	want := map[int]float64{
		2: w.SeriesBase,
		3: w.SeriesBase + w.SeriesPerExtraKill,
		5: w.SeriesBase + 3*w.SeriesPerExtraKill,
		9: w.SeriesBase + float64(w.SeriesMaxExtraKills)*w.SeriesPerExtraKill,
	}
	for kills, score := range want {
		if got := m.weightOf(SignalSeries, kills); got != score {
			t.Errorf("série de %d : %v, attendu %v", kills, got, score)
		}
	}
}

// TestChaqueSignalDeMomentDesigneUneNature : aucune nature n'est perdue, et la table ne répète pas un signal.
func TestChaqueSignalDeMomentDesigneUneNature(t *testing.T) {
	seen := map[Signal]bool{}
	kinds := map[Kind]bool{}
	for _, info := range signalOrder {
		if seen[info.signal] {
			t.Errorf("signal %q répété", info.signal)
		}
		seen[info.signal] = true
		kinds[info.kind] = true
	}
	if len(kinds) != 8 {
		t.Errorf("%d natures de moment, attendu 8 : %v", len(kinds), kinds)
	}
}

// TestFusionEstNommee : la fusion a son bonus et sa borne dans la table, positifs ; le bonus ne vaut jamais un
// palier de signal.
func TestFusionEstNommee(t *testing.T) {
	p := DefaultParams()
	if p.Weights.MergeBonus <= 0 || p.MaxMergedS <= p.PreMarginS+p.PostMarginS || p.MinSpacingS <= 0 {
		t.Errorf("fusion mal réglée : bonus %v, borne %v s, écart %v s", p.Weights.MergeBonus, p.MaxMergedS, p.MinSpacingS)
	}
	if p.Weights.MergeBonus >= p.Weights.Precision {
		t.Errorf("le bonus de fusion (%v) ne doit pas valoir un signal (%v)", p.Weights.MergeBonus, p.Weights.Precision)
	}
}
