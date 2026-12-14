package replayshield

import (
	"reflect"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/replay"

	"levelup/go-api/internal/analysis/shieldcycle"
)

func f32(v float32) *float32 { return &v }

func TestLives(t *testing.T) {
	if Lives(nil) != nil {
		t.Fatal("un document nil ne rend aucune vie")
	}
	doc := &replay.ReplayDocument{Tracks: []replay.Track{
		{XUID: "a", Points: []replay.Point{{T: 1, Sh: f32(1)}, {T: 2}, {T: 3, Sh: f32(0)}}},
		{XUID: "b", Points: []replay.Point{{T: 4}}},
	}}
	got := Lives(doc)
	want := []shieldcycle.Life{
		{XUID: "a", Measures: []shieldcycle.Measure{{Frame: 1, Shield: 1}, {Frame: 3, Shield: 0}}},
		{XUID: "b"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Lives = %+v, attendu %+v", got, want)
	}
	ev := shieldcycle.Cycles(got)
	if !reflect.DeepEqual(ev, map[string][]shieldcycle.Event{"a": {{Frame: 3, Kind: shieldcycle.Break}}}) {
		t.Fatalf("Cycles = %v", ev)
	}
}

func TestFrameMS(t *testing.T) {
	if FrameMS(10, 50) != 500 {
		t.Fatal("FrameMS(10, 50) != 500")
	}
}

func TestDuelInputOf(t *testing.T) {
	origin := int64(1000)
	sh := f32(0.5)
	doc := &replay.ReplayDocument{
		OriginMs: &origin, FrameIntervalMS: 100,
		Tracks: []replay.Track{
			{XUID: "a", StartFrame: 2, EndFrame: 90, Points: []replay.Point{{T: 5, X: 1, Y: 2, Sh: sh}, {T: 6, X: 3, Y: 4}}},
			{XUID: "b", Points: []replay.Point{{T: 7}, {T: 40}}},
			{XUID: "", Points: []replay.Point{{T: 1}}},
		},
	}
	teams := map[string]int{"a": 0, "b": 1}
	in, ok := DuelInputOf(doc, teams, []replay.ShieldlessKillRef{{Killer: "a", Victim: "b", TimeMS: 2000}})
	if !ok || in.StepMS != 100 || len(in.Lives) != 2 {
		t.Fatalf("DuelInputOf = %+v (%v)", in, ok)
	}
	if in.AllLivesNamed {
		t.Error("une piste sans xuid : les vies ne sont pas toutes nommées")
	}
	a, b := in.Lives[0], in.Lives[1]
	if a.Team != 0 || a.Start != 2 || a.End != 90 || len(a.Shield) != 1 || len(a.Positions) != 2 || a.Positions[1].X != 3 {
		t.Errorf("vie a = %+v", a)
	}
	if b.Start != 7 || b.End != 40 {
		t.Errorf("vie b : bornes sur les points, reçu %d-%d", b.Start, b.End)
	}
	if len(in.Kills) != 1 || in.Kills[0].Frame != 10 {
		t.Errorf("frag posé sur l'axe d'images = %+v, attendu l'image 10", in.Kills)
	}
	if _, ok := DuelInputOf(&replay.ReplayDocument{FrameIntervalMS: 100}, teams, nil); ok {
		t.Error("sans origine d'horloge, rien ne se pose sur le document")
	}
	if !HasShieldMeasures(doc) || HasShieldMeasures(&replay.ReplayDocument{Tracks: []replay.Track{{Points: []replay.Point{{T: 1}}}}}) {
		t.Error("HasShieldMeasures")
	}
}
