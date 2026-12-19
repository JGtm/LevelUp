package verrous

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// attenteDeMiseEnFile laisse à une goroutine lancée le temps de se ranger dans la file du jeton.
const attenteDeMiseEnFile = 20 * time.Millisecond

// TestJetonsUnJetonParCle — même clé, même jeton ; clés distinctes, jetons indépendants.
func TestJetonsUnJetonParCle(t *testing.T) {
	var r Jetons
	a, b := r.De("a"), r.De("b")
	if a == b || r.De("a") != a {
		t.Fatal("registre de jetons : une clé doit rendre toujours le même jeton, deux clés deux jetons")
	}
	if !a.EssayerDePrendre() {
		t.Fatal("jeton libre refusé")
	}
	if !b.EssayerDePrendre() {
		t.Fatal("le jeton d'une clé bloque celui d'une autre")
	}
	if a.EssayerDePrendre() {
		t.Fatal("jeton tenu repris")
	}
	a.Rendre()
	b.Rendre()
}

// TestJetonOrdreDArrivee — cinq demandeurs rangés l'un après l'autre derrière un détenteur
// obtiennent la place dans leur ordre d'arrivée.
func TestJetonOrdreDArrivee(t *testing.T) {
	var r Jetons
	j := r.De("k")
	j.EssayerDePrendre()
	const n = 5
	var mu sync.Mutex
	var ordre []int
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := j.Prendre(context.Background()); err != nil {
				t.Error(err)
				return
			}
			mu.Lock()
			ordre = append(ordre, i)
			mu.Unlock()
			j.Rendre()
		}()
		time.Sleep(attenteDeMiseEnFile)
	}
	j.Rendre()
	wg.Wait()
	for i, v := range ordre {
		if v != i {
			t.Fatalf("ordre d'obtention %v, attendu l'ordre d'arrivée 0..%d", ordre, n-1)
		}
	}
}

// TestJetonPasDeFamine — un détenteur qui rend et reprend cent fois de suite : le demandeur
// arrivé pendant la première tenue passe à la première libération.
func TestJetonPasDeFamine(t *testing.T) {
	var r Jetons
	j := r.De("k")
	j.EssayerDePrendre()
	var reprises atomic.Int32
	vu := make(chan int32, 1)
	go func() {
		if err := j.Prendre(context.Background()); err != nil {
			t.Error(err)
			vu <- -1
			return
		}
		vu <- reprises.Load()
		j.Rendre()
	}()
	time.Sleep(attenteDeMiseEnFile)
	for range 100 {
		j.Rendre()
		if err := j.Prendre(context.Background()); err != nil {
			t.Fatal(err)
		}
		reprises.Add(1)
	}
	j.Rendre()
	if got := <-vu; got != 0 {
		t.Fatalf("le demandeur a obtenu la place après %d reprises du détenteur, attendu 0", got)
	}
}

// TestJetonContexteDejaFini — un contexte déjà fini est refusé même place libre ; un contexte
// qui finit pendant l'attente fait quitter la file sans prendre la place.
func TestJetonContexteDejaFini(t *testing.T) {
	var r Jetons
	j := r.De("k")
	ctx, annuler := context.WithCancel(context.Background())
	annuler()
	if err := j.Prendre(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("contexte annulé : err=%v, attendu context.Canceled", err)
	}
	if !j.EssayerDePrendre() {
		t.Fatal("la place a été prise par un contexte annulé")
	}
	court, fin := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer fin()
	if err := j.Prendre(court); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("place tenue et contexte expiré : err=%v", err)
	}
	if j.PrendreAvant(30 * time.Millisecond) {
		t.Fatal("place tenue : PrendreAvant doit échouer")
	}
	j.Rendre()
	if !j.PrendreAvant(0) {
		t.Fatal("place libre : un essai unique doit réussir")
	}
	j.Rendre()
}

// TestJetonRendreLibrePanique — rendre une place libre est une faute.
func TestJetonRendreLibrePanique(t *testing.T) {
	var r Jetons
	defer func() {
		if recover() == nil {
			t.Fatal("Rendre d'un jeton libre doit paniquer")
		}
	}()
	r.De("k").Rendre()
}
