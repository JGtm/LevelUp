package duckdb

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/domain"
)

func scopeSetOf(n int) domain.HighlightsScopeSet {
	recs := make([]domain.HighlightsScopeRecord, n)
	for i := range recs {
		recs[i].Moment.ID = string(rune('a' + i))
	}
	return domain.HighlightsScopeSet{Records: recs, Summary: domain.HighlightsScopeSummary{TotalMoments: n}}
}

func TestHighlightsScopeCache_GardeEtRendUneCopie(t *testing.T) {
	pdb := &PlayerDB{XUID: "xuid-hl-keep", TitleSlug: "halo_infinite"}
	c := NewHighlightsScopeCache(pdb)
	t.Cleanup(func() { InvalidatePlayerReadCaches(context.Background(), pdb.XUID, "") })
	ctx := context.Background()
	builds := 0
	build := func(context.Context) (domain.HighlightsScopeSet, bool, error) {
		builds++
		return scopeSetOf(2), false, nil
	}
	first, err := c.Load(ctx, "v1", build)
	if err != nil {
		t.Fatal(err)
	}
	first.Records[0].Moment.ID = "modifié"
	second, err := c.Load(ctx, "v1", build)
	if err != nil {
		t.Fatal(err)
	}
	if builds != 1 {
		t.Errorf("constructions = %d, attendu 1", builds)
	}
	if second.Records[0].Moment.ID != "a" {
		t.Errorf("l'appelant a modifié le cache : %q", second.Records[0].Moment.ID)
	}
	if _, err := c.Load(ctx, "v2", build); err != nil || builds != 2 {
		t.Errorf("autre variante : constructions = %d, err = %v", builds, err)
	}
}

func TestHighlightsScopeCache_InvalideeEnFinDeSynchronisation(t *testing.T) {
	pdb := &PlayerDB{XUID: "xuid-hl-sync", TitleSlug: "halo_infinite"}
	c := NewHighlightsScopeCache(pdb)
	ctx := context.Background()
	builds := 0
	build := func(context.Context) (domain.HighlightsScopeSet, bool, error) {
		builds++
		return scopeSetOf(1), false, nil
	}
	_, _ = c.Load(ctx, "v", build)
	InvalidatePlayerReadCaches(ctx, pdb.XUID, pdb.TitleSlug)
	_, _ = c.Load(ctx, "v", build)
	t.Cleanup(func() { InvalidatePlayerReadCaches(ctx, pdb.XUID, "") })
	if builds != 2 {
		t.Errorf("constructions = %d, attendu 2 (le cache doit être retiré à l'invalidation)", builds)
	}
	other := NewHighlightsScopeCache(&PlayerDB{XUID: "xuid-hl-other", TitleSlug: "halo_infinite"})
	_, _ = other.Load(ctx, "v", build)
	InvalidatePlayerReadCaches(ctx, pdb.XUID, pdb.TitleSlug)
	_, _ = other.Load(ctx, "v", build)
	t.Cleanup(func() { InvalidatePlayerReadCaches(ctx, "xuid-hl-other", "") })
	if builds != 3 {
		t.Errorf("l'invalidation d'un joueur a touché un autre joueur (constructions = %d)", builds)
	}
}

func TestHighlightsScopeCache_ResultatIncompletJamaisGarde(t *testing.T) {
	pdb := &PlayerDB{XUID: "xuid-hl-degraded", TitleSlug: "halo_infinite"}
	c := NewHighlightsScopeCache(pdb)
	t.Cleanup(func() { InvalidatePlayerReadCaches(context.Background(), pdb.XUID, "") })
	ctx := context.Background()
	builds := 0
	build := func(context.Context) (domain.HighlightsScopeSet, bool, error) {
		builds++
		return scopeSetOf(1), true, nil
	}
	for i := 0; i < 2; i++ {
		set, err := c.Load(ctx, "v", build)
		if err != nil || len(set.Records) != 1 {
			t.Fatalf("un résultat incomplet doit être servi : %+v, %v", set, err)
		}
	}
	if builds != 2 {
		t.Errorf("constructions = %d, attendu 2 (jamais gardé)", builds)
	}
}

func TestHighlightsScopeCache_ErreurNonGardee(t *testing.T) {
	pdb := &PlayerDB{XUID: "xuid-hl-err", TitleSlug: "halo_infinite"}
	c := NewHighlightsScopeCache(pdb)
	t.Cleanup(func() { InvalidatePlayerReadCaches(context.Background(), pdb.XUID, "") })
	boom := errors.New("lecture")
	if _, err := c.Load(context.Background(), "v", func(context.Context) (domain.HighlightsScopeSet, bool, error) {
		return domain.HighlightsScopeSet{}, false, boom
	}); !errors.Is(err, boom) {
		t.Errorf("erreur = %v", err)
	}
	set, err := c.Load(context.Background(), "v", func(context.Context) (domain.HighlightsScopeSet, bool, error) {
		return scopeSetOf(1), false, nil
	})
	if err != nil || len(set.Records) != 1 {
		t.Errorf("après une erreur : %+v, %v", set, err)
	}
}
