package highlights

import (
	"slices"
	"testing"
)

// detect_end_test.go — les signaux de fin de partie (fin de temps, clutch, fin serrée marquée), le bouclier à
// zéro combiné et l'écart très serré, sur des matchs construits (fixture_test.go).

func TestFinDeTemps_ActeDObjectifDansLaDerniereMinute(t *testing.T) {
	in := newMatch()
	// horloge de 12 minutes qui atteint zéro à 720 s, puis une prolongation qui repart
	in.Clock = []ClockSample{{T: 0, Left: 720, Limit: 720}, {T: sec(720), Left: 0, Limit: 720}, {T: sec(721), Left: 60, Limit: 720}}
	in.ScoreActions = []ScoreAction{
		{T: sec(600), XUID: pX, Kind: ObjectiveFlagReturn},
		{T: sec(700), XUID: pX, Kind: ObjectiveFlagReturn},
		{T: sec(740), XUID: pX, Kind: ObjectiveCarrierKill},
	}
	ms := detect(t, in, pX)
	var got []int
	for _, m := range ms {
		if m.Kind != KindEndOfTime {
			t.Errorf("moment %+v : fin de temps attendue", m)
		}
		got = append(got, m.FocusFrame)
	}
	slices.Sort(got)
	if want := []int{sec(700), sec(740)}; !slices.Equal(got, want) {
		t.Fatalf("images des moments %v, attendu %v (le retour à 600 s est hors de la dernière minute)", got, want)
	}
}

func TestFinDeTemps_SansHorlogeChronometree(t *testing.T) {
	in := newMatch() // aucune horloge : pas de fin de temps
	in.ScoreActions = []ScoreAction{{T: sec(700), XUID: pX, Kind: ObjectiveFlagReturn}}
	if ms := detect(t, in, pX); len(ms) != 0 {
		t.Fatalf("un retour de drapeau seul n'est pas un moment hors fin de temps : %+v", ms)
	}
}

// scoreFinDePartie pose un match à 50 points dont la dernière image de score est à 600 s.
func scoreFinDePartie(in *Input, mine, theirs [][2]float64) {
	score(in, 0, mine...)
	score(in, 1, theirs...)
}

func TestFinSerree_Clutch_Egalisation(t *testing.T) {
	in := newMatch()
	scoreFinDePartie(&in, [][2]float64{{500, 44}, {540, 48}, {580, 49}, {600, 50}}, [][2]float64{{500, 45}, {570, 49}})
	kill(&in, pX, e1X, 580) // 48-49 devient 49-49 : égalise
	ms := detect(t, in, pX)
	if len(ms) != 1 || ms[0].Kind != KindClutch || !hasSignal(ms[0], SignalClutch) {
		t.Fatalf("une élimination qui égalise dans la dernière minute d'une partie serrée : clutch, %+v", ms)
	}
	if hasSignal(ms[0], SignalTightFinish) {
		t.Errorf("un clutch ne porte pas en plus le signal de fin serrée : %+v", ms[0].Signals)
	}
}

func TestFinSerree_Clutch_PointDeLaVictoire(t *testing.T) {
	in := newMatch()
	scoreFinDePartie(&in, [][2]float64{{500, 44}, {589, 49}, {590, 50}}, [][2]float64{{500, 46}})
	kill(&in, pX, e1X, 590) // 49-46 devient 50-46 : le dernier point d'une victoire serrée
	ms := detect(t, in, pX)
	if len(ms) != 1 || ms[0].Kind != KindClutch {
		t.Fatalf("le dernier point d'une victoire serrée : clutch, %+v", ms)
	}
}

func TestFinSerree_ActeQuiMarqueSansChangerLIssue(t *testing.T) {
	in := newMatch()
	scoreFinDePartie(&in, [][2]float64{{500, 40}, {580, 41}, {600, 41}}, [][2]float64{{500, 45}, {600, 45}})
	kill(&in, pX, e1X, 580) // 40-45 devient 41-45 : marque, ne change rien à l'issue
	ms := detect(t, in, pX)
	if len(ms) != 1 || ms[0].Kind != KindTightFinish {
		t.Fatalf("un acte qui marque dans la dernière minute à 10 %% d'écart : fin serrée marquée, %+v", ms)
	}
}

func TestFinSerree_EcartTropGrandOuHorsDeLaDerniereMinute(t *testing.T) {
	in := newMatch()
	scoreFinDePartie(&in, [][2]float64{{500, 30}, {580, 31}, {600, 31}}, [][2]float64{{500, 45}, {600, 45}})
	kill(&in, pX, e1X, 580) // 15 points d'écart : pas serré
	if ms := detect(t, in, pX); len(ms) != 0 {
		t.Fatalf("écart de 15 points : aucun moment, %+v", ms)
	}
	in = newMatch()
	scoreFinDePartie(&in, [][2]float64{{200, 40}, {300, 41}, {600, 50}}, [][2]float64{{200, 44}, {600, 46}})
	kill(&in, pX, e1X, 300) // serré mais à 5 minutes de la fin
	if ms := detect(t, in, pX); len(ms) != 0 {
		t.Fatalf("hors de la dernière minute : aucun moment, %+v", ms)
	}
}

func TestFinSerree_UneEliminationQuiNeMarquePasN_EstPasUnActeQuiMarque(t *testing.T) {
	in := newMatch()
	in.KillsScore = false // mode à zones : le score vient du contrôle
	scoreFinDePartie(&in, [][2]float64{{500, 48}, {600, 50}}, [][2]float64{{500, 49}, {600, 49}})
	kill(&in, pX, e1X, 580)
	if ms := detect(t, in, pX); len(ms) != 0 {
		t.Fatalf("une élimination ne marque pas dans ce mode : %+v", ms)
	}
}

func TestBouclierAZero_JamaisSeul(t *testing.T) {
	zero := func(in *Input) {
		in.Vitals = []Vital{{T: 0, Slot: 1, Sh: 1, Hp: 1}, {T: sec(99), Slot: 1, Sh: 0, Hp: 1}}
	}
	// seul : aucun moment
	in := newMatch()
	zero(&in)
	kill(&in, pX, e1X, 100)
	if ms := detect(t, in, pX); len(ms) != 0 {
		t.Fatalf("un bouclier à zéro seul n'est pas un moment : %+v", ms)
	}
	// avec une série : il ajoute son poids
	kill(&in, pX, e2X, 102)
	ms := detect(t, in, pX)
	if len(ms) != 1 || !hasSignal(ms[0], SignalShieldZeroCombo) {
		t.Fatalf("série et bouclier à zéro : combinaison attendue, %+v", ms)
	}
	w := DefaultParams().Weights
	if want := w.SeriesBase + w.ShieldZeroCombo; ms[0].Score != want {
		t.Errorf("note %v, attendu %v", ms[0].Score, want)
	}
	// avec un acte d'objectif qui sécurise, sans autre signal : toujours aucun moment
	in = newMatch()
	zero(&in)
	kill(&in, pX, e1X, 100)
	in.ScoreActions = []ScoreAction{{T: sec(101), XUID: pX, Kind: ObjectiveZoneSecure}}
	if ms := detect(t, in, pX); len(ms) != 0 {
		t.Fatalf("bouclier à zéro et zone sécurisée, sans signal de moment : %+v", ms)
	}
	// avec une médaille d'adresse et une zone sécurisée : la combinaison s'ajoute
	medal(&in, MedalGesture, 100.5)
	ms = detect(t, in, pX)
	if len(ms) != 1 || !hasSignal(ms[0], SignalShieldZeroCombo) {
		t.Fatalf("geste, zone sécurisée et bouclier à zéro : combinaison attendue, %+v", ms)
	}
}

func TestBouclierAZero_UnSurbouclierNEnEstPasUn(t *testing.T) {
	in := newMatch()
	in.Vitals = []Vital{{T: sec(99), Slot: 1, Sh: 1.2, Hp: 1}}
	kill(&in, pX, e1X, 100)
	kill(&in, pX, e2X, 102)
	ms := detect(t, in, pX)
	if len(ms) != 1 || hasSignal(ms[0], SignalShieldZeroCombo) {
		t.Fatalf("un surbouclier n'est pas un bouclier à zéro : %+v", ms)
	}
}

func TestBouclierAZero_LuSurLesPointsDeLaVie(t *testing.T) {
	in := newMatch()
	sh := float32(0)
	in.Tracks[0].Points = []Point{{T: 0, Sh: &sh}, {T: matchEnd}}
	kill(&in, pX, e1X, 100)
	kill(&in, pX, e2X, 102)
	ms := detect(t, in, pX)
	if len(ms) != 1 || !hasSignal(ms[0], SignalShieldZeroCombo) {
		t.Fatalf("à défaut de relevés, le bouclier se lit sur les points : %+v", ms)
	}
}

func TestEcartTresSerre_DepartageSansCreer(t *testing.T) {
	in := newMatch()
	score(&in, 0, [2]float64{50, 20})
	score(&in, 1, [2]float64{50, 21})
	kill(&in, pX, e1X, 100) // écart de 1 sur 50 : très serré, mais l'élimination reste nue
	if ms := detect(t, in, pX); len(ms) != 0 {
		t.Fatalf("l'écart très serré ne crée jamais un moment : %+v", ms)
	}
	kill(&in, pX, e2X, 102)
	ms := detect(t, in, pX)
	if len(ms) != 1 || !hasSignal(ms[0], SignalTightGap) {
		t.Fatalf("série à écart très serré : bonus attendu, %+v", ms)
	}
	w := DefaultParams().Weights
	if want := w.SeriesBase + w.TightGap; ms[0].Score != want {
		t.Errorf("note %v, attendu %v", ms[0].Score, want)
	}
}
