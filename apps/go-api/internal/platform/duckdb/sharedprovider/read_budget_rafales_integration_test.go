//go:build integration

package sharedprovider_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"levelup/go-api/internal/platform/duckdb/sharedprovider"
)

// Les durées reproduisent à l'échelle 1/10 la mesure du bureau (rafales de 2 s enchaînées, budget de 3 s,
// fenêtre de lecture de 150 ms) : le rapport rafale / budget et rafale / fenêtre est gardé.
const (
	rafaleEchelle    = 200 * time.Millisecond
	budgetEchelle    = 300 * time.Millisecond
	fenetreEchelle   = 15 * time.Millisecond
	pauseEntreLectes = 30 * time.Millisecond // une page traite sa lecture avant d'émettre la suivante
)

// enchainerRafales fait tenir l'écrivain par rafales de `duree`, sans pause autre que le tour des lecteurs,
// jusqu'à l'annulation de ctx. Rend le nombre de prises faites.
func enchainerRafales(ctx context.Context, t *testing.T, p sharedprovider.Provider, duree time.Duration) (*atomic.Int64, func()) {
	t.Helper()
	var prises atomic.Int64
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for ctx.Err() == nil {
			w, err := p.AcquireWriter(context.Background())
			if err != nil {
				t.Errorf("AcquireWriter: %v", err)
				return
			}
			prises.Add(1)
			time.Sleep(duree)
			w.Release()
		}
	}()
	return &prises, wg.Wait
}

// attendreDebutDePrise rend la main juste après le début d'une prise de l'écrivain.
func attendreDebutDePrise(p sharedprovider.Provider, apres int64, prises *atomic.Int64) {
	for prises.Load() <= apres || p.State() != sharedprovider.StateRW {
		time.Sleep(time.Millisecond)
	}
}

// TestBudgetRequete_SuiteDeLecturesPendantRafalesEnchainees : une requête qui enchaîne des lectures
// pendant que l'écrivain enchaîne des rafales d'une durée inférieure au budget attend la fin de la rafale
// en cours à chaque lecture, sans expirer.
//
// Cause nommée : la borne du budget est posée UNE fois, à la première attente de la requête, puis ne
// bouge plus. Une lecture qui arrive après la fenêtre de lecture (la page a traité la précédente) trouve
// la rafale suivante déjà commencée et attend la fin de celle-ci : la deuxième attente d'une même requête
// se termine à environ deux rafales après la première, au-delà de la borne (une rafale + une rafale >
// budget), alors que chaque attente prise seule est plus courte que le budget.
func TestBudgetRequete_SuiteDeLecturesPendantRafalesEnchainees(t *testing.T) {
	p := nouveauProviderTour(t)
	sharedprovider.SetReaderTurnForTest(p, 500*time.Millisecond, fenetreEchelle)

	stop, arret := context.WithCancel(context.Background())
	prises, attendreFin := enchainerRafales(stop, t, p, rafaleEchelle)
	defer attendreFin()
	defer arret()

	attendreDebutDePrise(p, 1, prises)
	requete := sharedprovider.WithSwapWaitBudget(context.Background(), budgetEchelle)
	for i := 1; i <= 4; i++ {
		debut := time.Now()
		_, release, err := p.Get(requete)
		if err != nil {
			t.Fatalf("lecture %d de la requête : %v après %v d'attente (rafale %v, budget %v) ; expirée alors qu'une rafale seule est plus courte que le budget",
				i, err, time.Since(debut).Round(time.Millisecond), rafaleEchelle, budgetEchelle)
		}
		release()
		time.Sleep(pauseEntreLectes)
	}
}

// TestBudgetRequete_LectureQuiNeProgressePasExpire : le budget garde son rôle d'arrêt : une attente
// continue plus longue que le budget (écrivain bloqué) expire, et une fois expiré le budget de la
// requête ne se rend pas.
func TestBudgetRequete_LectureQuiNeProgressePasExpire(t *testing.T) {
	p := nouveauProviderTour(t)
	w, err := p.AcquireWriter(context.Background())
	if err != nil {
		t.Fatalf("AcquireWriter: %v", err)
	}
	defer w.Release()

	requete := sharedprovider.WithSwapWaitBudget(context.Background(), budgetEchelle)
	for i := 1; i <= 2; i++ {
		if _, _, err := p.Get(requete); !errors.Is(err, sharedprovider.ErrSwapTimeout) {
			t.Fatalf("lecture %d = %v, attendu ErrSwapTimeout", i, err)
		}
	}
}

// TestRafalesEnchainees_EcrivainProgresseSousLecturesContinues : des requêtes qui lisent sans cesse
// n'affament pas l'écrivain, et une lecture sans budget (côté synchronisation) passe à chaque rafale.
func TestRafalesEnchainees_EcrivainProgresseSousLecturesContinues(t *testing.T) {
	p := nouveauProviderTour(t)
	sharedprovider.SetReaderTurnForTest(p, 500*time.Millisecond, fenetreEchelle)

	stop, arret := context.WithCancel(context.Background())
	prises, attendreFin := enchainerRafales(stop, t, p, rafaleEchelle/4)
	defer attendreFin()
	defer arret()

	fin := time.Now().Add(2 * time.Second)
	var lectures, expirees int
	for time.Now().Before(fin) {
		ctx := context.Background() // sans budget : lecture de la synchronisation
		if lectures%2 == 0 {
			ctx = sharedprovider.WithSwapWaitBudget(ctx, budgetEchelle)
		}
		_, release, err := p.Get(ctx)
		if err != nil {
			expirees++
		} else {
			release()
		}
		lectures++
		time.Sleep(pauseEntreLectes)
	}
	if expirees > 0 {
		t.Fatalf("%d lectures expirées sur %d", expirees, lectures)
	}
	// Une prise dure 50 ms : 2 s de lectures continues laissent au moins quelques prises.
	if got := prises.Load(); got < 5 {
		t.Fatalf("écrivain affamé : %d prises en 2 s de lectures continues", got)
	}
}
