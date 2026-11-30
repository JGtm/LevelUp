package replay3d_test

// prep_film_test.go — un match dont le film n'est pas encore à l'archive reste en file et reprend seul quand le film
// arrive ; la reprise est bornée et comptée.

import (
	"context"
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

func withFilmArchive(a *filmArchive, maxRetries int) func(*replay3d.PrepConfig) {
	return func(p *replay3d.PrepConfig) {
		p.ReadChunk0 = a.read
		p.FilmRetryEvery = 5 * time.Millisecond
		p.FilmMaxRetries = maxRetries
	}
}

// Le film arrive après la première lecture : le match se prépare sans que le joueur ait rien demandé, et pendant
// l'attente la page lit un texte vrai (le rejeu se prépare dès que le film y est).
func TestFilmAbsent_LaPreparationReprendQuandLeFilmArrive(t *testing.T) {
	a := &filmArchive{}
	h := newHarness(t, withFilmArchive(a, 50))
	h.match("m00", t0)
	h.start()
	before := observability.LoadCounter(replay3d.MetricFilmRetried)

	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})

	eventually(t, "attente du film", func() bool { return a.reads.Load() >= 2 })
	st := h.state("m00").Standard
	want := i18n.Msg(i18n.FromContext(context.Background()), "replay3d.failed.film_missing", nil)
	if st.State != domain.Replay3DBuildFailed || !st.Retryable || st.Message != want {
		t.Errorf("pendant l'attente : %+v", st)
	}
	if got := h.registered(); len(got) != 0 {
		t.Errorf("sans film, rien ne s'enregistre : %v", got)
	}

	a.present.Store(true)
	eventually(t, "match prêt sans nouvelle demande", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })
	if n := observability.LoadCounter(replay3d.MetricFilmRetried) - before; n < 1 {
		t.Errorf("les reprises se comptent : %d", n)
	}
}

// Un film qui n'arrive pas : la reprise s'arrête après sa borne, l'échec est noté et son texte ne promet plus rien.
func TestFilmAbsent_LaRepriseEstBornee(t *testing.T) {
	a := &filmArchive{}
	h := newHarness(t, withFilmArchive(a, 3))
	h.match("m00", t0)
	h.start()

	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})

	waiting := i18n.Msg(i18n.FromContext(context.Background()), "replay3d.failed.film_missing", nil)
	eventually(t, "reprises épuisées", func() bool {
		st := h.state("m00").Standard
		return st.State == domain.Replay3DBuildFailed && st.Message != waiting
	})
	time.Sleep(60 * time.Millisecond)
	if n := a.reads.Load(); n != 4 {
		t.Errorf("lectures du film = %d, attendu 1 + 3 reprises", n)
	}
	final := i18n.Msg(i18n.FromContext(context.Background()), "replay3d.failed.film_missing_final", nil)
	if st := h.state("m00").Standard; !st.Retryable || st.Message != final {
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
