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
	hold, err := Acquire(ctx, path, "essai")
	if err != nil {
		t.Fatal(err)
	}
	if essaiDeVerrou(path) {
		t.Fatal("tenue prise : le verrou doit être tenu")
	}
	hold.Yield(ctx, "film")
	hold.Yield(ctx, "film") // second rendu sans effet
	if !essaiDeVerrou(path) {
		t.Fatal("verrou rendu : un écrivain court doit passer")
	}
	if err := hold.Resume(ctx, "notes"); err != nil {
		t.Fatal(err)
	}
	if err := hold.Resume(ctx, "notes"); err != nil {
		t.Fatalf("reprise d'un verrou déjà tenu : %v", err)
	}
	if essaiDeVerrou(path) {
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
	again, err := Acquire(ctx, path, "essai")
	if err != nil {
		t.Fatalf("tour rendu par Release : %v", err)
	}
	again.Release()
}

// TestHold_RepriseRefusee — verrou pris par un autre pendant la cession et contexte qui
// expire : la reprise échoue, est comptée, le verrou reste rendu ; Release rend encore le tour.
func TestHold_RepriseRefusee(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stats.duckdb")
	hold, err := Acquire(context.Background(), path, "essai")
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
	if got := observability.LoadCounter(CounterRefused) - avant; got != 1 {
		t.Fatalf("compteur des refus : +%d, attendu +1", got)
	}
	autre.Release()
	if !essaiDeVerrou(path) {
		t.Fatal("reprise refusée : le verrou doit rester rendu")
	}
	hold.Release()
	again, err := Acquire(context.Background(), path, "essai")
	if err != nil {
		t.Fatalf("tour rendu : %v", err)
	}
	again.Release()
}

// TestHold_Nil — une tenue nil est « sans cession » : rien à rendre ni à reprendre.
func TestHold_Nil(t *testing.T) {
	var hold *Hold
	hold.Yield(context.Background(), "film")
	if err := hold.Resume(context.Background(), "notes"); err != nil {
		t.Fatalf("tenue nil : err=%v", err)
	}
	hold.Release()
}

// TestAcquireWrite_VerrouSeulAttenteBornee — la tenue du seul verrou n'attend pas le tour de travail
// long, borne son attente (prise et reprise), rend et reprend comme une tenue complète.
func TestAcquireWrite_VerrouSeulAttenteBornee(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stats.duckdb")
	ctx := context.Background()

	// Le tour de travail long est tenu par un autre travail : AcquireWrite passe.
	long, err := Acquire(ctx, path, "long")
	if err != nil {
		t.Fatal(err)
	}
	long.Yield(ctx, "film")
	hold, err := AcquireWrite(ctx, path, "court", 100*time.Millisecond)
	if err != nil {
		t.Fatalf("AcquireWrite derrière un tour tenu : %v", err)
	}
	if essaiDeVerrou(path) {
		t.Fatal("tenue prise : le verrou doit être tenu")
	}
	hold.Release()
	hold.Release()
	if !essaiDeVerrou(path) {
		t.Fatal("tenue rendue : le verrou doit être libre")
	}

	// Un verrou tenu ailleurs : la prise échoue après le délai, comptée, rien de tenu.
	avant := observability.LoadCounter(CounterRefused)
	if err := long.Resume(ctx, "notes"); err != nil {
		t.Fatal(err)
	}
	debut := time.Now()
	if _, err := AcquireWrite(ctx, path, "court", 100*time.Millisecond); !errors.Is(err, dblease.ErrDBLocked) {
		t.Fatalf("verrou tenu ailleurs : err = %v, attendu %v", err, dblease.ErrDBLocked)
	}
	if d := time.Since(debut); d > 2*time.Second {
		t.Errorf("attente %v : la borne de 100 ms n'a pas joué", d)
	}
	if observability.LoadCounter(CounterRefused) != avant+1 {
		t.Error("un refus doit être compté")
	}

	// Reprise après cession : bornée aussi.
	long.Release()
	court, err := AcquireWrite(ctx, path, "court", 100*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	court.Yield(ctx, "étape")
	autre, err := dblease.AcquireWriter(nil, path, dblease.KindPlayer, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := court.Resume(ctx, "écriture"); !errors.Is(err, dblease.ErrDBLocked) {
		t.Fatalf("reprise derrière un autre écrivain : err = %v, attendu %v", err, dblease.ErrDBLocked)
	}
	autre.Release()
	if err := court.Resume(ctx, "écriture"); err != nil {
		t.Fatalf("reprise verrou libre : %v", err)
	}
	court.Release()
}
