//go:build integration

package sharedprovider_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"levelup/go-api/internal/platform/duckdb/sharedprovider"
	"levelup/go-api/internal/platform/readbusy"
)

// TestProvider_ExpirationDeLecture_MarqueLaRequete_integration : une vraie lecture qui expire
// pendant qu'un écrivain tient la base rend ErrSwapTimeout ET pose le marqueur readbusy de la
// requête ; une lecture qui réussit le laisse intact.
func TestProvider_ExpirationDeLecture_MarqueLaRequete_integration(t *testing.T) {
	path := setupSharedDB(t)
	p, err := sharedprovider.New(path)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = p.Close() }()
	sharedprovider.SetReadyTimeoutForTest(p, 5*time.Second)

	// Lecture réussie, base libre : aucun marqueur.
	requeteSaine := readbusy.With(context.Background())
	_, release, err := p.Get(sharedprovider.WithSwapWaitBudget(requeteSaine, 150*time.Millisecond))
	if err != nil {
		t.Fatalf("Get base libre: %v", err)
	}
	release()
	if readbusy.Seen(requeteSaine) {
		t.Fatal("une lecture réussie ne doit pas marquer la requête")
	}

	// Un écrivain tient la base bien au-delà du budget de la requête.
	w, err := p.AcquireWriter(context.Background())
	if err != nil {
		t.Fatalf("AcquireWriter: %v", err)
	}
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		time.Sleep(600 * time.Millisecond)
		w.Release()
	}()

	requete := readbusy.With(context.Background())
	_, release, err = p.Get(sharedprovider.WithSwapWaitBudget(requete, 100*time.Millisecond))
	if err == nil {
		release()
		t.Fatal("Get pendant l'écriture aurait dû expirer")
	}
	if !errors.Is(err, sharedprovider.ErrSwapTimeout) {
		t.Fatalf("Get = %v, attendu ErrSwapTimeout", err)
	}
	if !readbusy.Seen(requete) {
		t.Error("l'expiration doit marquer la requête (readbusy.Seen)")
	}
	if readbusy.Seen(requeteSaine) {
		t.Error("le marqueur d'une autre requête ne doit pas bouger")
	}
	<-writerDone
}

// TestProvider_FournisseurFerme_MarqueLaRequete_integration : un Get qui rend ErrProviderClosed
// marque la requête, comme une expiration : le prédicat dbfault.IsSharedSwapContention range
// cette erreur parmi les « base momentanément indisponible ».
func TestProvider_FournisseurFerme_MarqueLaRequete_integration(t *testing.T) {
	path := setupSharedDB(t)
	p, err := sharedprovider.New(path)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := p.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	requete := readbusy.With(context.Background())
	_, release, err := p.Get(requete)
	if release != nil {
		release()
	}
	if !errors.Is(err, sharedprovider.ErrProviderClosed) {
		t.Fatalf("Get = %v, attendu ErrProviderClosed", err)
	}
	if !readbusy.Seen(requete) {
		t.Error("ErrProviderClosed doit marquer la requête (readbusy.Seen)")
	}
}

// TestProvider_EtatErreur_MarqueLaRequete_integration : un Get en StateError (réouverture RO
// échouée après une prise d'écriture, récupération en cours) rend ErrSwapFailed et marque la requête.
func TestProvider_EtatErreur_MarqueLaRequete_integration(t *testing.T) {
	path := setupSharedDB(t)
	p, err := sharedprovider.New(path)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = p.Close() }()
	// Backoff long : le fournisseur reste en StateError le temps du Get.
	sharedprovider.SetRetryBaseBackoffForTest(p, 5*time.Second)
	sharedprovider.SetFailNextReopenForTest(p, true)

	w, err := p.AcquireWriter(context.Background())
	if err != nil {
		t.Fatalf("AcquireWriter: %v", err)
	}
	w.Release()
	if got := p.State(); got != sharedprovider.StateError {
		t.Fatalf("state = %v, attendu StateError", got)
	}

	requete := readbusy.With(context.Background())
	_, release, err := p.Get(requete)
	if release != nil {
		release()
	}
	if !errors.Is(err, sharedprovider.ErrSwapFailed) {
		t.Fatalf("Get = %v, attendu ErrSwapFailed", err)
	}
	if !readbusy.Seen(requete) {
		t.Error("ErrSwapFailed doit marquer la requête (readbusy.Seen)")
	}
}
