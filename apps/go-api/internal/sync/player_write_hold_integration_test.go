//go:build integration

package sync

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/platform/dblease"
	"levelup/go-api/internal/sync/playerhold"
	"levelup/go-api/internal/sync/replayartifacts"
)

// journalDuVerrou note, dans l'ordre, des repères du pipeline et l'état du verrou de la base du
// joueur vu à chaque lecture de la base partagée (prise d'essai sans attente : tenu = refusée).
type journalDuVerrou struct {
	mu      sync.Mutex
	path    string
	shared  *sql.DB
	entrees []string // "lecture:tenu", "lecture:libre", ou un repère ("film", "medias")
}

func (j *journalDuVerrou) noter(s string) {
	j.mu.Lock()
	j.entrees = append(j.entrees, s)
	j.mu.Unlock()
}

func (j *journalDuVerrou) lire(context.Context) (*sql.DB, func(), error) {
	if essaiDeVerrouJoueur(j.path) {
		j.noter("lecture:libre")
	} else {
		j.noter("lecture:tenu")
	}
	return j.shared, func() {}, nil
}

func (j *journalDuVerrou) ecrire(context.Context) (*sql.DB, func(), error) {
	return j.shared, func() {}, nil
}

// TestPostSync_VerrouRenduPendantLEtapeFilm — S.1a. Pendant l'étape film (1.58, bloquée dans le
// test), un écrivain court obtient le verrou de la base du joueur en moins de 200 ms et la prise de
// la persistance des matchs (AcquireLeaseCtx, 30 s) aboutit aussitôt ; le balayage des médias tourne
// verrou rendu ; toutes les lectures faites par les étapes qui écrivent la base du joueur (avant les
// films, après la reprise) voient le verrou tenu ; à la fin du pipeline le verrou est tenu.
func TestPostSync_VerrouRenduPendantLEtapeFilm(t *testing.T) {
	playerDB, sharedDB := newInMemoryDBs(t)
	path := filepath.Join(t.TempDir(), "stats.duckdb")
	journal := &journalDuVerrou{path: path, shared: sharedDB}

	dansLeFilm := make(chan struct{})
	reprendre := make(chan struct{})
	e := &SyncEngine{gamertag: "TestPlayer", xuid: "1234567890123456"}
	e.replayArtifacts = &replayartifacts.Hook{Location: func() string {
		journal.noter("film")
		close(dansLeFilm)
		<-reprendre
		return "off"
	}}
	mediasVerrouLibre := false
	e.mediaHook = func(context.Context) {
		journal.noter("medias")
		mediasVerrouLibre = essaiDeVerrouJoueur(path)
	}

	hold, err := playerhold.Acquire(context.Background(), path, "essai")
	if err != nil {
		t.Fatal(err)
	}
	defer hold.Release()
	shared := NewBurstSharedAccess(journal.ecrire, journal.lire, "test_postsync")

	fini := make(chan domain.PostSyncResult, 1)
	go func() {
		fini <- e.runPostSyncPipeline(context.Background(), playerDB, hold, shared, &mockHaloClient{}, nil)
	}()

	select {
	case <-dansLeFilm:
	case <-time.After(60 * time.Second):
		t.Fatal("le pipeline n'a pas atteint l'étape film")
	}
	court, err := dblease.AcquireWriter(nil, path, dblease.KindPlayer, 200*time.Millisecond)
	if err != nil {
		close(reprendre)
		t.Fatalf("étape film : un écrivain court doit obtenir le verrou, err=%v", err)
	}
	court.Release()
	debut := time.Now()
	ctxPersist, annuler := context.WithTimeout(context.Background(), 30*time.Second)
	defer annuler()
	rendre, err := dblease.AcquireLeaseCtx(ctxPersist, path)
	if err != nil {
		close(reprendre)
		t.Fatalf("étape film : la prise de la persistance des matchs doit aboutir, err=%v", err)
	}
	if attente := time.Since(debut); attente > time.Second {
		t.Errorf("étape film : persistance des matchs servie en %v, attendu immédiat", attente)
	}
	rendre()
	close(reprendre)

	r := <-fini
	if len(r.FatalErrors) > 0 {
		t.Fatalf("pipeline : erreurs %v", r.FatalErrors)
	}
	if !mediasVerrouLibre {
		t.Error("balayage des médias : le verrou de la base joueur doit être rendu")
	}
	if essaiDeVerrouJoueur(path) {
		t.Error("fin du pipeline : le verrou doit être tenu (repris avant les succès)")
	}
	verifierLecturesSousVerrou(t, journal.entrees)
}

// verifierLecturesSousVerrou : toute lecture notée avant le repère « film » (étapes qui écrivent la
// base du joueur) ou après le repère « medias » (succès, préparation du match) voit le verrou tenu ;
// au moins une lecture tombe dans chacune de ces deux parties ; entre « film » et « medias », une
// lecture au moins voit le verrou tenu (notes rejouées et citations, après la reprise).
func verifierLecturesSousVerrou(t *testing.T, entrees []string) {
	t.Helper()
	partie, avant, entre, apres := 0, 0, 0, 0
	for _, e := range entrees {
		switch e {
		case "film":
			partie = 1
		case "medias":
			partie = 2
		case "lecture:libre":
			if partie != 1 {
				t.Errorf("lecture verrou rendu hors des étapes film et médias (journal %v)", entrees)
			}
		case "lecture:tenu":
			switch partie {
			case 0:
				avant++
			case 1:
				entre++
			default:
				apres++
			}
		}
	}
	if avant == 0 || entre == 0 || apres == 0 {
		t.Errorf("lectures sous verrou : avant les films %d, après la reprise %d, après les médias %d — attendu au moins une chacune (journal %v)",
			avant, entre, apres, entrees)
	}
}

// TestPostSync_RepriseRefuseeNEcritRien — S.1a. Verrou pris par un autre écrivain pendant l'étape
// film et contexte qui expire : le pipeline s'arrête avant 1.585, ne fait tourner ni les médias ni
// les succès, le dit dans FatalErrors et compte le refus.
func TestPostSync_RepriseRefuseeNEcritRien(t *testing.T) {
	playerDB, sharedDB := newInMemoryDBs(t)
	path := filepath.Join(t.TempDir(), "stats.duckdb")
	journal := &journalDuVerrou{path: path, shared: sharedDB}

	var autre *dblease.LeasedWriter
	ctx, annuler := context.WithCancel(context.Background())
	defer annuler()
	e := &SyncEngine{gamertag: "TestPlayer", xuid: "1234567890123456"}
	e.replayArtifacts = &replayartifacts.Hook{Location: func() string {
		var err error
		if autre, err = dblease.AcquireWriter(nil, path, dblease.KindPlayer, time.Second); err != nil {
			t.Errorf("étape film : verrou indisponible pour l'autre écrivain : %v", err)
		}
		annuler() // la reprise ne pourra qu'échouer : contexte fini, verrou tenu ailleurs
		return "off"
	}}
	mediasLances := false
	e.mediaHook = func(context.Context) { mediasLances = true }

	hold, err := playerhold.Acquire(context.Background(), path, "essai")
	if err != nil {
		t.Fatal(err)
	}
	defer hold.Release()
	avant := observability.LoadCounter(playerhold.CounterRefused)
	r := e.runPostSyncPipeline(ctx, playerDB, hold, NewBurstSharedAccess(journal.ecrire, journal.lire, "test_postsync"),
		&mockHaloClient{}, nil)
	if autre != nil {
		autre.Release()
	}

	if mediasLances {
		t.Error("reprise refusée : les étapes restantes ne doivent pas tourner")
	}
	for _, st := range r.StepTimings {
		if st.Step == "scoring_replay" || st.Step == "citations" || st.Step == "achievements" || st.Step == "snapshot_readiness" {
			t.Errorf("reprise refusée : étape %q exécutée", st.Step)
		}
	}
	if len(r.FatalErrors) == 0 {
		t.Error("reprise refusée : le résultat doit le dire (FatalErrors)")
	}
	if got := observability.LoadCounter(playerhold.CounterRefused) - avant; got < 1 {
		t.Errorf("reprise refusée : compteur +%d, attendu au moins +1", got)
	}
}

// TestReopenForPostSync_TenueRefuseeRienNEstEcrit — S.1a, ancien moteur après la vidange de la
// file : verrou de la base du joueur tenu ailleurs et contexte qui expire, le post-sync est sauté
// (base joueur nil), l'échec est dans les erreurs du résultat (statut non « success ») et compté ; le writer partagé
// n'est jamais pris (sa base n'est pas créée) ; plus rien n'est tenu après la libération.
func TestReopenForPostSync_TenueRefuseeRienNEstEcrit(t *testing.T) {
	dir := t.TempDir()
	e := &SyncEngine{
		gamertag:     "TestPlayer",
		xuid:         "1234567890123456",
		playerDBPath: filepath.Join(dir, "stats.duckdb"),
		sharedDBPath: filepath.Join(dir, "shared_matches_v2.duckdb"),
	}
	tenu, err := dblease.AcquireWriter(nil, e.playerDBPath, dblease.KindPlayer, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	avant := observability.LoadCounter(playerhold.CounterRefused)
	ctx, annuler := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer annuler()
	var result domain.SyncResult
	post, fermer := e.reopenForPostSync(ctx, &result)
	fermer()
	tenu.Release()

	if post.playerDB != nil || post.hold != nil {
		t.Fatal("tenue refusée : le post-sync doit être sauté (aucune base joueur rendue)")
	}
	if len(result.Errors) == 0 || result.Status() == "success" {
		t.Errorf("tenue refusée : le résultat doit porter l'erreur (comme une reprise refusée dans le pipeline), erreurs=%v statut=%s", result.Errors, result.Status())
	}
	if got := observability.LoadCounter(playerhold.CounterRefused) - avant; got != 1 {
		t.Errorf("tenue refusée : compteur +%d, attendu +1", got)
	}
	if _, err := os.Stat(e.sharedDBPath); !os.IsNotExist(err) {
		t.Errorf("tenue refusée : la base partagée ne doit pas être ouverte (stat err=%v)", err)
	}
	libre, err := playerhold.Acquire(context.Background(), e.playerDBPath, "essai")
	if err != nil {
		t.Fatalf("après l'échec, rien ne doit rester tenu : %v", err)
	}
	libre.Release()
}
