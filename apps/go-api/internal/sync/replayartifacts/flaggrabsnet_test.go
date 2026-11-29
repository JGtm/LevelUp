package replayartifacts

// flaggrabsnet_test.go — la projection des prises nettes ne range jamais un bot.
//
// Depuis le decodeur v1.7.0, un portage de drapeau fait par un bot est publie sous son `bid(N.0)` (avant, la piste du bot
// se rangeait sous le joueur du slot, ou restait sans nom). La table des prises nettes est clef par xuid : une ligne
// `bid(N.0)` y serait un identifiant que la base ne porte pas.

import (
	"testing"
	"time"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

func TestProjeterPrisesNettes_UnPortageDeBotNAPasDeLigne(t *testing.T) {
	x := func(s string) *string { return &s }
	doc := replay.ReplayDocument{
		SchemaVersion:   replay.SchemaVersion,
		MatchID:         "00000000",
		FrameIntervalMS: 100,
		Roster: []replay.RosterEntry{
			{XUID: "111", Name: "Un"}, {XUID: "333", Name: "Trois"},
			{XUID: "", Name: "Bot [bot]", Bot: true, Bid: "bid(3.0)"},
		},
		FlagCarries: []replay.FlagCarry{{Team: 0, Spans: []replay.FlagSpan{
			{State: replay.FlagStateCarried, T0: 50, T1: 100, XUID: x("111")},
			{State: replay.FlagStateDropped, T0: 100, T1: 120},
			{State: replay.FlagStateCarried, T0: 120, T1: 180, XUID: x("bid(3.0)")},
		}}},
		Coverage: &replay.Coverage{FlagCarries: &replay.FlagCarriesCoverage{FlagFilm: true, Openings: 2}},
	}
	b := ProjeterPrisesNettes("00000000", &doc, 2*time.Second)
	if len(b.Players) == 0 {
		t.Fatal("la passe n'a rien ecrit sur un match dont le calque est lu")
	}
	got := map[string][2]int{}
	for _, p := range b.Players {
		got[p.XUID] = [2]int{p.Raw, p.Net}
	}
	if _, ok := got["bid(3.0)"]; ok {
		t.Errorf("une ligne porte l'identifiant du bot : %v", got)
	}
	if got["111"] != [2]int{1, 1} {
		t.Errorf("le portage de l'humain n'est pas compte : %v", got["111"])
	}
	if v, ok := got["333"]; !ok || v != [2]int{} {
		t.Errorf("l'humain sans prise n'a pas sa ligne a zero : %v", got)
	}
}
