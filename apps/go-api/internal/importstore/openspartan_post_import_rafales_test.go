package importstore

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"levelup/go-api/internal/platform/dblease"
	"levelup/go-api/internal/platform/duckdb/sharedprovider"
)

// lecteurTenu : un fournisseur dont chaque lecture de la base partagée signale son ouverture puis attend d'être
// libérée, pour tenir la phase de lecture et de calcul d'une étape ouverte.
type lecteurTenu struct {
	sharedprovider.Provider
	ouverte chan struct{}
	liberer chan struct{}
}

func (p *lecteurTenu) Get(ctx context.Context) (*sql.DB, func(), error) {
	db, release, err := p.Provider.Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	p.ouverte <- struct{}{}
	<-p.liberer
	return db, release, nil
}

func nouveauLecteurTenu(t *testing.T) *lecteurTenu {
	t.Helper()
	return &lecteurTenu{
		Provider: sharedprovider.FromInMemoryDB(sharedMemoryDB(t), ""),
		ouverte:  make(chan struct{}, 1), liberer: make(chan struct{}, 1),
	}
}

func attendreOuverture(t *testing.T, p *lecteurTenu) {
	t.Helper()
	select {
	case <-p.ouverte:
	case <-time.After(5 * time.Second):
		t.Fatal("la lecture de la base partagée ne s'ouvre pas")
	}
}

// Pendant la lecture de l'historique et le calcul des notes, le verrou du joueur est rendu : un autre demandeur
// l'obtient tout de suite ; le calcul le reprend pour sa rafale d'écriture.
func TestPostImportSession_NotesLeVerrouEstRenduPendantLeCalcul(t *testing.T) {
	prov := nouveauLecteurTenu(t)
	session := openPostImportSession(t, prov)
	path := session.(*postImportSession).paths.Player

	fini := make(chan error, 1)
	go func() { _, err := session.ComputePerfScores(context.Background(), "x", false); fini <- err }()
	attendreOuverture(t, prov)

	w, err := dblease.AcquireWriter(nil, path, dblease.KindPlayer, 0)
	if err != nil {
		t.Fatalf("verrou du joueur tenu pendant le calcul des notes : %v", err)
	}
	w.Release()

	prov.liberer <- struct{}{}
	select {
	case err := <-fini:
		if err != nil {
			t.Fatalf("ComputePerfScores : %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("le calcul des notes ne se termine pas")
	}
}

// Un verrou pris ailleurs pendant le calcul fait refuser la reprise : le calcul s'arrête sur une cause de verrou,
// sans écrire.
func TestPostImportSession_NotesRepriseRefusee(t *testing.T) {
	prov := nouveauLecteurTenu(t)
	session := openPostImportSession(t, prov)
	path := session.(*postImportSession).paths.Player

	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()
	fini := make(chan error, 1)
	go func() { _, err := session.ComputePerfScores(ctx, "x", false); fini <- err }()
	attendreOuverture(t, prov)

	autre, err := dblease.AcquireWriter(nil, path, dblease.KindPlayer, 0)
	if err != nil {
		t.Fatalf("prise par un autre écrivain : %v", err)
	}
	defer autre.Release()
	prov.liberer <- struct{}{}

	select {
	case err := <-fini:
		if !errors.Is(err, dblease.ErrDBLocked) {
			t.Fatalf("err = %v, attendu une cause %v", err, dblease.ErrDBLocked)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("le calcul des notes ne se termine pas")
	}
}
