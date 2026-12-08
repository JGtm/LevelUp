package importstore

import (
	"context"
	"errors"
	"testing"
	"time"

	"levelup/go-api/internal/platform/dblease"
	"levelup/go-api/internal/platform/duckdb/sharedprovider"
	"levelup/go-api/internal/port"
)

// holdPlayer tient le verrou d'écriture de la base du joueur de la session, comme le ferait un autre
// écrivain ; il se rend par le résultat.
func holdPlayer(t *testing.T, session port.OpenSpartanPostImportSession) *dblease.LeasedWriter {
	t.Helper()
	path := session.(*postImportSession).paths.Player
	w, err := dblease.AcquireWriter(nil, path, dblease.KindPlayer, time.Second)
	if err != nil {
		t.Fatalf("prise du verrou par le test : %v", err)
	}
	return w
}

// Chaque étape d'après-import qui écrit la base du joueur attend son verrou d'écriture : tenu par un autre
// écrivain, elle s'arrête sur le contexte avec une cause de verrou, sans écrire.
func TestPostImportSession_LesEtapesQuiEcriventAttendentLeVerrouDuJoueur(t *testing.T) {
	session := openPostImportSession(t, sharedprovider.FromInMemoryDB(sharedMemoryDB(t), ""))
	steps := map[string]func(ctx context.Context) error{
		"prime_enrichment": func(ctx context.Context) error {
			_, err := session.PrimeEnrichment(ctx, []string{"verrou-1"})
			return err
		},
		"csr": func(ctx context.Context) error { _, err := session.ProjectCSR(ctx, "x"); return err },
		"perf_scores": func(ctx context.Context) error {
			_, err := session.ComputePerfScores(ctx, "x", false)
			return err
		},
		"citations": func(ctx context.Context) error { return session.BackfillCitations(ctx, "x", []string{"m"}) },
	}
	for name, step := range steps {
		t.Run(name, func(t *testing.T) {
			held := holdPlayer(t, session)
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()
			err := step(ctx)
			held.Release()
			if !errors.Is(err, dblease.ErrDBLocked) {
				t.Fatalf("verrou du joueur tenu ailleurs : err = %v, attendu une cause %v", err, dblease.ErrDBLocked)
			}
			// Une étape refusée n'a rien laissé de tenu.
			w, err := dblease.AcquireWriter(nil, session.(*postImportSession).paths.Player, dblease.KindPlayer, 0)
			if err != nil {
				t.Fatalf("verrou resté tenu après le refus : %v", err)
			}
			w.Release()
		})
	}
}

// L'écriture de l'amorçage n'a lieu qu'une fois le verrou obtenu, et le verrou est rendu à la fin de l'étape.
func TestPostImportSession_PrimeEnrichmentEcritSousLeVerrou(t *testing.T) {
	session := openPostImportSession(t, nil)
	impl := session.(*postImportSession)
	held := holdPlayer(t, session)

	done := make(chan error, 1)
	go func() {
		_, err := session.PrimeEnrichment(context.Background(), []string{"sous-verrou-1", "sous-verrou-2"})
		done <- err
	}()

	time.Sleep(300 * time.Millisecond)
	if n := count(t, impl.player, `SELECT count(*) FROM player_match_enrichment WHERE stage = 'live'`); n != 0 {
		t.Fatalf("%d ligne(s) écrites pendant que le verrou est tenu ailleurs, attendu 0", n)
	}
	held.Release()
	if err := <-done; err != nil {
		t.Fatalf("PrimeEnrichment : %v", err)
	}
	if n := count(t, impl.player, `SELECT count(*) FROM player_match_enrichment WHERE stage = 'live'`); n != 2 {
		t.Errorf("%d ligne(s) écrites après la libération, attendu 2", n)
	}
	w, err := dblease.AcquireWriter(nil, impl.paths.Player, dblease.KindPlayer, 0)
	if err != nil {
		t.Fatalf("verrou resté tenu après l'étape : %v", err)
	}
	w.Release()
}
