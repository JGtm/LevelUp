package highlights

import (
	"context"
	"os"
	"testing"

	"levelup/go-api/internal/games"
)

func TestSet_ProjectEcritPourLeTitreDuDocument(t *testing.T) {
	e := newEnv(t, supported)
	set := NewSet(map[string]*Service{testTitle: e.svc})
	if err := set.Project(context.Background(), testTitle, matchA, testDoc(matchA)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(e.paths.HighlightsPath(testTitle, matchA)); err != nil {
		t.Fatalf("fichier absent : %v", err)
	}
}

// Un titre sans service (ou sans la capacité) est une absence voulue : ni erreur ni fichier.
func TestSet_ProjectIgnoreLesTitresSansTempsForts(t *testing.T) {
	e := newEnv(t, games.CapabilityMap{})
	set := NewSet(map[string]*Service{testTitle: e.svc})
	ctx := context.Background()
	if err := set.Project(ctx, "halo_5", matchA, testDoc(matchA)); err != nil {
		t.Errorf("titre sans service : %v", err)
	}
	if err := set.Project(ctx, testTitle, matchA, testDoc(matchA)); err != nil {
		t.Errorf("titre sans capacité : %v", err)
	}
	if _, err := os.Stat(e.paths.HighlightsPath(testTitle, matchA)); err == nil {
		t.Error("un fichier a été écrit pour un titre sans temps forts")
	}
}

func TestSet_BackfillParcourtChaqueTitre(t *testing.T) {
	e := newEnv(t, supported)
	e.storeArtifact(t, matchA, testDoc(matchA))
	NewSet(map[string]*Service{testTitle: e.svc}).Backfill(context.Background())
	if _, err := os.Stat(e.paths.HighlightsPath(testTitle, matchA)); err != nil {
		t.Fatalf("le rattrapage n'a pas écrit le fichier : %v", err)
	}
}
