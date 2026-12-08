package highlights

import (
	"math"
	"slices"
	"testing"

	"levelup/go-api/internal/analysis/gameunits"
)

// moment_acts_test.go — l'identité d'un moment, la liste de ses actes, et le rapprochement d'une fenêtre.

const testMatchID = "match-test"

// seriesMatch : "p" enchaîne deux éliminations à 100 s et 102 s, puis une autre série à 300 s.
func seriesMatch() Input {
	in := newMatch()
	in.MatchID = testMatchID
	kill(&in, pX, e1X, 100)
	kill(&in, pX, e2X, 102)
	kill(&in, pX, e1X, 300)
	kill(&in, pX, e2X, 302)
	return in
}

// playerOf rend les moments de `xuid`.
func playerOf(t *testing.T, in Input, p Params, xuid string) PlayerMoments {
	t.Helper()
	for _, pm := range Detect(in, p) {
		if pm.XUID == xuid {
			return pm
		}
	}
	t.Fatalf("joueur %q absent du résultat", xuid)
	return PlayerMoments{}
}

func idsOf(ms []Moment) []string {
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = m.ID
	}
	return out
}

func TestIdentite_SurvitAUnRecalculDontLesBornesChangent(t *testing.T) {
	in := seriesMatch()
	before := playerOf(t, in, DefaultParams(), pX)
	p := DefaultParams()
	p.PreMarginS += 1.5
	p.PostMarginS += 1.5
	after := playerOf(t, in, p, pX)
	if len(before.Moments) != 2 || len(after.Moments) != 2 {
		t.Fatalf("deux moments attendus : %d puis %d", len(before.Moments), len(after.Moments))
	}
	if !slices.Equal(idsOf(before.Moments), idsOf(after.Moments)) {
		t.Errorf("identités %v puis %v : elles doivent survivre à un changement de bornes", idsOf(before.Moments), idsOf(after.Moments))
	}
	if before.Moments[0].StartFrame == after.Moments[0].StartFrame {
		t.Error("le test ne change aucune borne")
	}
}

func TestIdentite_IndependanteDuRangDeLaNoteEtDeLHorloge(t *testing.T) {
	in := seriesMatch()
	base := idsOf(detect(t, in, pX))
	// un acte de plus dans le premier moment le fait gagner en note, donc changer de rang
	kill(&in, pX, e1X, 104)
	got := detect(t, in, pX)
	if got[0].Rank != 1 || got[0].Kills != 3 {
		t.Fatalf("le premier moment devait peser plus : %+v", got)
	}
	// un coup d'envoi lu plus tard décale l'horloge, pas l'axe des images
	in.ClockOffsetMs = 7777
	shifted := detect(t, in, pX)
	if shifted[0].StartMs == got[0].StartMs {
		t.Fatal("le test ne décale pas l'horloge")
	}
	if !slices.Equal(idsOf(got), idsOf(shifted)) {
		t.Errorf("l'horloge change l'identité : %v puis %v", idsOf(got), idsOf(shifted))
	}
	if !slices.Contains(idsOf(got), base[0]) || !slices.Contains(idsOf(got), base[1]) {
		t.Errorf("les deux moments gardent leur identité malgré l'acte ajouté : %v puis %v", base, idsOf(got))
	}
}

func TestIdentite_DeuxMomentsDifferents(t *testing.T) {
	in := seriesMatch()
	ids := idsOf(detect(t, in, pX))
	if len(ids) != 2 || ids[0] == ids[1] || ids[0] == "" {
		t.Fatalf("deux moments d'un joueur, deux identités : %v", ids)
	}
	// même instant chez un autre joueur : autre identité
	in2 := newMatch()
	in2.MatchID = testMatchID
	for _, killer := range []string{pX, mateX} {
		kill(&in2, killer, e1X, 100)
		kill(&in2, killer, e2X, 102)
	}
	p, mate := detect(t, in2, pX)[0].ID, detect(t, in2, mateX)[0].ID
	if p == mate {
		t.Error("deux joueurs au même instant ont la même identité")
	}
	// même joueur, même instant, autre match
	in2.MatchID = "autre-match"
	if detect(t, in2, pX)[0].ID == p {
		t.Error("deux matchs ont la même identité pour le même joueur et le même instant")
	}
}

func TestIdentite_ActDAncrageLePlusFort(t *testing.T) {
	// le tir à 60 m (second acte) vaut plus qu'une élimination simple : il ancre le moment, donc une élimination
	// de plus AVANT lui, que le moment absorbe, ne change pas son identité
	build := func(extraFirst bool) Input {
		in := newMatch()
		in.MatchID = testMatchID
		for i := range in.Tracks {
			if in.Tracks[i].XUID == e2X {
				for j := range in.Tracks[i].Points {
					in.Tracks[i].Points[j].X = float32(gameunits.MetersToUnits(60))
				}
			}
		}
		if extraFirst {
			kill(&in, pX, e1X, 98.5)
		}
		kill(&in, pX, e1X, 100)
		kill(&in, pX, e2X, 102)
		return in
	}
	alone, grown := detect(t, build(false), pX), detect(t, build(true), pX)
	if len(alone) != 1 || len(grown) != 1 || grown[0].Kills != alone[0].Kills+1 || grown[0].FocusFrame >= alone[0].FocusFrame {
		t.Fatalf("le moment devait absorber l'acte de plus : %+v puis %+v", alone, grown)
	}
	if alone[0].ID != grown[0].ID {
		t.Error("l'acte le plus fort ancre le moment : l'identité ne bouge pas quand un acte plus faible s'ajoute avant lui")
	}
}

func TestActes_ListeInstantTypeArmeVictimeDistanceMedailles(t *testing.T) {
	in := newMatch()
	in.MatchID = testMatchID
	kill(&in, pX, e1X, 100)
	kill(&in, pX, e2X, 102)
	in.Hits = []Hit{
		{T: sec(99.8), Shooter: pX, Victim: e1X, Weapon: "arme_a"},
		{T: sec(101.8), Shooter: pX, Victim: e2X, Weapon: "arme_b"},
	}
	in.Medals = []Medal{
		{T: sec(102.2), XUID: pX, Name: "Double Kill", Flags: MedalSeries},
		{T: sec(100.4), XUID: pX, Name: "Snipe", Flags: MedalPrecision},
		{T: sec(100.4), XUID: mateX, Name: "Autre joueur", Flags: MedalGesture},
		{T: sec(200), XUID: pX, Name: "Hors fenêtre", Flags: MedalGesture},
		{T: sec(101), XUID: pX, Flags: MedalGesture}, // sans nom : jamais listée
	}
	ms := detect(t, in, pX)
	if len(ms) != 1 || len(ms[0].Acts) != 2 {
		t.Fatalf("un moment de deux actes attendu : %+v", ms)
	}
	a, b := ms[0].Acts[0], ms[0].Acts[1]
	if a.Frame != sec(100) || a.Ms != int64(sec(100))*100 || a.Type != ActTypeKill || a.Weapon != "arme_a" ||
		a.Victim != e1X || a.DistanceM != 10 || !slices.Equal(a.Medals, []string{"Snipe"}) {
		t.Errorf("premier acte : %+v", a)
	}
	if b.Frame != sec(102) || b.Weapon != "arme_b" || b.Victim != e2X || !slices.Equal(b.Medals, []string{"Double Kill"}) {
		t.Errorf("second acte : %+v", b)
	}
}

func TestActes_ArmeEtDistanceAbsentesQuandLaVictimeNEstPasNommee(t *testing.T) {
	in := newMatch()
	kill(&in, pX, "", 100)
	kill(&in, pX, "", 102)
	acts := detect(t, in, pX)[0].Acts
	for _, a := range acts {
		if a.Victim != "" || a.Weapon != "" || a.DistanceM != 0 {
			t.Errorf("acte sans victime nommée : %+v", a)
		}
	}
}

func TestActes_UnActeDObjectifEtLaFusionGardentTousLesActes(t *testing.T) {
	in := newMatch()
	kill(&in, pX, e1X, 100)
	kill(&in, pX, e2X, 102)
	in.ScoreActions = []ScoreAction{{T: sec(108), XUID: pX, Kind: ObjectiveZoneSecure}}
	kill(&in, pX, e1X, 110)
	kill(&in, pX, e2X, 112)
	ms := detect(t, in, pX)
	if len(ms) != 1 || len(ms[0].Acts) != 5 {
		t.Fatalf("un moment fusionné de cinq actes attendu : %+v", ms)
	}
	var types []ActType
	for i, a := range ms[0].Acts {
		types = append(types, a.Type)
		if i > 0 && a.Frame < ms[0].Acts[i-1].Frame {
			t.Errorf("actes hors du temps : %+v", ms[0].Acts)
		}
	}
	want := []ActType{ActTypeKill, ActTypeKill, ActTypeZoneSecure, ActTypeKill, ActTypeKill}
	if !slices.Equal(types, want) {
		t.Errorf("natures %v, attendu %v", types, want)
	}
}

func TestRapprochement_ParRecouvrementDeFenetres(t *testing.T) {
	in := seriesMatch()
	pm := playerOf(t, in, DefaultParams(), pX)
	first, second := pm.Moments[0], pm.Moments[1]
	if first.StartMs > second.StartMs {
		first, second = second, first
	}
	cas := []struct {
		name       string
		start, end int64
		want       string
		found      bool
	}{
		{"mêmes bornes", first.StartMs, first.EndMs, first.ID, true},
		{"clip décalé de deux secondes", first.StartMs + 2000, first.EndMs + 2000, first.ID, true},
		{"clip plus court dans le moment", first.StartMs + 1000, first.EndMs - 1000, first.ID, true},
		{"second moment", second.StartMs - 500, second.EndMs, second.ID, true},
		{"entre les deux", first.EndMs + 5000, second.StartMs - 5000, "", false},
		{"touche seulement la borne", first.EndMs, first.EndMs + 3000, "", false},
	}
	for _, c := range cas {
		got, ok := pm.MatchWindow(c.start, c.end)
		if ok != c.found || (ok && got.ID != c.want) {
			t.Errorf("%s : %q (%v), attendu %q (%v)", c.name, got.ID, ok, c.want, c.found)
		}
	}
	// une fenêtre à cheval sur deux moments va à celui qu'elle recouvre le plus
	got, ok := pm.MatchWindow(first.EndMs-500, second.StartMs+4000)
	if !ok || got.ID != second.ID {
		t.Errorf("fenêtre à cheval : %q (%v), attendu le second moment", got.ID, ok)
	}
}

// Le moment range le repère de son acte d'ancrage (l'image de l'acte de plus grande valeur) : c'est ce que la règle des
// rejets compare à la fenêtre d'un moment écarté. Il tombe dans les bornes du moment et redonne l'identité.
func TestAncre_LeMomentRangeLImageDeSonActeDAncrage(t *testing.T) {
	in := seriesMatch()
	for _, mo := range playerOf(t, in, DefaultParams(), pX).Moments {
		if mo.AnchorFrame == nil {
			t.Fatalf("moment %s sans image d'ancrage", mo.ID)
		}
		a := *mo.AnchorFrame
		if a < mo.StartFrame || a > mo.EndFrame {
			t.Errorf("ancre %d hors des bornes [%d, %d]", a, mo.StartFrame, mo.EndFrame)
		}
		onAct := false
		for _, act := range mo.Acts {
			onAct = onAct || act.Frame == a
		}
		if !onAct {
			t.Errorf("l'ancre %d n'est l'image d'aucun acte du moment", a)
		}
		second := int(math.Round(float64(a) * float64(in.FrameMs) / 1000))
		if got := MomentID(testMatchID, pX, second); got != mo.ID {
			t.Errorf("identité %s, attendue %s depuis l'ancre", mo.ID, got)
		}
	}
}
