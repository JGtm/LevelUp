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
			{"slot": 1, "xuid": "111", "endFrame": 90},
			{"slot": 1, "xuid": "222", "startFrame": 100, "endFrame": 170},
			{"slot": 3}
		],
		"vitals": [
			{"t": 10, "slot": 1, "hp": 1},
			{"t": 52, "slot": 1, "dead": true},
			{"t": 160, "slot": 1, "dead": true},
			{"t": 40, "slot": 3, "dead": true},
			{"t": 40, "slot": 9, "dead": true},
			{"t": 30, "slot": 1, "dead": true}
		]
	}`)
	want := map[string][]int{"111": {30, 52}, "222": {160}}
	if got := deadReadsOf(doc); !reflect.DeepEqual(got, want) {
		t.Fatalf("deadReadsOf = %v, want %v", got, want)
	}
}

// Un bot n'a pas de xuid : aucun lecteur ne lit sa cle, elle n'est pas servie.
func TestDeadReadsOf_UnBotNEstPasServi(t *testing.T) {
	doc := deadReadsDoc(t, `{
		"tracks": [{"slot": 2, "bot": "Spartan [bot]", "endFrame": 90}],
		"vitals": [{"t": 40, "slot": 2, "dead": true}]
	}`)
	if got := deadReadsOf(doc); got != nil {
		t.Fatalf("un bot ne doit pas etre servi : %v", got)
	}
}

// Une ligne dead anterieure au debut de la premiere piste d'un slot qui a des pistes n'est a aucune vie.
func TestDeadReadsOf_AvantLaPremierePisteDuSlot(t *testing.T) {
	doc := deadReadsDoc(t, `{
		"tracks": [{"slot": 7, "xuid": "111", "startFrame": 50, "endFrame": 200}],
		"vitals": [{"t": 20, "slot": 7, "dead": true}, {"t": 120, "slot": 7, "dead": true}]
	}`)
	want := map[string][]int{"111": {120}}
	if got := deadReadsOf(doc); !reflect.DeepEqual(got, want) {
		t.Fatalf("deadReadsOf = %v, want %v", got, want)
	}
}

// Les santes sont publiees par slot : une ligne dead d'une vie NON PUBLIEE retombe sur la vie publiee precedente du slot.
// Une sante vivante lue entre la fin de la vie et la ligne dead dit qu'une autre vie joue : la ligne n'est pas a la vie.
func TestDeadReadsOf_UneAutreVieJoueEntreLaFinEtLaLigne(t *testing.T) {
	doc := deadReadsDoc(t, `{
		"tracks": [{"slot": 5, "xuid": "111", "endFrame": 100}],
		"vitals": [
			{"t": 90, "slot": 5, "hp": 1},
			{"t": 120, "slot": 5, "hp": 0.4},
			{"t": 300, "slot": 5, "dead": true}
		]
	}`)
	if got := deadReadsOf(doc); got != nil {
		t.Fatalf("la mort d'une autre vie ne prouve pas la vie publiee : %v", got)
	}
}

// Une mort lue 1 a 3 s apres le lacher, sans aucune sante vivante entre la fin de la vie et la ligne, est a la vie.
func TestDeadReadsOf_MortTardiveSansSanteVivanteEntreLesDeux(t *testing.T) {
	doc := deadReadsDoc(t, `{
		"frameIntervalMs": 33,
		"tracks": [{"slot": 5, "xuid": "111", "endFrame": 100}],
		"vitals": [
			{"t": 90, "slot": 5, "hp": 1},
			{"t": 100, "slot": 5, "hp": 0.2},
			{"t": 160, "slot": 5, "dead": true}
		]
	}`)
	want := map[string][]int{"111": {160}}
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
