package readbusy

import (
	"context"
	"sync"
	"testing"
)

func TestSansMarqueurMarkEstSansEffet(t *testing.T) {
	ctx := context.Background()
	Mark(ctx)
	if Seen(ctx) {
		t.Fatal("Seen vrai sans marqueur installé")
	}
	//nolint:staticcheck // contexte nil volontaire : le paquet ne doit pas paniquer.
	Mark(nil)
	//nolint:staticcheck // idem.
	if Seen(nil) {
		t.Fatal("Seen vrai sur un contexte nil")
	}
}

func TestMarqueurVierge(t *testing.T) {
	if Seen(With(context.Background())) {
		t.Fatal("un marqueur neuf ne doit rien avoir vu")
	}
}

func TestMarkSeVoitDepuisUnContexteDescendant(t *testing.T) {
	ctx := With(context.Background())
	enfant, cancel := context.WithCancel(ctx)
	defer cancel()
	Mark(enfant)
	if !Seen(ctx) {
		t.Fatal("la marque posée sur un descendant doit se lire sur le parent")
	}
}

func TestMarqueursIndependants(t *testing.T) {
	a, b := With(context.Background()), With(context.Background())
	Mark(a)
	if Seen(b) {
		t.Fatal("deux requêtes ne partagent pas leur marqueur")
	}
}

func TestMarkConcurrent(t *testing.T) {
	ctx := With(context.Background())
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			Mark(ctx)
			_ = Seen(ctx)
		}()
	}
	wg.Wait()
	if !Seen(ctx) {
		t.Fatal("Seen faux après des Mark concurrents")
	}
}
