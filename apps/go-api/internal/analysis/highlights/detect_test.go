package highlights

import (
	"slices"
	"testing"
)

// detect_test.go — les règles du détecteur sur des matchs construits à la main (fixture_test.go).

func TestSerie_DeuxEliminationsRapprochees(t *testing.T) {
	in := newMatch()
	kill(&in, pX, e1X, 100)
	kill(&in, pX, e2X, 103)
	ms := detect(t, in, pX)
	if len(ms) != 1 {
		t.Fatalf("%d moments, attendu 1 : %+v", len(ms), ms)
	}
	m := ms[0]
	if m.Kind != KindSeries || m.Kills != 2 || !hasSignal(m, SignalSeries) {
		t.Errorf("moment = %+v, attendu une série de 2 éliminations", m)
	}
	if m.Rank != 1 || m.FocusFrame != sec(100) {
		t.Errorf("rang %d, image du premier acte %d, attendu 1 et %d", m.Rank, m.FocusFrame, sec(100))
	}
	if got, want := m.Score, DefaultParams().Weights.SeriesBase; got != want {
		t.Errorf("note %v, attendu %v", got, want)
	}
}

func TestSerie_UneMortAuMilieuLaCoupe(t *testing.T) {
	in := newMatch()
	kill(&in, pX, e1X, 100)
	death(&in, pX, 101)
	kill(&in, pX, e2X, 103)
	if ms := detect(t, in, pX); len(ms) != 0 {
		t.Fatalf("une mort entre deux éliminations coupe la série : %+v", ms)
	}
}

func TestSerie_UneEliminationSeuleNeFaitPasUnMoment(t *testing.T) {
	in := newMatch()
	kill(&in, pX, e1X, 100)
	if ms := detect(t, in, pX); len(ms) != 0 {
		t.Fatalf("une élimination nue à 10 m ne fait jamais un moment : %+v", ms)
	}
}

func TestSerie_EcartTropGrand(t *testing.T) {
	in := newMatch()
	kill(&in, pX, e1X, 100)
	kill(&in, pX, e2X, 107)
	if ms := detect(t, in, pX); len(ms) != 0 {
		t.Fatalf("7 s séparent deux éliminations de valeur ordinaire : pas de série, %+v", ms)
	}
}

// Un tir de valeur (60 m : 10 + 22 = 32, au-delà de ActValueMid) rallonge l'écart toléré de 6 à 7,5 s.
func TestSerie_UnActeDeValeurRallongeLEcart(t *testing.T) {
	in := newMatch()
	farVictims(&in, 65)
	kill(&in, pX, e1X, 100)
	kill(&in, pX, e2X, 107)
	ms := detect(t, in, pX)
	if len(ms) != 1 || ms[0].Kills != 2 || !hasSignal(ms[0], SignalSeries) {
		t.Fatalf("7 s après un tir à 65 m : une seule série de 2, %+v", ms)
	}
}

func TestSerie_FinDeManche(t *testing.T) {
	in := newMatch()
	// l'horloge de manche remonte entre les deux éliminations : une manche s'ouvre
	in.Clock = []ClockSample{{T: 0, Left: 300, Limit: 300}, {T: sec(100.5), Left: 120, Limit: 300}, {T: sec(101.5), Left: 300, Limit: 300}}
	kill(&in, pX, e1X, 101)
	kill(&in, pX, e2X, 102)
	if ms := detect(t, in, pX); len(ms) != 0 {
		t.Fatalf("aucun enchaînement ne traverse l'ouverture d'une manche : %+v", ms)
	}
	// sans saut d'horloge, les mêmes éliminations font une série
	in.Clock = nil
	if ms := detect(t, in, pX); len(ms) != 1 {
		t.Fatalf("sans manche entre elles : une série, %+v", ms)
	}
}

// Une horloge sans limite (modes à zones) compte le temps écoulé : elle monte sans cesse, et n'ouvre aucune manche.
func TestSerie_HorlogeQuiMonteNeCoupePas(t *testing.T) {
	in := newMatch()
	in.Clock = []ClockSample{{T: 0, Left: 0}, {T: sec(50), Left: 50}, {T: sec(101), Left: 101}, {T: sec(150), Left: 150}}
	kill(&in, pX, e1X, 100)
	kill(&in, pX, e2X, 102)
	if ms := detect(t, in, pX); len(ms) != 1 {
		t.Fatalf("une horloge qui monte ne coupe aucun enchaînement : %+v", ms)
	}
}

func TestSerie_EliminationDUnCoequipierNeCompteJamais(t *testing.T) {
	in := newMatch()
	kill(&in, pX, mateX, 100)
	kill(&in, pX, mateX, 102)
	if ms := detect(t, in, pX); len(ms) != 0 {
		t.Fatalf("tuer son coéquipier n'est pas un acte : %+v", ms)
	}
}

func TestSerie_VictimeNonNommeeCompte(t *testing.T) {
	in := newMatch()
	kill(&in, pX, "", 100)
	kill(&in, pX, "", 102)
	ms := detect(t, in, pX)
	if len(ms) != 1 || ms[0].Kills != 2 {
		t.Fatalf("deux éliminations sans victime nommée font une série, sans distance : %+v", ms)
	}
}

func TestTirLointain(t *testing.T) {
	cas := []struct {
		name   string
		meters float64
		signal Signal
		none   bool
	}{
		{"proche", 29, "", true},
		{"trente", 30, SignalLongShot, false},
		{"cinquante", 50, SignalLongShotFar, false},
	}
	for _, c := range cas {
		t.Run(c.name, func(t *testing.T) {
			in := newMatch()
			farVictims(&in, c.meters)
			kill(&in, pX, e1X, 100)
			ms := detect(t, in, pX)
			if c.none {
				if len(ms) != 0 {
					t.Fatalf("%v m : aucun moment attendu, %+v", c.meters, ms)
				}
				return
			}
			if len(ms) != 1 || ms[0].Kind != KindLongShot || !hasSignal(ms[0], c.signal) {
				t.Fatalf("%v m : tir lointain attendu (%s), %+v", c.meters, c.signal, ms)
			}
		})
	}
}

func TestTirLointain_VictimeNonNommeeNEstPasMesuree(t *testing.T) {
	in := newMatch()
	farVictims(&in, 80)
	kill(&in, pX, "", 100)
	if ms := detect(t, in, pX); len(ms) != 0 {
		t.Fatalf("sans victime nommée la distance n'est pas mesurée : pas un tir lointain, %+v", ms)
	}
}

func TestPrecision_ArmeDeRangSniper(t *testing.T) {
	in := newMatch()
	in.PrecisionWeapons = map[string]bool{"snp": true}
	in.Damage = []Damage{{T: sec(99), By: 1, Slot: 3, Weapon: "snp"}}
	kill(&in, pX, e1X, 100)
	ms := detect(t, in, pX)
	if len(ms) != 1 || ms[0].Kind != KindPrecision {
		t.Fatalf("une élimination à l'arme de précision : moment de précision, %+v", ms)
	}
	// le dernier tir est trop ancien : l'arme n'est pas lue
	in.Damage = []Damage{{T: sec(96), By: 1, Slot: 3, Weapon: "snp"}}
	if ms := detect(t, in, pX); len(ms) != 0 {
		t.Fatalf("un tir à plus de 2 s de l'élimination n'est pas son arme : %+v", ms)
	}
	// une arme hors de la table n'est pas de précision
	in.Damage = []Damage{{T: sec(99), By: 1, Slot: 3, Weapon: "ar"}}
	if ms := detect(t, in, pX); len(ms) != 0 {
		t.Fatalf("arme sans rang de précision : %+v", ms)
	}
}

func TestPrecision_ArmeLueParLesCoups(t *testing.T) {
	in := newMatch()
	in.PrecisionWeapons = map[string]bool{"snp": true}
	in.Hits = []Hit{{T: sec(99.5), Shooter: pX, Victim: e1X, Weapon: "snp"}}
	kill(&in, pX, e1X, 100)
	if ms := detect(t, in, pX); len(ms) != 1 || ms[0].Kind != KindPrecision {
		t.Fatalf("l'arme se lit aussi sur les coups touchés : %+v", ms)
	}
}

func TestMedailles(t *testing.T) {
	cas := []struct {
		name  string
		flags MedalFlags
		at    float64
		kind  Kind
	}{
		{"geste", MedalGesture, 100.5, KindGesture},
		{"precision", MedalPrecision, 100.5, KindPrecision},
		{"objectif", MedalObjective, 101, KindObjective},
		{"geste_apres_la_marge", MedalGesture, 103, ""},
		{"serie_seule", MedalSeries, 100.5, ""},
		{"cumul_ou_reaction", 0, 100.5, ""},
	}
	for _, c := range cas {
		t.Run(c.name, func(t *testing.T) {
			in := newMatch()
			kill(&in, pX, e1X, 100)
			medal(&in, c.flags, c.at)
			ms := detect(t, in, pX)
			if c.kind == "" {
				if len(ms) != 0 {
					t.Fatalf("aucun moment attendu, %+v", ms)
				}
				return
			}
			if len(ms) != 1 || ms[0].Kind != c.kind {
				t.Fatalf("nature %q attendue, %+v", c.kind, ms)
			}
		})
	}
}

func TestBornes_MargesMortEtDepart(t *testing.T) {
	in := newMatch()
	in.ClockOffsetMs = 500
	kill(&in, pX, e1X, 100)
	kill(&in, pX, e2X, 103)
	m := detect(t, in, pX)[0]
	if m.StartFrame != sec(97) || m.EndFrame != sec(105) {
		t.Errorf("fenêtre %d..%d, attendu 3 s avant le premier acte et 2 s après le dernier : %d..%d",
			m.StartFrame, m.EndFrame, sec(97), sec(105))
	}
	if m.StartMs != int64(sec(97))*100+500 || m.EndMs != int64(sec(105))*100+500 {
		t.Errorf("horloge %d..%d : le décalage de l'horloge s'ajoute", m.StartMs, m.EndMs)
	}

	// la mort du joueur coupe la fenêtre
	in = newMatch()
	kill(&in, pX, e1X, 100)
	kill(&in, pX, e2X, 103)
	death(&in, pX, 104)
	if m := detect(t, in, pX)[0]; m.EndFrame != sec(104) {
		t.Errorf("fin %d, attendu la mort à %d", m.EndFrame, sec(104))
	}

	// le départ du joueur la coupe aussi
	in = newMatch()
	in.Roster[0].Presence = []Interval{{0, sec(103.5)}}
	kill(&in, pX, e1X, 100)
	kill(&in, pX, e2X, 103)
	if m := detect(t, in, pX)[0]; m.EndFrame != sec(103.5) {
		t.Errorf("fin %d, attendu le départ à %d", m.EndFrame, sec(103.5))
	}

	// le début de la partie borne la marge d'avant
	in = newMatch()
	kill(&in, pX, e1X, 1)
	kill(&in, pX, e2X, 2)
	if m := detect(t, in, pX)[0]; m.StartFrame != 0 {
		t.Errorf("début %d, attendu 0", m.StartFrame)
	}
}

func TestSelection_PlafondRangEtSansRemplissage(t *testing.T) {
	in := newMatch()
	for i := 0; i < 8; i++ {
		at := float64(100 + 60*i)
		kill(&in, pX, e1X, at)
		kill(&in, pX, e2X, at+2)
	}
	ms := detect(t, in, pX)
	if len(ms) != DefaultParams().MaxMoments {
		t.Fatalf("%d moments, attendu le plafond de %d", len(ms), DefaultParams().MaxMoments)
	}
	for i, m := range ms {
		if m.Rank != i+1 {
			t.Errorf("rang %d à la place %d", m.Rank, i)
		}
		if i > 0 && m.Score > ms[i-1].Score {
			t.Errorf("moments non classés : %v après %v", m.Score, ms[i-1].Score)
		}
	}
	// à égalité de note, le plus ancien d'abord
	if ms[0].FocusFrame != sec(100) {
		t.Errorf("premier moment à l'image %d, attendu %d", ms[0].FocusFrame, sec(100))
	}

	// peu d'enchaînements notables : pas de remplissage
	in = newMatch()
	kill(&in, pX, e1X, 100)
	kill(&in, pX, e2X, 102)
	kill(&in, pX, e1X, 300) // seule
	if ms := detect(t, in, pX); len(ms) != 1 {
		t.Fatalf("%d moments, attendu 1 sans remplissage : %+v", len(ms), ms)
	}
}

func TestChaqueJoueurALesSiens(t *testing.T) {
	in := newMatch()
	kill(&in, pX, e1X, 100)
	kill(&in, pX, e2X, 102)
	kill(&in, mateX, e1X, 300)
	kill(&in, mateX, e2X, 302)
	kill(&in, e1X, pX, 400) // e1 : une élimination seule
	res := Detect(in, DefaultParams())
	if len(res) != 4 {
		t.Fatalf("%d joueurs, attendu les 4 joueurs nommés : %+v", len(res), res)
	}
	byX := map[string][]Moment{}
	for _, pm := range res {
		byX[pm.XUID] = pm.Moments
	}
	if len(byX[pX]) != 1 || len(byX[mateX]) != 1 || len(byX[e2X]) != 0 {
		t.Errorf("moments par joueur : %+v", byX)
	}
	if !slices.IsSortedFunc(res, func(a, b PlayerMoments) int {
		switch {
		case a.XUID < b.XUID:
			return -1
		case a.XUID > b.XUID:
			return 1
		}
		return 0
	}) {
		t.Errorf("joueurs non triés par xuid : %+v", res)
	}
}

func TestEntreeVideEtBots(t *testing.T) {
	if got := Detect(Input{}, DefaultParams()); len(got) != 0 {
		t.Fatalf("entrée vide : %+v", got)
	}
	in := newMatch()
	kill(&in, "", e1X, 100) // un bot n'a pas de xuid
	kill(&in, "", e2X, 102)
	for _, pm := range Detect(in, DefaultParams()) {
		if pm.XUID == "" {
			t.Fatalf("un bot n'a pas de moments : %+v", pm)
		}
	}
}

func TestEntreeNonModifiee(t *testing.T) {
	in := newMatch()
	in.Tracks[0].Points = []Point{{T: 50}, {T: 10}, {T: 30}}
	kill(&in, pX, e1X, 100)
	Detect(in, DefaultParams())
	if in.Tracks[0].Points[0].T != 50 || in.Tracks[0].Points[1].T != 10 {
		t.Fatalf("le détecteur a réordonné les points de l'appelant : %+v", in.Tracks[0].Points)
	}
}
