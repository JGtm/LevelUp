package playerhold

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/platform/dblease"
)

// essaiDeVerrou dit si un écrivain court obtiendrait le verrou de `path` sans attendre ; s'il
// l'obtient, il le rend aussitôt.
func essaiDeVerrou(path string) bool {
	w, err := dblease.AcquireWriter(nil, path, dblease.KindPlayer, 0)
	if err != nil {
		return false
	}
	w.Release()
	return true
}

// TestHold_RendEtReprend — la tenue prend le verrou ; Yield le rend (un écrivain court
// passe), Resume le reprend (il attend de nouveau), Release rend tout, deux fois sans effet.
func TestHold_RendEtReprend(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stats.duckdb")
	ctx := context.Background()
	hold, err := Acquire(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if !hold.Held() || essaiDeVerrou(path) {
		t.Fatal("tenue prise : le verrou doit être tenu")
	}
	hold.Yield(ctx, "film")
	hold.Yield(ctx, "film") // second rendu sans effet
	if hold.Held() || !essaiDeVerrou(path) {
		t.Fatal("verrou rendu : un écrivain court doit passer")
	}
	if err := hold.Resume(ctx, "notes"); err != nil {
		t.Fatal(err)
	}
	if err := hold.Resume(ctx, "notes"); err != nil {
		t.Fatalf("reprise d'un verrou déjà tenu : %v", err)
	}
	if !hold.Held() || essaiDeVerrou(path) {
		t.Fatal("verrou repris : il doit être tenu")
	}
	hold.Release()
	hold.Release()
	if !essaiDeVerrou(path) {
		t.Fatal("tenue rendue : le verrou doit être libre")
	}
	if err := hold.Resume(ctx, "après"); !errors.Is(err, ErrClosed) {
		t.Fatalf("reprise après Release : err=%v, attendu ErrClosed", err)
	}
	again, err := Acquire(ctx, path)
	if err != nil {
		t.Fatalf("tour rendu par Release : %v", err)
	}
	again.Release()
}

// TestHold_RepriseRefusee — verrou pris par un autre pendant la cession et contexte qui
// expire : la reprise échoue, est comptée, le verrou reste rendu ; Release rend encore le tour.
func TestHold_RepriseRefusee(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stats.duckdb")
	hold, err := Acquire(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	hold.Yield(context.Background(), "film")
	autre, err := dblease.AcquireWriter(nil, path, dblease.KindPlayer, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	avant := observability.LoadCounter(CounterRefused)
	ctx, annuler := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer annuler()
	if err := hold.Resume(ctx, "notes"); !errors.Is(err, dblease.ErrDBLocked) {
		t.Fatalf("reprise refusée : err=%v, attendu ErrDBLocked", err)
	}
	if hold.Held() {
		t.Fatal("reprise refusée : le verrou ne doit pas être marqué tenu")
	}
	if got := observability.LoadCounter(CounterRefused) - avant; got != 1 {
		t.Fatalf("compteur des refus : +%d, attendu +1", got)
	}
	autre.Release()
	hold.Release()
	again, err := Acquire(context.Background(), path)
	if err != nil {
		t.Fatalf("tour rendu : %v", err)
	}
	again.Release()
}

// TestHold_Nil — une tenue nil est « sans cession » : rien à rendre ni à reprendre.
func TestHold_Nil(t *testing.T) {
	var hold *Hold
	hold.Yield(context.Background(), "film")
	if err := hold.Resume(context.Background(), "notes"); err != nil || !hold.Held() {
		t.Fatalf("tenue nil : err=%v held=%v", err, hold.Held())
	}
	hold.Release()
}
