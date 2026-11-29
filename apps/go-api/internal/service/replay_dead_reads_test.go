package service

// replay_dead_reads_test.go — le document servi porte, par joueur, les images ou le film lit une mort.

import (
	"reflect"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

func TestDeadReadsOf(t *testing.T) {
	doc := &replay.ReplayDocument{
		Tracks: []replay.Track{
			{Slot: 1, XUID: "111", StartFrame: 0},
			{Slot: 1, XUID: "222", StartFrame: 100}, // le slot est repris
			{Slot: 2, Bot: "Spartan [bot]", StartFrame: 0},
			{Slot: 3, StartFrame: 0}, // ni xuid ni bot
		},
		Vitals: []replay.Vital{
			{T: 10, Slot: 1, Hp: 1},       // pas une mort
			{T: 52, Slot: 1, Dead: true},  // vie de 111
			{T: 160, Slot: 1, Dead: true}, // vie de 222
			{T: 40, Slot: 2, Dead: true},  // bot
			{T: 40, Slot: 3, Dead: true},  // sans identite : non servie
			{T: 40, Slot: 9, Dead: true},  // sans piste : non servie
			{T: 30, Slot: 1, Dead: true},  // plus ancienne que la precedente : tri
		},
	}
	want := map[string][]int{"111": {30, 52}, "222": {160}, "bot:Spartan [bot]": {40}}
	if got := deadReadsOf(doc); !reflect.DeepEqual(got, want) {
		t.Fatalf("deadReadsOf = %v, want %v", got, want)
	}
}

func TestDeadReadsOf_SansMortOuSansDocument(t *testing.T) {
	if got := deadReadsOf(nil); got != nil {
		t.Fatalf("document nil : %v", got)
	}
	doc := &replay.ReplayDocument{Tracks: []replay.Track{{Slot: 1, XUID: "111"}}, Vitals: []replay.Vital{{T: 5, Slot: 1, Hp: 1}}}
	if got := deadReadsOf(doc); got != nil {
		t.Fatalf("aucune ligne dead : %v", got)
	}
}
