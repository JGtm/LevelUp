package clips

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// Identifiants de test : des identifiants de match de forme Halo et des identités de moment hexadécimales.
const (
	testTitle  = "halo_infinite"
	testPlayer = "JoueurA"
	testMatch1 = "0edb8512-1111-4222-8333-444455556666"
	testMatch2 = "0edb8513-1111-4222-8333-444455556666"
	testMoment = "aabbccdd00112233"
	testXUID   = "2533274800000001"
)

// fakeMedia : un rangement de médias qui compte, par empreinte de contenu, les médias créés.
type fakeMedia struct {
	mu       sync.Mutex
	byHash   map[string]port.ClipMediaResult
	ingested int
	failWith error
	present  bool
	usage    port.ClipUsage
	lastReq  port.ClipMedia
}

func newFakeMedia() *fakeMedia {
	return &fakeMedia{byHash: map[string]port.ClipMediaResult{}, present: true}
}

func (m *fakeMedia) Ingest(_ context.Context, c port.ClipMedia) (port.ClipMediaResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastReq = c
	if m.failWith != nil {
		return port.ClipMediaResult{}, m.failWith
	}
	raw, err := os.ReadFile(c.TempPath)
	if err != nil {
		return port.ClipMediaResult{}, err
	}
	_ = os.Remove(c.TempPath)
	h := string(raw)
	if res, ok := m.byHash[h]; ok {
		res.Created = false
		return res, nil
	}
	m.ingested++
	res := port.ClipMediaResult{MediaID: int64(m.ingested), FilePath: testPlayer + "/clips/" + c.Stem + ".mp4", SizeBytes: int64(len(raw)), Created: true}
	m.byHash[h] = res
	return res, nil
}

func (m *fakeMedia) Present(context.Context, string, string) (bool, error) { return m.present, nil }

func (m *fakeMedia) Usage(context.Context, string) (port.ClipUsage, error) { return m.usage, nil }

// env : le décor d'un test : les portes ouvertes, un moment connu, un disque confortable.
type env struct {
	t        *testing.T
	svc      *Service
	deps     Deps
	media    *fakeMedia
	store    *FileStore
	dir      string
	game     atomic.Bool // vrai : une partie est en cours
	regen    atomic.Bool
	syncing  atomic.Bool
	prep3d   atomic.Bool
	free     atomic.Int64
	high     atomic.Int32 // HighState
	moment   Moment
	momentEr error
	clock    atomic.Int64 // nanosecondes depuis l'époque du test
	highAsks atomic.Int32
	wg       sync.WaitGroup
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{t: t, media: newFakeMedia(), dir: t.TempDir()}
	e.store = NewFileStore(filepath.Join(e.dir, "clip_queue.json"))
	e.free.Store(50 << 30)
	e.moment = Moment{XUID: testXUID, StartReplayMs: 100_000, EndReplayMs: 112_000, ActsMs: []int64{103_000, 109_500}}
	e.clock.Store(time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC).UnixNano())
	e.deps = Deps{
		Store: e.store, Media: e.media,
		Participated: func(_ context.Context, _, matchID string) (bool, error) { return matchID != testMatch2, nil },
		ResolveMoment: func(context.Context, string, string, string, string) (Moment, error) {
			return e.moment, e.momentEr
		},
		High: func(context.Context, domain.ClipJob) (HighState, error) {
			e.highAsks.Add(1)
			return HighState(e.high.Load()), nil
		},
		HeavyAllowed:      func() bool { return !e.game.Load() },
		SyncRunning:       e.syncing.Load,
		ReplayRegenBusy:   e.regen.Load,
		Preparation3DBusy: e.prep3d.Load,
		FreeBytes:         func() (int64, error) { return e.free.Load(), nil },
		Usage:             func(ctx context.Context) (port.ClipUsage, error) { return e.media.Usage(ctx, testTitle) },
		TempDir:           func(context.Context, string, string) string { return filepath.Join(e.dir, "captures", testPlayer) },
		Now:               func() time.Time { return time.Unix(0, e.clock.Load()).UTC() },
		Every:             time.Hour,
	}
	e.svc = New()
	e.svc.Bind(context.Background(), &e.wg, e.deps)
	return e
}

// rebind relie un service neuf au même fichier : un redémarrage du serveur.
func (e *env) rebind() *Service {
	svc := New()
	svc.Bind(context.Background(), &e.wg, e.deps)
	svc.mu.Lock()
	svc.loadLocked(context.Background())
	svc.mu.Unlock()
	e.svc = svc
	return svc
}

func (e *env) advance(d time.Duration) { e.clock.Add(int64(d)) }

func (e *env) request(matchID, momentID string) domain.ClipRequestResult {
	e.t.Helper()
	out, err := e.svc.Request(context.Background(), port.ClipRequestCall{
		TitleSlug: testTitle, PlayerSlug: testPlayer, Items: []domain.ClipRequestItem{{MatchID: matchID, MomentID: momentID}},
	})
	if err != nil {
		e.t.Fatalf("Request: %v", err)
	}
	return out[0]
}

func (e *env) next() domain.ClipNextResponse {
	e.t.Helper()
	r, err := e.svc.NextTask(context.Background())
	if err != nil {
		e.t.Fatalf("NextTask: %v", err)
	}
	return r
}

func (e *env) state() domain.ClipQueueState {
	e.t.Helper()
	st, err := e.svc.State(context.Background())
	if err != nil {
		e.t.Fatalf("State: %v", err)
	}
	return st
}

// mp4 : un contenu qui passe pour un MP4 (taille de boîte puis `ftyp`).
func mp4(payload string) []byte {
	return append([]byte{0, 0, 0, 0x18, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'}, []byte(payload)...)
}

// writeFile écrit un fichier de test dans dir.
func writeFile(dir, name, content string) error {
	return os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644)
}
