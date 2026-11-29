package persist

import (
	"testing"

	"levelup/go-api/internal/domain/highlightevent"
)

// Hors médaille, la clé d'un temps fort est (type, instant, joueur) : le code n'y entre pas. Un temps fort
// « mode » de code 10 que la base porte déjà SANS code (ancien état du flux principal) n'est pas réinséré, et
// l'inverse non plus.
func TestHighlightSurplus_LeModeSeLitSansLeCode(t *testing.T) {
	g := highlightGroup{eventType: highlightevent.EventTypeMode, timeMS: 4000, xuid: "x1"}
	ex := existingHighlight{groups: map[highlightGroup]int{g: 1}}

	avecCode := []HLEventCompletion{{XUID: "x1", EventType: highlightevent.EventTypeMode, TimeMS: 4000, TypeHint: 10}}
	if got := highlightSurplus(avecCode, ex); len(got) != 0 {
		t.Fatalf("surplus = %+v, attendu aucun : la base porte déjà ce temps fort sans code", got)
	}
	sansCode := []HLEventCompletion{{XUID: "x1", EventType: highlightevent.EventTypeMode, TimeMS: 4000, TypeHint: 0}}
	if got := highlightSurplus(sansCode, ex); len(got) != 0 {
		t.Fatalf("surplus = %+v, attendu aucun : même clé quel que soit le code", got)
	}
	autreInstant := []HLEventCompletion{{XUID: "x1", EventType: highlightevent.EventTypeMode, TimeMS: 5000, TypeHint: 10}}
	if got := highlightSurplus(autreInstant, ex); len(got) != 1 {
		t.Fatalf("surplus = %+v, attendu 1 : un autre instant est un autre temps fort", got)
	}
}
