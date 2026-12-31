package sync

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"levelup/go-api/internal/platform/dblease"
	"levelup/go-api/internal/sync/playerhold"
)

// essaiDeVerrouJoueur dit si un écrivain court obtiendrait le verrou de `path` sans attendre ; s'il
// l'obtient, il le rend aussitôt.
func essaiDeVerrouJoueur(path string) bool {
	w, err := dblease.AcquireWriter(nil, path, dblease.KindPlayer, 0)
	if err != nil {
		return false
	}
	w.Release()
	return true
}

// TestMatchRecomputer_AttendLeTourDuPostSync — un recalcul d'exclusion demandé pendant un post-sync
// du joueur attend la fin de celui-ci (tour de travail long), y compris quand le post-sync a rendu
// son verrou pour une étape film ; un écrivain court, lui, passe pendant ce temps.
func TestMatchRecomputer_AttendLeTourDuPostSync(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stats.duckdb")
	postSync, err := playerhold.Acquire(context.Background(), path, "essai")
	if err != nil {
		t.Fatal(err)
	}
	postSync.Yield(context.Background(), "kill_source")

	r := NewMatchRecomputer(path, filepath.Join(t.TempDir(), "shared.duckdb"), "", "1", "Joueur", nil)
	ctx, annuler := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer annuler()
	if err := recomputeAndWait(ctx, r, "m1"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("recalcul pendant l'étape film du post-sync : err=%v, attendu l'attente du tour jusqu'à expiration", err)
	}
	if !essaiDeVerrouJoueur(path) {
		t.Fatal("étape film : un écrivain court doit passer")
	}

	postSync.Release()
	apres, err := playerhold.Acquire(context.Background(), path, "essai")
	if err != nil {
		t.Fatalf("post-sync terminé : le recalcul doit obtenir le tour, err=%v", err)
	}
	apres.Release()
}
