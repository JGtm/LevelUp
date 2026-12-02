package replay3d_test

// prep_film_test.go — un match dont le film n'est pas encore à l'archive reste en file et reprend seul quand le film
// arrive ; la reprise est bornée et comptée.

import (
	"context"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/service/replay3d"
)

// filmArchive simule l'archive des films : le film d'un match n'y est qu'une fois posé.
type filmArchive struct {
	present atomic.Bool
	reads   atomic.Int64
}

func (a *filmArchive) read(_, id string) ([]byte, error) {
	a.reads.Add(1)
	if !a.present.Load() {
		return nil, domain.ErrReplay3DFilmMissing
	}
	return []byte("chunk0-" + id), nil
}

// filmRetryEvery est le délai de reprise des tests : l'horloge de la file est figée, la reprise n'a lieu que
// lorsque le test avance l'horloge (filmStep), jamais parce qu'un délai réel s'est écoulé.
const (
	filmRetryEvery = time.Hour
	filmStep       = 2 * filmRetryEvery
)

func withFilmArchive(a *filmArchive, maxRetries int) func(*replay3d.PrepConfig) {
	return func(p *replay3d.PrepConfig) {
		p.ReadChunk0 = a.read
		p.FilmRetryEvery = filmRetryEvery
		p.FilmMaxRetries = maxRetries
	}
}

// waitFilmRetry attend que la file tienne la demande « en attente du film » après sa k-ième lecture. L'horloge de
// la file est figée : tant que le test ne l'avance pas, la reprise suivante n'a pas lieu et le nombre de lectures
// ne bouge pas. Une demande dont l'heure de reprise est passée n'est plus dite en attente : l'attente vue ici est
// donc celle de la lecture k, jamais celle de la lecture précédente.
func waitFilmRetry(t *testing.T, h *harness, a *filmArchive, k int64) {
	t.Helper()
	eventually(t, "attente du film après la lecture "+strconv.FormatInt(k, 10), func() bool {
		q := h.desktop().Queue
		return a.reads.Load() == k && len(q) == 1 && q[0].WaitingFor == domain.Replay3DWaitFilm
	})
}

// Le film arrive après la première lecture : le match se prépare sans que le joueur ait rien demandé, et pendant
// l'attente la page lit un texte vrai (le rejeu se prépare dès que le film y est).
func TestFilmAbsent_LaPreparationReprendQuandLeFilmArrive(t *testing.T) {
	a := &filmArchive{}
	h := newHarness(t, withFilmArchive(a, 50))
	h.setClock(t0)
	h.match("m00", t0)
	h.start()
	before := observability.LoadCounter(replay3d.MetricFilmRetried)

	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})

	waitFilmRetry(t, h, a, 1)
	st := h.state("m00").Standard
	want := i18n.Msg(i18n.FromContext(context.Background()), "replay3d.failed.film_missing", nil)
	if st.State != domain.Replay3DBuildFailed || !st.Retryable || st.Message != want {
		t.Errorf("pendant l'attente : %+v", st)
	}
	if got := h.registered(); len(got) != 0 {
		t.Errorf("sans film, rien ne s'enregistre : %v", got)
	}
	if n := a.reads.Load(); n != 1 {
		t.Errorf("lectures du film avant l'heure de reprise = %d, attendu 1", n)
	}

	a.present.Store(true)
	h.setClock(t0.Add(filmStep))
	eventually(t, "match prêt sans nouvelle demande", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })
	if n := observability.LoadCounter(replay3d.MetricFilmRetried) - before; n < 1 {
		t.Errorf("les reprises se comptent : %d", n)
	}
}

// Un film qui n'arrive pas : la reprise s'arrête après sa borne et l'échec reste réessayable à la main.
func TestFilmAbsent_LaRepriseEstBornee(t *testing.T) {
	const retries = 3
	a := &filmArchive{}
	h := newHarness(t, withFilmArchive(a, retries))
	h.setClock(t0)
	h.match("m00", t0)
	h.start()

	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})

	for k := int64(1); k <= retries; k++ {
		waitFilmRetry(t, h, a, k)
		h.setClock(t0.Add(time.Duration(k) * filmStep))
	}
	// La dernière lecture épuise la borne : la demande sort de la file et l'échec se range à l'index. Elle n'y
	// revient pas : plus aucune lecture ne peut avoir lieu, quelle que soit l'heure.
	eventually(t, "reprises épuisées", func() bool {
		st := h.desktop()
		return st.QueueLength == 0 && st.Active == nil && st.FailuresTotal == 1
	})
	h.setClock(t0.Add(100 * filmStep))
	if n := a.reads.Load(); n != retries+1 {
		t.Errorf("lectures du film = %d, attendu 1 + %d reprises", n, retries)
	}
	missing := i18n.Msg(i18n.FromContext(context.Background()), "replay3d.failed.film_missing", nil)
	if st := h.state("m00").Standard; st.State != domain.Replay3DBuildFailed || !st.Retryable || st.Message != missing {
		t.Errorf("état final = %+v", st)
	}
}

// « Réessayer » rend la main tout de suite : la demande du joueur ne attend pas la fin du délai de reprise.
func TestFilmAbsent_ReessayerNAttendPasLeDelai(t *testing.T) {
	a := &filmArchive{}
	h := newHarness(t, func(p *replay3d.PrepConfig) {
		withFilmArchive(a, 50)(p)
		p.FilmRetryEvery = time.Hour
	})
	h.match("m00", t0)
	h.start()

	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
	eventually(t, "première lecture", func() bool { return a.reads.Load() == 1 })
	waiting := i18n.Msg(i18n.FromContext(context.Background()), "replay3d.failed.film_missing", nil)
	eventually(t, "en attente", func() bool { return h.state("m00").Standard.Message == waiting })

	a.present.Store(true)
	if _, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	eventually(t, "prêt", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })
}
