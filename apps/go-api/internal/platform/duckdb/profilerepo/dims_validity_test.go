package profilerepo

import (
	"context"
	"testing"

	"levelup/go-api/internal/analysis/playerdims"
)

func TestValidityParticipants_HumainsDeLaPeriodeAvecIssue(t *testing.T) {
	pdb := dimsEnv(t)
	dimsSeedMatch(t, pdb, "m-in", 2)
	dimsSeedMatch(t, pdb, "m-out", 400)
	dimsSeedParticipant(t, pdb, "m-in", dimsMe, 5, 10, 1) // issue 2 : victoire
	dimsSeedParticipant(t, pdb, "m-in", dimsBot, 5, 10, 1)
	dimsSeedParticipant(t, pdb, "m-in", dimsOther, 5, 10, 1)
	filmExec(t, pdb, `UPDATE match_participants SET outcome = 3 WHERE xuid = ?`, dimsOther)
	dimsSeedParticipant(t, pdb, "m-out", dimsMe, 5, 10, 1)

	got, err := New(pdb).ValidityParticipants(context.Background(), dimsDay.AddDate(0, 0, -30), dimsDay)
	if err != nil {
		t.Fatal(err)
	}
	outcomes := map[string]playerdims.Outcome{}
	for _, p := range got {
		if p.MatchID != "m-in" || p.StartedAt.IsZero() {
			t.Fatalf("participant hors période ou sans début : %+v", p)
		}
		outcomes[p.XUID] = p.Outcome
	}
	if len(outcomes) != 2 || outcomes[dimsMe] != playerdims.OutcomeWin || outcomes[dimsOther] != playerdims.OutcomeLoss {
		t.Fatalf("issues = %v, attendu le joueur gagnant, l'autre perdant, aucun bot", outcomes)
	}
}
