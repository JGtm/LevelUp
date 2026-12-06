//go:build cgo

package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/platform/dblease"
	"levelup/go-api/internal/sync/playerhold"
)

// basePourOuvreur prépare le dossier de la base d'un joueur de test et rend son chemin.
func basePourOuvreur(t *testing.T, pr *titlePkg.PathResolver) string {
	t.Helper()
	path := pr.PlayerDBPath(titlePkg.DefaultSlug, "Joueur")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestPostSyncPlayerOpener_TenueRenduePuisReprise : la base joueur du post-sync V2 s'ouvre sous la
// tenue du joueur. Verrou tenu à l'ouverture : un autre écrivain attend. Verrou rendu par le
// pipeline (étapes film) : un écrivain court passe, mais un autre travail long attend encore le tour.
// Verrou repris : l'écrivain court attend de nouveau. Fermeture : tout est rendu.
func TestPostSyncPlayerOpener_TenueRenduePuisReprise(t *testing.T) {
	pr := titlePkg.NewPathResolver(t.TempDir())
	ouvrir := postSyncPlayerOpener(pr, titlePkg.DefaultSlug)
	path := basePourOuvreur(t, pr)

	db, hold, fermer, err := ouvrir(context.Background(), "Joueur")
	if err != nil || db == nil || hold == nil {
		t.Fatalf("ouverture : db=%v hold=%v err=%v", db, hold, err)
	}
	if _, err := dblease.AcquireWriter(nil, path, dblease.KindPlayer, 50*time.Millisecond); !errors.Is(err, dblease.ErrDBLocked) {
		t.Fatalf("verrou à l'ouverture : err=%v, attendu ErrDBLocked", err)
	}

	hold.Yield(context.Background(), "kill_source")
	court, err := dblease.AcquireWriter(nil, path, dblease.KindPlayer, 200*time.Millisecond)
	if err != nil {
		t.Fatalf("verrou rendu : un écrivain court doit passer, err=%v", err)
	}
	court.Release()
	ctxLong, annulerLong := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer annulerLong()
	if autre, err := playerhold.Acquire(ctxLong, path, "essai"); err == nil {
		autre.Release()
		t.Fatal("verrou rendu : un autre travail long ne doit pas obtenir le tour pendant le post-sync")
	}

	if err := hold.Resume(context.Background(), "scoring_replay"); err != nil {
		t.Fatalf("reprise : %v", err)
	}
	if _, err := dblease.AcquireWriter(nil, path, dblease.KindPlayer, 50*time.Millisecond); !errors.Is(err, dblease.ErrDBLocked) {
		t.Fatalf("verrou repris : err=%v, attendu ErrDBLocked", err)
	}

	fermer()
	w, err := dblease.AcquireWriter(nil, path, dblease.KindPlayer, time.Second)
	if err != nil {
		t.Fatalf("verrou après fermeture : %v", err)
	}
	w.Release()
	apres, err := playerhold.Acquire(context.Background(), path, "essai")
	if err != nil {
		t.Fatalf("tour après fermeture : %v", err)
	}
	apres.Release()

	// Base tenue ailleurs et contexte qui expire : l'ouverture échoue proprement, sans base ouverte ni
	// tenue (le tour pris avant l'échec du verrou est rendu).
	tenu, _ := dblease.AcquireWriter(nil, path, dblease.KindPlayer, time.Second)
	ctx, annuler := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer annuler()
	if _, h, _, err := ouvrir(ctx, "Joueur"); err == nil || h != nil {
		t.Fatalf("base tenue et contexte expiré : err=%v hold=%v, une erreur sans tenue est attendue", err, h)
	}
	tenu.Release()
	libre, err := playerhold.Acquire(context.Background(), path, "essai")
	if err != nil {
		t.Fatalf("tour rendu après l'échec de l'ouverture : %v", err)
	}
	libre.Release()
}

// TestHistoryPlayerOpener_TientLeVerrouJusquALaFermeture : l'ouvreur de l'état de l'historique
// (écriture courte) tient le verrou d'écriture du joueur jusqu'à sa fermeture ; un autre écrivain
// attend et passe dès la fermeture.
func TestHistoryPlayerOpener_TientLeVerrouJusquALaFermeture(t *testing.T) {
	pr := titlePkg.NewPathResolver(t.TempDir())
	ouvrir := historyPlayerOpener(pr, titlePkg.DefaultSlug)
	path := basePourOuvreur(t, pr)

	db, fermer, err := ouvrir(context.Background(), "Joueur")
	if err != nil || db == nil {
		t.Fatalf("ouverture : db=%v err=%v", db, err)
	}
	if _, err := dblease.AcquireWriter(nil, path, dblease.KindPlayer, 50*time.Millisecond); !errors.Is(err, dblease.ErrDBLocked) {
		t.Fatalf("verrou pendant l'écriture : err=%v, attendu ErrDBLocked", err)
	}
	fermer()
	w, err := dblease.AcquireWriter(nil, path, dblease.KindPlayer, time.Second)
	if err != nil {
		t.Fatalf("verrou après fermeture : %v", err)
	}
	w.Release()

	tenu, _ := dblease.AcquireWriter(nil, path, dblease.KindPlayer, time.Second)
	defer tenu.Release()
	ctx, annuler := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer annuler()
	if _, _, err := ouvrir(ctx, "Joueur"); err == nil {
		t.Fatal("base tenue et contexte expiré : une erreur est attendue")
	}
}
