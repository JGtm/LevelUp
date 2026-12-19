package dblease

import (
	"context"
	"sync"
	"testing"
	"time"
)

// TestBail_OrdreDArriveeEntreLesQuatrePrises — S.1b. Un détenteur tient le bail ; cinq demandeurs
// arrivent l'un après l'autre par les quatre fonctions de prise (la file est commune) ; à chaque
// libération le bail passe au plus ancien : l'ordre d'obtention est l'ordre d'arrivée.
func TestBail_OrdreDArriveeEntreLesQuatrePrises(t *testing.T) {
	path := t.TempDir() + "/ordre.duckdb"
	tenu, err := AcquireWriter(nil, path, KindPlayer, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	prises := []func() (func(), error){
		func() (func(), error) { return AcquireLease(path, 10*time.Second) },
		func() (func(), error) { return AcquireLeaseCtx(context.Background(), path) },
		func() (func(), error) {
			w, err := AcquireWriter(nil, path, KindPlayer, 10*time.Second)
			if err != nil {
				return nil, err
			}
			return w.Release, nil
		},
		func() (func(), error) {
			w, err := AcquireWriterCtx(context.Background(), nil, path, KindPlayer)
			if err != nil {
				return nil, err
			}
			return w.Release, nil
		},
		func() (func(), error) { return AcquireLease(path, 10*time.Second) },
	}
	var mu sync.Mutex
	var ordre []int
	var wg sync.WaitGroup
	for i, prendre := range prises {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rendre, err := prendre()
			if err != nil {
				t.Errorf("demandeur %d : %v", i, err)
				return
			}
			mu.Lock()
			ordre = append(ordre, i)
			mu.Unlock()
			time.Sleep(5 * time.Millisecond)
			rendre()
		}()
		time.Sleep(30 * time.Millisecond) // arrivée du suivant après la mise en file de celui-ci
	}
	tenu.Release()
	wg.Wait()
	for i, got := range ordre {
		if got != i {
			t.Fatalf("ordre d'obtention %v, attendu l'ordre d'arrivée [0 1 2 3 4]", ordre)
		}
	}
	if len(ordre) != len(prises) {
		t.Fatalf("%d obtention(s), attendu %d", len(ordre), len(prises))
	}
}

// TestBail_PasDeFamineDerriereUnDetenteurQuiRendEtReprend — S.1b. Un détenteur rend puis reprend
// aussitôt le bail, cent fois de suite (le rejeu des notes qui cède entre deux rafales) ; un
// demandeur arrivé pendant la première tenue obtient le bail à la PREMIÈRE libération : le
// détenteur n'a repris aucune fois avant lui.
func TestBail_PasDeFamineDerriereUnDetenteurQuiRendEtReprend(t *testing.T) {
	path := t.TempDir() + "/famine.duckdb"
	ctx := context.Background()
	w, err := AcquireWriterCtx(ctx, nil, path, KindPlayer)
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	reprises, reprisesAvantLuiFini := 0, -1
	servi := make(chan struct{})
	go func() {
		court, err := AcquireWriter(nil, path, KindPlayer, PlayerLeaseTimeout)
		if err != nil {
			t.Errorf("demandeur : %v", err)
			close(servi)
			return
		}
		mu.Lock()
		reprisesAvantLuiFini = reprises
		mu.Unlock()
		court.Release()
		close(servi)
	}()
	time.Sleep(30 * time.Millisecond) // le demandeur est en file
	for range 100 {
		w.Release()
		if w, err = AcquireWriterCtx(ctx, nil, path, KindPlayer); err != nil {
			t.Fatal(err)
		}
		mu.Lock()
		reprises++
		mu.Unlock()
	}
	w.Release()
	<-servi
	if reprisesAvantLuiFini != 0 {
		t.Fatalf("le demandeur a obtenu le bail après %d reprise(s) du détenteur, attendu 0 (servi à la première libération)",
			reprisesAvantLuiFini)
	}
}
