//go:build integration

package sync

import (
	"context"
	"testing"
	"time"

	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/duckdb/sharedprovider"
	"levelup/go-api/internal/sync/skill"
)

const backgroundTestMatch = "00000000-0000-0000-0000-000000000001"

// excludeMatch écrit l'état d'exclusion comme la route : par le dépôt, sous le verrou de la base du joueur.
func (f *scoringRevisionFixture) excludeMatch(t *testing.T, matchID string, excluded bool) {
	t.Helper()
	db, err := duckdb.OpenReadWrite(f.playerPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	changed, err := duckdb.NewMatchExclusionRepo(&duckdb.PlayerDB{Player: db}).SetExclusion(context.Background(), matchID, excluded)
	if err != nil || !changed {
		t.Fatalf("SetExclusion(%s, %v) : changed=%v err=%v", matchID, excluded, changed, err)
	}
}

// L'exclusion rend la main pendant le recalcul ; à la fin, la révision est rangée, les réponses en cache du joueur
// sont périmées, et le démarrage n'a rien à rejouer.
func TestMatchRecomputer_Exclusion_RendLaMainPuisRangeLaRevision(t *testing.T) {
	var slow *lentProvider
	f := newScoringRevisionFixture(t, func(base sharedprovider.Provider) sharedprovider.Provider {
		slow = &lentProvider{Provider: base, delai: time.Second, rafale: make(chan struct{})}
		return slow
	})
	slow.joueur = f.playerPath
	invalidated := make(chan struct{}, 4)
	f.rec.invalidateReadCaches = func(context.Context, string, string) { invalidated <- struct{}{} }
	ctx, cancel := context.WithCancel(context.Background())
	f.excludeMatch(t, backgroundTestMatch, true)

	start := time.Now()
	f.rec.RecomputeAfterExclusion(ctx, backgroundTestMatch)
	if d := time.Since(start); d > 500*time.Millisecond {
		t.Fatalf("RecomputeAfterExclusion a rendu la main en %v, attendu tout de suite", d)
	}
	if !f.rec.RecomputeRunning() {
		t.Fatal("RecomputeRunning = false pendant le recalcul")
	}
	cancel() // la requête est finie : le recalcul continue

	select {
	case <-invalidated:
	case <-time.After(60 * time.Second):
		t.Fatal("le recalcul n'a pas fini")
	}
	for deadline := time.Now().Add(10 * time.Second); f.rec.RecomputeRunning(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("RecomputeRunning reste vrai après la fin du recalcul")
		}
	}
	if got := f.storedRevision(t); got != skill.ScoringRevision() {
		t.Fatalf("révision rangée = %q, attendu %q", got, skill.ScoringRevision())
	}
	if applied, err := f.rec.ApplyScoringRevision(context.Background(), skill.ScoringRevision()); err != nil || applied {
		t.Fatalf("démarrage suivant : applied=%v err=%v, attendu false, nil", applied, err)
	}
}

// Process arrêté avant le recalcul : les notes restent marquées « à rejouer » et le démarrage suivant les rejoue.
func TestMatchRecomputer_Exclusion_ArretAvantLeRecalcul_RejoueAuDemarrage(t *testing.T) {
	f := newScoringRevisionFixture(t, identity)
	ctx := context.Background()
	rev := skill.ScoringRevision()
	if _, err := f.rec.ApplyScoringRevision(ctx, rev); err != nil {
		t.Fatal(err)
	}
	f.excludeMatch(t, backgroundTestMatch, true)

	applied, err := f.rec.ApplyScoringRevision(ctx, rev)
	if err != nil || !applied {
		t.Fatalf("démarrage après une exclusion sans recalcul : applied=%v err=%v, attendu true, nil", applied, err)
	}
	if got := f.storedRevision(t); got != rev {
		t.Fatalf("révision rangée = %q, attendu %q", got, rev)
	}
}

// Une exclusion arrivée pendant le rejeu garde sa marque : ce rejeu a pu ne pas la voir. Son propre recalcul la lève.
func TestMatchRecomputer_Exclusion_PendantLeRejeu_GardeLaMarque(t *testing.T) {
	var f *scoringRevisionFixture
	second := false
	f = newScoringRevisionFixture(t, func(base sharedprovider.Provider) sharedprovider.Provider {
		return &onWriterProvider{Provider: base, fn: func() {
			if !second {
				second = true
				markScoresStale(t, f)
			}
		}}
	})
	ctx := context.Background()
	if err := recomputeAndWait(ctx, f.rec, backgroundTestMatch); err != nil {
		t.Fatal(err)
	}
	if got := f.storedRevision(t); got != "exclusion:pendant" {
		t.Fatalf("révision rangée = %q, attendu la marque de l'exclusion arrivée pendant le rejeu", got)
	}
	if err := recomputeAndWait(ctx, f.rec, backgroundTestMatch); err != nil {
		t.Fatal(err)
	}
	if got := f.storedRevision(t); got != skill.ScoringRevision() {
		t.Fatalf("après son recalcul : révision %q, attendu %q", got, skill.ScoringRevision())
	}
}

// onWriterProvider appelle fn à chaque prise de l'écrivain partagé.
type onWriterProvider struct {
	sharedprovider.Provider
	fn func()
}

func (p *onWriterProvider) AcquireWriter(ctx context.Context) (*sharedprovider.WriterHandle, error) {
	p.fn()
	return p.Provider.AcquireWriter(ctx)
}

// markScoresStale pose la marque d'une exclusion depuis le recalcul en cours, qui tient déjà le verrou du joueur.
func markScoresStale(t *testing.T, f *scoringRevisionFixture) {
	t.Helper()
	h, err := OpenPlayerDB(f.playerPath)
	if err != nil {
		t.Errorf("ouverture de la base du joueur : %v", err)
		return
	}
	defer h.Close()
	if err := writeScoringRevision(context.Background(), h.SQLDb(), "exclusion:pendant"); err != nil {
		t.Errorf("marque : %v", err)
	}
}
