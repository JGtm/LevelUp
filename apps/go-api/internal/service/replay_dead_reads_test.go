package service

// replay_dead_reads_test.go — le document servi porte, par joueur, les images ou le film lit une mort.
//
// Le document est lu depuis son JSON : le type d'une ligne de sante n'est pas cite hors du decodeur
// (plafond de surface de `film/replay`, archlint).

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

func deadReadsDoc(t *testing.T, raw string) *replay.ReplayDocument {
	t.Helper()
	var doc replay.ReplayDocument
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		t.Fatal(err)
	}
	return &doc
}

func TestDeadReadsOf(t *testing.T) {
	doc := deadReadsDoc(t, `{
		"tracks": [
			{"slot": 1, "xuid": "111"},
			{"slot": 1, "xuid": "222", "startFrame": 100},
			{"slot": 2, "bot": "Spartan [bot]"},
			{"slot": 3}
		],
		"vitals": [
			{"t": 10, "slot": 1, "hp": 1},
			{"t": 52, "slot": 1, "dead": true},
			{"t": 160, "slot": 1, "dead": true},
			{"t": 40, "slot": 2, "dead": true},
			{"t": 40, "slot": 3, "dead": true},
			{"t": 40, "slot": 9, "dead": true},
			{"t": 30, "slot": 1, "dead": true}
		]
	}`)
	want := map[string][]int{"111": {30, 52}, "222": {160}, "bot:Spartan [bot]": {40}}
	if got := deadReadsOf(doc); !reflect.DeepEqual(got, want) {
		t.Fatalf("deadReadsOf = %v, want %v", got, want)
	}
}

func TestDeadReadsOf_SansMortOuSansDocument(t *testing.T) {
	if got := deadReadsOf(nil); got != nil {
		t.Fatalf("document nil : %v", got)
	}
	doc := deadReadsDoc(t, `{"tracks": [{"slot": 1, "xuid": "111"}], "vitals": [{"t": 5, "slot": 1, "hp": 1}]}`)
	if got := deadReadsOf(doc); got != nil {
		t.Fatalf("aucune ligne dead : %v", got)
	}
}
