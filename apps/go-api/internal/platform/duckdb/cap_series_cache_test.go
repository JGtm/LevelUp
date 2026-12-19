// cap_series_cache_test.go — la série du cap (onglet Progresser) gardée par joueur : une lecture pour N
// ouvertures, retirée par InvalidatePlayerReadCaches (fin de synchronisation), jamais gardée sur un échec.
// Invariant I3 de l'ADR 0036 (docs/adr/0036-page-reads-are-scoped.md). Aucune base : chargeurs factices.
package duckdb

import (
	"context"
	"errors"
	"slices"
	"testing"
)

func TestCapSeriesCache_UneLectureParSynchronisation(t *testing.T) {
	cache := &CapSeriesCache{scope: testScope("x-cap", "halo_infinite", "cap-test")}
	ctx := context.Background()
	calls := 0
	load := func(context.Context) ([]float64, error) {
		calls++
		return []float64{40, 42, 45}, nil
	}
	for i := 0; i < 3; i++ {
		got, err := cache.Load(ctx, "c1|active|0", load)
		if err != nil || !slices.Equal(got, []float64{40, 42, 45}) {
			t.Fatalf("lecture %d : %v, %v", i, got, err)
		}
		got[0] = -1 // un appelant qui modifie sa copie ne touche pas la suivante
	}
	if calls != 1 {
		t.Fatalf("%d lectures pour 3 ouvertures, attendu 1", calls)
	}
	if _, err := cache.Load(ctx, "c2|active|0", load); err != nil || calls != 2 {
		t.Fatalf("un autre cap partage l'entrée : %d lectures (%v)", calls, err)
	}

	InvalidatePlayerReadCaches(ctx, "x-cap", "halo_infinite")
	if got, err := cache.Load(ctx, "c1|active|0", load); err != nil || calls != 3 || got[0] != 40 {
		t.Fatalf("après la synchronisation : %v, %d lectures, %v ; attendu une relecture", got, calls, err)
	}
}

func TestCapSeriesCache_EchecJamaisGarde(t *testing.T) {
	cache := &CapSeriesCache{scope: testScope("x-cap-err", "halo_infinite", "cap-test")}
	ctx := context.Background()
	calls := 0
	if _, err := cache.Load(ctx, "c1", func(context.Context) ([]float64, error) {
		calls++
		return nil, errors.New("famille illisible")
	}); err == nil {
		t.Fatal("l'échec doit remonter")
	}
	got, err := cache.Load(ctx, "c1", func(context.Context) ([]float64, error) {
		calls++
		return []float64{50}, nil
	})
	if err != nil || calls != 2 || len(got) != 1 {
		t.Fatalf("après un échec : %v, %d lectures, %v ; attendu une relecture", got, calls, err)
	}
}
