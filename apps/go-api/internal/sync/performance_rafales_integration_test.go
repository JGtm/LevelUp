//go:build integration

package sync

import (
	"context"
	"testing"
)

// Une exclusion posée entre la lecture et la rafale d'écriture (verrou du joueur rendu pendant le calcul)
// n'aboutit pas à une note écrite pour le match exclu : les exclusions se relisent sous le verrou repris.
func TestRunPerfBatch_ExclusionIntercaleeNEcritPasDeNote(t *testing.T) {
	db := openPerfDB(t)
	seedPerfMatchesWithChain(t, db, 0, 12, "Arena:Slayer", false, false)

	n, err := runPerfBatch(t.Context(), db, db, perfRun{
		xuid: "xuid1",
		avantEcriture: func(context.Context) error {
			seedExcludedFlag(t, db, "m0011") // un match noté par le calcul est exclu pendant la cession du verrou
			return nil
		},
	})
	if err != nil {
		t.Fatalf("runPerfBatch : %v", err)
	}
	if got := countScoredMatches(t, db); got != 1 {
		t.Errorf("matchs notés = %d, attendu 1 (le match exclu ne garde aucune note)", got)
	}
	if n != 1 {
		t.Errorf("compte de notes = %d, attendu 1", n)
	}
}
