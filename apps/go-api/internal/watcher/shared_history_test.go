package watcher

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"levelup/go-api/internal/ctxkeys"
)

type fetcherCompteur struct {
	mu     sync.Mutex
	appels int
	err    error
}

func (f *fetcherCompteur) FetchRecentMatchIDs(_ context.Context, xuid string, _ int) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.appels++
	if f.err != nil {
		return nil, f.err
	}
	return []string{"m-" + xuid}, nil
}

// Les deux lecteurs de l'historique (suivi de présence et vérification du jeu) se partagent UNE lecture par cycle.
func TestSharedHistory_UneLecturePourLesDeuxLecteurs(t *testing.T) {
	inner := &fetcherCompteur{}
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	h := NewSharedHistory(inner, SharedHistoryTTL)
	h.now = func() time.Time { return now }
	ctx := context.Background()

	a, _ := h.FetchRecentMatchIDs(ctx, "1", 25) // lecteur 1
	now = now.Add(5 * time.Second)
	b, _ := h.FetchRecentMatchIDs(ctx, "1", 25) // lecteur 2, même cycle
	if inner.appels != 1 || len(a) != 1 || len(b) != 1 {
		t.Fatalf("%d lecture(s) de l'historique, attendu 1 pour les deux lecteurs", inner.appels)
	}

	// Une autre clé (joueur, titre, fenêtre) a sa propre lecture.
	_, _ = h.FetchRecentMatchIDs(ctx, "2", 25)
	_, _ = h.FetchRecentMatchIDs(ctxkeys.WithTitleSlug(ctx, "halo_5"), "1", 25)
	_, _ = h.FetchRecentMatchIDs(ctx, "1", 10)
	if inner.appels != 4 {
		t.Fatalf("%d lectures, attendu 4 (joueur, titre et fenêtre distincts)", inner.appels)
	}

	// Le cycle suivant relit.
	now = now.Add(SharedHistoryTTL)
	_, _ = h.FetchRecentMatchIDs(ctx, "1", 25)
	if inner.appels != 5 {
		t.Fatalf("%d lectures, attendu 5 au cycle suivant", inner.appels)
	}
}

// Un échec n'est pas gardé : l'autre lecteur retente, et rend l'erreur telle quelle (un 429 reste reconnaissable).
func TestSharedHistory_UnEchecNEstPasGarde(t *testing.T) {
	inner := &fetcherCompteur{err: errors.New("429")}
	h := NewSharedHistory(inner, SharedHistoryTTL)
	if _, err := h.FetchRecentMatchIDs(context.Background(), "1", 25); !errors.Is(err, inner.err) {
		t.Fatalf("err = %v, attendu l'erreur de la lecture", err)
	}
	inner.err = nil
	if ids, err := h.FetchRecentMatchIDs(context.Background(), "1", 25); err != nil || len(ids) != 1 {
		t.Fatalf("ids = %v err = %v, attendu une nouvelle lecture réussie", ids, err)
	}
	if inner.appels != 2 {
		t.Fatalf("%d lectures, attendu 2", inner.appels)
	}
}

// Deux lecteurs simultanés ne font qu'une lecture.
func TestSharedHistory_LecteursSimultanes(t *testing.T) {
	inner := &fetcherCompteur{}
	h := NewSharedHistory(inner, SharedHistoryTTL)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = h.FetchRecentMatchIDs(context.Background(), "1", 25)
		}()
	}
	wg.Wait()
	if inner.appels != 1 {
		t.Fatalf("%d lectures pour 8 lecteurs simultanés, attendu 1", inner.appels)
	}
}
