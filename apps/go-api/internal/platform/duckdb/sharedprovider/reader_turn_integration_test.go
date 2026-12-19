//go:build integration

package sharedprovider_test

import (
	"context"
	"errors"
	"expvar"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"levelup/go-api/internal/platform/duckdb/sharedprovider"
)

// nouveauProviderTour ouvre un provider sur une base neuve, fermé en fin de test.
func nouveauProviderTour(t *testing.T) sharedprovider.Provider {
	t.Helper()
	p, err := sharedprovider.New(setupSharedDB(t))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = p.Close() })
	return p
}

// attendreLecteursEnAttente attend que n lectures soient endormies sur le provider.
func attendreLecteursEnAttente(t *testing.T, p sharedprovider.Provider, n int) {
	t.Helper()
	limite := time.Now().Add(5 * time.Second)
	for sharedprovider.ReadersWaitingForTest(p) != n {
		if time.Now().After(limite) {
			t.Fatalf("lecteurs en attente : %d, attendu %d", sharedprovider.ReadersWaitingForTest(p), n)
		}
		time.Sleep(time.Millisecond)
	}
}

// TestLecteurEnAttente_PasseEntreDeuxRafales : un écrivain qui enchaîne des prises sans pause (il
// libère puis reprend aussitôt) ne prive pas un lecteur en attente de son tour : le lecteur est
// admis à la première libération qui suit son entrée en attente.
func TestLecteurEnAttente_PasseEntreDeuxRafales(t *testing.T) {
	const (
		prises     = 40
		dureePrise = 50 * time.Millisecond
	)
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	p := nouveauProviderTour(t)

	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	var liberees atomic.Int64
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < prises && ctx.Err() == nil; i++ {
			w, err := p.AcquireWriter(context.Background())
			if err != nil {
				t.Errorf("AcquireWriter prise %d: %v", i, err)
				return
			}
			time.Sleep(dureePrise)
			w.Release()
			liberees.Add(1)
		}
	}()

	// Le lecteur entre en attente pendant une prise (la troisième).
	for liberees.Load() < 2 || p.State() != sharedprovider.StateRW {
		time.Sleep(time.Millisecond)
	}
	avant := liberees.Load()
	_, release, err := p.Get(sharedprovider.WithSwapWaitBudget(context.Background(), 20*dureePrise))
	apres := liberees.Load()
	if err == nil {
		release()
	}
	stop()
	wg.Wait()
	if err != nil {
		t.Fatalf("Get : %v (%d prises libérées sans que le lecteur passe)", err, apres-avant)
	}
	if entre := apres - avant; entre > 1 {
		t.Fatalf("%d prises complètes entre l'appel du lecteur et son retour, attendu au plus 1", entre)
	}
}

// lecturesEnChaine joue trois Get successifs (chacun libéré, puis 20 ms de pause) pendant que
// l'écrivain enchaîne des prises, et rend le numéro de prise en cours à chaque retour.
func lecturesEnChaine(t *testing.T, p sharedprovider.Provider) [3]int64 {
	t.Helper()
	ctx, stop := context.WithCancel(context.Background())
	var demarrees atomic.Int64
	var wg sync.WaitGroup
	defer wg.Wait() // après stop (défers en ordre inverse)
	defer stop()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for ctx.Err() == nil {
			w, err := p.AcquireWriter(context.Background())
			if err != nil {
				t.Errorf("AcquireWriter: %v", err)
				return
			}
			demarrees.Add(1)
			time.Sleep(50 * time.Millisecond)
			w.Release()
		}
	}()

	for p.State() != sharedprovider.StateRW {
		time.Sleep(time.Millisecond)
	}
	var prises [3]int64
	for i := range prises {
		_, release, err := p.Get(sharedprovider.WithSwapWaitBudget(context.Background(), 2*time.Second))
		if err != nil {
			t.Fatalf("Get %d: %v", i+1, err)
		}
		prises[i] = demarrees.Load()
		release()
		time.Sleep(20 * time.Millisecond) // le temps qu'une page passe à sa lecture suivante
	}
	return prises
}

// TestLecteurEnAttente_ChaineDeLecturesDansLaFenetre : trois lectures successives passent dans la
// même ouverture quand la fenêtre de lecture est de 150 ms ; sans fenêtre, la deuxième attend la
// prise suivante.
func TestLecteurEnAttente_ChaineDeLecturesDansLaFenetre(t *testing.T) {
	t.Run("fenetre 150 ms", func(t *testing.T) {
		p := nouveauProviderTour(t)
		sharedprovider.SetReaderTurnForTest(p, 500*time.Millisecond, 150*time.Millisecond)
		if got := lecturesEnChaine(t, p); got[0] != got[1] || got[1] != got[2] {
			t.Fatalf("prises en cours aux trois retours = %v, attendu la même (une seule ouverture)", got)
		}
	})
	t.Run("sans fenetre", func(t *testing.T) {
		p := nouveauProviderTour(t)
		sharedprovider.SetReaderTurnForTest(p, 500*time.Millisecond, 0)
		if got := lecturesEnChaine(t, p); got[1] <= got[0] {
			t.Fatalf("prises en cours = %v, attendu que la deuxième lecture attende la prise suivante", got)
		}
	})
}

// TestTourDesLecteurs_SansAttenteAucunDelai : sans lecture en attente, des prises enchaînées ne
// durent pas plus longtemps avec le tour des lecteurs qu'avec les deux durées à zéro. Mesures
// alternées sur la même machine, meilleure série de chaque réglage (le bruit ne fait qu'allonger) ;
// tolérance de 20 % plus 30 ms.
func TestTourDesLecteurs_SansAttenteAucunDelai(t *testing.T) {
	p := nouveauProviderTour(t)
	serie := func(timeout, fenetre time.Duration) time.Duration {
		sharedprovider.SetReaderTurnForTest(p, timeout, fenetre)
		debut := time.Now()
		for i := 0; i < 20; i++ {
			w, err := p.AcquireWriter(context.Background())
			if err != nil {
				t.Fatalf("AcquireWriter: %v", err)
			}
			w.Release()
		}
		return time.Since(debut)
	}
	serie(0, 0) // échauffement
	sans, avec := time.Duration(1<<62), time.Duration(1<<62)
	for i := 0; i < 5; i++ {
		sans = min(sans, serie(0, 0))
		avec = min(avec, serie(500*time.Millisecond, 150*time.Millisecond))
	}
	if limite := sans + sans/5 + 30*time.Millisecond; avec > limite {
		t.Fatalf("20 prises sans lecteur : %v avec le tour des lecteurs, %v sans, limite %v", avec, sans, limite)
	}
}

// TestTourDesLecteurs_BorneExpiree : un lecteur retenu au-delà de la borne n'arrête pas
// l'écrivain : il continue, le compteur monte de 1 et un avertissement est écrit.
func TestTourDesLecteurs_BorneExpiree(t *testing.T) {
	p := nouveauProviderTour(t)
	sharedprovider.SetReaderTurnForTest(p, time.Millisecond, 150*time.Millisecond)
	logs := captureSlogJSON(t)
	rendre := sharedprovider.HoldWaitingReaderForTest(p)
	defer rendre()

	avant := sharedprovider.ReaderTurnTimeoutsForTest()
	w, err := p.AcquireWriter(context.Background())
	if err != nil {
		t.Fatalf("AcquireWriter : %v", err)
	}
	w.Release()
	if got := sharedprovider.ReaderTurnTimeoutsForTest() - avant; got != 1 {
		t.Errorf("compteur reader_turn_timeout_total : +%d, attendu +1", got)
	}
	if !strings.Contains(logs.String(), "tour des lecteurs expiré") {
		t.Errorf("aucun avertissement à l'expiration de la borne :\n%s", logs.String())
	}
}

// TestTourDesLecteurs_ContexteAnnule : le contexte de l'écrivain annulé pendant l'attente rend son
// erreur, le verrou d'écriture est rendu (une prise suivante réussit) et l'état reste « lecture ».
func TestTourDesLecteurs_ContexteAnnule(t *testing.T) {
	p := nouveauProviderTour(t)
	sharedprovider.SetReaderTurnForTest(p, 10*time.Second, 150*time.Millisecond)
	rendre := sharedprovider.HoldWaitingReaderForTest(p)

	ctx, annuler := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, annuler)
	if _, err := p.AcquireWriter(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("AcquireWriter : err = %v, attendu context.Canceled", err)
	}
	if got := p.State(); got != sharedprovider.StateRO {
		t.Fatalf("état = %v, attendu StateRO", got)
	}
	rendre()
	w, err := p.AcquireWriter(context.Background())
	if err != nil {
		t.Fatalf("prise suivante : %v (le verrou d'écriture n'a pas été rendu)", err)
	}
	w.Release()
}

// TestTourDesLecteurs_LecteurParti : un lecteur en attente dont le budget expire sort du compte ;
// l'écrivain suivant ne l'attend pas.
func TestTourDesLecteurs_LecteurParti(t *testing.T) {
	p := nouveauProviderTour(t)
	sharedprovider.SetReaderTurnForTest(p, 10*time.Second, 10*time.Second)

	w, err := p.AcquireWriter(context.Background())
	if err != nil {
		t.Fatalf("AcquireWriter : %v", err)
	}
	budget := sharedprovider.WithSwapWaitBudget(context.Background(), 50*time.Millisecond)
	if _, _, err := p.Get(budget); !errors.Is(err, sharedprovider.ErrSwapTimeout) {
		t.Fatalf("Get : err = %v, attendu ErrSwapTimeout", err)
	}
	if got := sharedprovider.ReadersWaitingForTest(p); got != 0 {
		t.Fatalf("lecteurs en attente après expiration de leur budget : %d, attendu 0", got)
	}
	w.Release()

	debut := time.Now()
	w, err = p.AcquireWriter(context.Background())
	if err != nil {
		t.Fatalf("prise suivante : %v", err)
	}
	w.Release()
	if d := time.Since(debut); d > 2*time.Second {
		t.Fatalf("la prise suivante a duré %v : elle a attendu un lecteur parti", d)
	}
}

// TestTourDesLecteurs_FermetureEtErreur : Close et l'état d'erreur (réouverture refusée) vident le
// compte d'attente ; aucun lecteur ne reste bloqué.
func TestTourDesLecteurs_FermetureEtErreur(t *testing.T) {
	lecteur := func(p sharedprovider.Provider, wg *sync.WaitGroup) <-chan error {
		sortie := make(chan error, 1)
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, err := p.Get(context.Background())
			sortie <- err
		}()
		return sortie
	}
	fini := func(t *testing.T, wg *sync.WaitGroup) {
		t.Helper()
		termine := make(chan struct{})
		go func() { wg.Wait(); close(termine) }()
		select {
		case <-termine:
		case <-time.After(5 * time.Second):
			t.Fatal("un lecteur reste bloqué")
		}
	}

	t.Run("close", func(t *testing.T) {
		p := nouveauProviderTour(t)
		w, err := p.AcquireWriter(context.Background())
		if err != nil {
			t.Fatalf("AcquireWriter : %v", err)
		}
		var wg sync.WaitGroup
		sortie := lecteur(p, &wg)
		attendreLecteursEnAttente(t, p, 1)
		_ = p.Close()
		fini(t, &wg)
		if err := <-sortie; !errors.Is(err, sharedprovider.ErrProviderClosed) {
			t.Errorf("Get après Close : err = %v, attendu ErrProviderClosed", err)
		}
		if got := sharedprovider.ReadersWaitingForTest(p); got != 0 {
			t.Errorf("lecteurs en attente après Close : %d", got)
		}
		w.Release()
	})

	t.Run("erreur de reouverture", func(t *testing.T) {
		p := nouveauProviderTour(t)
		sharedprovider.SetRetryBaseBackoffForTest(p, 20*time.Millisecond)
		w, err := p.AcquireWriter(context.Background())
		if err != nil {
			t.Fatalf("AcquireWriter : %v", err)
		}
		var wg sync.WaitGroup
		sortie := lecteur(p, &wg)
		attendreLecteursEnAttente(t, p, 1)
		sharedprovider.SetFailNextReopenForTest(p, true)
		w.Release()
		fini(t, &wg)
		if err := <-sortie; err != nil && !errors.Is(err, sharedprovider.ErrSwapFailed) {
			t.Errorf("Get pendant l'état d'erreur : err = %v, attendu ErrSwapFailed ou un succès après reprise", err)
		}
		if got := sharedprovider.ReadersWaitingForTest(p); got != 0 {
			t.Errorf("lecteurs en attente après l'état d'erreur : %d", got)
		}
	})
}

// dureeSwapRoVersRwMs rend le compteur process-wide shared_provider_swap_duration_ms_total{ro_to_rw}.
func dureeSwapRoVersRwMs(t *testing.T) int64 {
	t.Helper()
	m, ok := expvar.Get("shared_provider_swap_duration_ms_total").(*expvar.Map)
	if !ok {
		t.Fatal("compteur shared_provider_swap_duration_ms_total absent")
	}
	n, ok := m.Get("ro_to_rw").(*expvar.Int)
	if !ok {
		t.Fatal("compteur ro_to_rw absent")
	}
	return n.Value()
}

// TestTourDesLecteurs_NeCompteJamaisDansLaDureeDeLaBascule : la durée d'une bascule RO→RW
// (compteur et ligne « swap RO→RW terminé ») démarre APRÈS le tour des lecteurs : l'attente volontaire
// d'un lecteur n'est pas du temps de bascule.
func TestTourDesLecteurs_NeCompteJamaisDansLaDureeDeLaBascule(t *testing.T) {
	const attenteDuLecteur = 400 * time.Millisecond
	p := nouveauProviderTour(t)
	sharedprovider.SetReaderTurnForTest(p, 5*time.Second, 0)
	rendre := sharedprovider.HoldWaitingReaderForTest(p)
	time.AfterFunc(attenteDuLecteur, rendre)

	avant := dureeSwapRoVersRwMs(t)
	debut := time.Now()
	w, err := p.AcquireWriter(context.Background())
	if err != nil {
		t.Fatalf("AcquireWriter : %v", err)
	}
	total := time.Since(debut)
	w.Release()
	if total < attenteDuLecteur-50*time.Millisecond {
		t.Fatalf("AcquireWriter a pris %v : le tour des lecteurs (%v) n'a pas eu lieu", total, attenteDuLecteur)
	}
	if bascule := time.Duration(dureeSwapRoVersRwMs(t)-avant) * time.Millisecond; bascule > attenteDuLecteur/2 {
		t.Fatalf("durée de bascule comptée = %v pour une prise de %v : elle inclut l'attente du tour des lecteurs", bascule, total)
	}
}
