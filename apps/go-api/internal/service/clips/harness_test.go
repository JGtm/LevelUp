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
	"levelup/go-api/internal/i18n"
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

// fakeMedia : un rangement de médias qui compte, par empreinte de contenu, les médias créés, et qui retient les clips
// présents dans la bibliothèque par (titre, match, moment, joueur) comme le fait la base.
type fakeMedia struct {
	mu       sync.Mutex
	byHash   map[string]port.ClipMediaResult
	clips    map[string]port.ClipMediaResult
	ingested int
	failWith error
	findErr  error
	finds    int
	usage    port.ClipUsage
	lastReq  port.ClipMedia
	// entered est fermé à l'entrée de Ingest, et Ingest attend gate quand il est posé : un rangement lent.
	entered chan struct{}
	gate    chan struct{}
}

func newFakeMedia() *fakeMedia {
	return &fakeMedia{byHash: map[string]port.ClipMediaResult{}, clips: map[string]port.ClipMediaResult{}}
}

func clipKey(titleSlug, matchID, momentID, xuid string) string {
	return titleSlug + "|" + matchID + "|" + momentID + "|" + xuid
}

func (m *fakeMedia) Ingest(_ context.Context, c port.ClipMedia) (port.ClipMediaResult, error) {
	m.mu.Lock()
	entered, gate := m.entered, m.gate
	m.mu.Unlock()
	if entered != nil {
		close(entered)
	}
	if gate != nil {
		<-gate
	}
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
	res := port.ClipMediaResult{MediaID: int64(m.ingested), FilePath: testPlayer + "/clips/" + c.Stem + ".mp4", SizeBytes: int64(len(raw)), ThumbnailPath: testPlayer + "/thumbs/" + c.Stem + ".webp", Created: true}
	m.byHash[h] = res
	m.clips[clipKey(c.TitleSlug, c.MatchID, c.MomentID, c.XUID)] = res
	return res, nil
}

func (m *fakeMedia) Find(_ context.Context, titleSlug, matchID, momentID, xuid string) (port.ClipMediaResult, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.finds++
	if m.findErr != nil {
		return port.ClipMediaResult{}, false, m.findErr
	}
	res, ok := m.clips[clipKey(titleSlug, matchID, momentID, xuid)]
	return res, ok, nil
}

// removeClips : l'utilisateur supprime tous les clips de la bibliothèque.
func (m *fakeMedia) removeClips() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.clips = map[string]port.ClipMediaResult{}
}

// moveClips : la réconciliation change le chemin de tous les clips (déplacement ou renommage dans l'explorateur).
func (m *fakeMedia) moveClips(dir string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, r := range m.clips {
		r.FilePath = dir + "/" + filepath.Base(r.FilePath)
		m.clips[k] = r
	}
}

// addClip : un clip présent dans la bibliothèque que la file ne connaît pas.
func (m *fakeMedia) addClip(matchID, momentID, xuid, path string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.clips[clipKey(testTitle, matchID, momentID, xuid)] = port.ClipMediaResult{MediaID: 99, FilePath: path, SizeBytes: 1234}
}

// addClipWithThumbnail : comme addClip, avec la miniature que la passe des captures a liée au média.
func (m *fakeMedia) addClipWithThumbnail(matchID, momentID, xuid, path, thumb string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.clips[clipKey(testTitle, matchID, momentID, xuid)] = port.ClipMediaResult{MediaID: 99, FilePath: path, SizeBytes: 1234, ThumbnailPath: thumb}
}

func (m *fakeMedia) Present(_ context.Context, _, path string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.clips {
		if r.FilePath == path {
			return true, nil
		}
	}
	return false, nil
}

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
	starting atomic.Bool // vrai : la scène 3D n'a pas fini de s'ouvrir au démarrage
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
	e.moment = Moment{XUID: testXUID, Kind: "clutch", StartReplayMs: 100_000, EndReplayMs: 112_000, ActsMs: []int64{103_000, 109_500}}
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
		Scene3DStarting:   e.starting.Load,
		FreeBytes:         func() (int64, error) { return e.free.Load(), nil },
		Usage:             func(ctx context.Context) (port.ClipUsage, error) { return e.media.usage, nil },
		TempDir: func(context.Context, string, string) (string, error) {
			return filepath.Join(e.dir, "captures", testPlayer), nil
		},
		Now:   func() time.Time { return time.Unix(0, e.clock.Load()).UTC() },
		Every: time.Hour,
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

// pausedBy : le texte que la vue d'un clip en pause porte pour cette cause (la vue ne sert plus la cause à part).
func pausedBy(reason string) string {
	return blockMessage(i18n.FromContext(context.Background()), reason, 0)
}

// failedBy : le texte que la vue d'un clip en échec porte pour cette raison.
func failedBy(reason string) string {
	return failMessage(i18n.FromContext(context.Background()), reason)
}

// mediaPathOf : le chemin du média que la file garde pour ce clip (la vue servie ne le porte pas).
func (e *env) mediaPathOf(id string) string {
	e.svc.mu.Lock()
	defer e.svc.mu.Unlock()
	if j, _ := e.svc.findLocked(id); j != nil {
		return j.MediaPath
	}
	return ""
}
