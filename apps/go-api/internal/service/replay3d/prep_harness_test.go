package replay3d_test

// prep_harness_test.go — la scène simulée et le banc de la préparation du rejeu 3D (voir prep_queue_test.go et prep_space_test.go).

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service/replay3d"
)

// sceneModel est l'état de la scène simulée : ce qu'elle a enregistré, construit, mesuré, retiré.
type sceneModel struct {
	mu          sync.Mutex
	registered  []string // "id@xuid" dans l'ordre
	prepared    []string // "id/qualité" dans l'ordre
	builtIn     []string // dossier des fichiers 3D de l'hôte qui a lancé chaque construction, dans l'ordre
	cancelled   []string
	removedMaps []string
	removedIDs  []string
	status      map[string]domain.Replay3DBuildStatus
	registerErr error
	prepare     func(id, q string) domain.Replay3DBuildStatus
	usage       domain.Replay3DUsage
	removeErr   error
	removeErrs  map[string]error // refus par carte, en plus de removeErr
	libraries   domain.Replay3DBuildStatus
	// seenByPrepare : état des bibliothèques que PrepareLibraries découvre, après prepareDelay.
	seenByPrepare *domain.Replay3DBuildStatus
	prepareDelay  time.Duration
	onRemove      func(freed int64)
	statusHook    func(id string) // appelé avant de rendre un état, hors du verrou
	librariesHook func()          // appelé UNE fois avant de rendre l'état des bibliothèques, hors du verrou
}

func key(id, q string) string { return id + "/" + q }

func (m *sceneModel) setStatus(id, q string, st domain.Replay3DBuildStatus) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.status == nil {
		m.status = map[string]domain.Replay3DBuildStatus{}
	}
	m.status[key(id, q)] = st
}

func (m *sceneModel) snapshot(f func(m *sceneModel) []string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(f(m))
}

func (f *fakeScene) Register(_ context.Context, xuid string, match domain.Replay3DMatch) error {
	m := &f.bench.m
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.registerErr != nil {
		return m.registerErr
	}
	m.registered = append(m.registered, match.ID+"@"+xuid)
	return nil
}

func (f *fakeScene) StartBuild(id, q string) domain.Replay3DBuildStatus {
	m := &f.bench.m
	m.mu.Lock()
	m.prepared = append(m.prepared, key(id, q))
	m.builtIn = append(m.builtIn, f.at.DataDir)
	fn := m.prepare
	m.mu.Unlock()
	st := domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady, Progress: 1}
	if fn != nil {
		st = fn(id, q)
	}
	m.setStatus(id, q, st)
	return st
}

func (f *fakeScene) Status(id, q string) domain.Replay3DBuildStatus {
	m := &f.bench.m
	m.mu.Lock()
	hook := m.statusHook
	m.mu.Unlock()
	if hook != nil {
		hook(id)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if st, ok := m.status[key(id, q)]; ok {
		return st
	}
	return domain.Replay3DBuildStatus{State: domain.Replay3DBuildAbsent}
}

func (f *fakeScene) Cancel(id, q string) domain.Replay3DBuildStatus {
	m := &f.bench.m
	m.mu.Lock()
	m.cancelled = append(m.cancelled, key(id, q))
	if cur, ok := m.status[key(id, q)]; ok && cur.State == domain.Replay3DBuildReady {
		m.mu.Unlock()
		return cur // annuler ne défait pas une construction terminée
	}
	m.mu.Unlock()
	st := domain.Replay3DBuildStatus{State: domain.Replay3DBuildAbsent}
	m.setStatus(id, q, st)
	return st
}

func (f *fakeScene) LibrariesStatus() domain.Replay3DBuildStatus {
	m := &f.bench.m
	m.mu.Lock()
	hook := m.librariesHook
	m.librariesHook = nil
	m.mu.Unlock()
	if hook != nil {
		hook()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.libraries.State == "" {
		return domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady, Progress: 1}
	}
	return m.libraries
}

func (f *fakeScene) Usage() (domain.Replay3DUsage, error) {
	m := &f.bench.m
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.usage, nil
}

func (f *fakeScene) RemoveMatch(id string) (int64, error) {
	m := &f.bench.m
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.removeErr != nil {
		return 0, m.removeErr
	}
	m.removedIDs = append(m.removedIDs, id)
	return 100, nil
}

// RemoveMap retire la carte : sa taille sort de la mesure et les statuts de ses matchs retombent à absent.
func (f *fakeScene) RemoveMap(mapKey string) (int64, error) {
	m := &f.bench.m
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.removeErr != nil {
		return 0, m.removeErr
	}
	if err := m.removeErrs[mapKey]; err != nil {
		return 0, err
	}
	var freed int64
	kept := m.usage.Maps[:0:0]
	for _, mp := range m.usage.Maps {
		if mp.MapKey != mapKey {
			kept = append(kept, mp)
			continue
		}
		freed = mp.Bytes
		for _, id := range mp.MatchIDs {
			delete(m.status, key(id, domain.Replay3DQualityStandard))
			delete(m.status, key(id, domain.Replay3DQualityHigh))
		}
	}
	m.usage.Maps = kept
	m.removedMaps = append(m.removedMaps, mapKey)
	if m.onRemove != nil {
		m.onRemove(freed)
	}
	return freed, nil
}

// harness assemble un service de préparation sur la scène simulée, dans un dossier de test.
type harness struct {
	t        *testing.T
	b        *bench
	s        *replay3d.Service
	dir      string                       // dossier des fichiers 3D
	stateDir string                       // dossier d'état du serveur : file et index
	folder   func(*replay3d.FolderConfig) // réglage du partage du dossier, appliqué après les valeurs par défaut
	infos    map[string]port.Replay3DMatchInfo
	free     atomic.Int64
	game     atomic.Bool // vrai : partie en cours
	chunkErr error
	cap      atomic.Int64

	infoMu    sync.Mutex
	infoErr   bool            // vrai : la lecture du registre échoue
	infoCalls map[string]int  // lectures du registre par match
	chunkHook func(id string) // appelé avant de rendre le premier morceau du film
	clockNs   atomic.Int64    // instant rendu à la file ; zéro = l'horloge réelle
	gameSeen  atomic.Int64    // fois où la question « partie en cours ? » a reçu oui
}

const (
	gib       = int64(1) << 30
	freeLarge = 200 * gib
)

func newHarness(t *testing.T, mutate ...func(*replay3d.PrepConfig)) *harness {
	t.Helper()
	h := &harness{t: t, b: newBench(), dir: t.TempDir(), stateDir: t.TempDir(), infos: map[string]port.Replay3DMatchInfo{}}
	h.b.dataDir = h.dir
	h.b.settings = actif("/jeu")
	h.free.Store(freeLarge)
	h.cap.Store(20 * gib)
	h.s = h.service(mutate...)
	return h
}

// info lit le registre simulé : une panne, ou le match déclaré (un match inconnu rend Known faux).
func (h *harness) info(id string) (port.Replay3DMatchInfo, error) {
	h.infoMu.Lock()
	defer h.infoMu.Unlock()
	if h.infoCalls == nil {
		h.infoCalls = map[string]int{}
	}
	h.infoCalls[id]++
	if h.infoErr {
		return port.Replay3DMatchInfo{}, errors.New("registre indisponible")
	}
	return h.infos[id], nil
}

func (h *harness) setInfoErr(v bool) {
	h.infoMu.Lock()
	h.infoErr = v
	h.infoMu.Unlock()
}

func (h *harness) infoCount(id string) int {
	h.infoMu.Lock()
	defer h.infoMu.Unlock()
	return h.infoCalls[id]
}

// setClock fixe l'instant que la file donne aux demandes qui arrivent.
func (h *harness) setClock(t time.Time) { h.clockNs.Store(t.UnixNano()) }

// startGame déclare une partie en cours et attend qu'un tour de la boucle l'ait constatée. La boucle est un seul
// fil : une fois ce tour fait, aucune relève commencée avant la partie ne reste en vol. À appeler après start, sans
// lire l'état d'ensemble entre-temps (cette lecture pose la même question et fausserait l'attente).
func (h *harness) startGame() {
	h.t.Helper()
	before := h.gameSeen.Load()
	h.game.Store(true)
	eventually(h.t, "partie constatée par la boucle", func() bool { return h.gameSeen.Load() > before })
}

func (h *harness) service(mutate ...func(*replay3d.PrepConfig)) *replay3d.Service {
	prep := replay3d.PrepConfig{
		TitleSupports: func(string) bool { return true },
		MatchInfo: func(_ context.Context, _, id string) (port.Replay3DMatchInfo, error) {
			return h.info(id)
		},
		Now: func() time.Time {
			if ns := h.clockNs.Load(); ns != 0 {
				return time.Unix(0, ns)
			}
			return time.Now()
		},
		ReadChunk0: func(_, id string) ([]byte, error) {
			if h.chunkHook != nil {
				h.chunkHook(id)
			}
			if h.chunkErr != nil {
				return nil, h.chunkErr
			}
			return []byte("chunk0-" + id), nil
		},
		HeavyAllowed: func() bool {
			if h.game.Load() {
				h.gameSeen.Add(1)
				return false
			}
			return true
		},
		FreeBytes: func(string) (int64, error) { return h.free.Load(), nil },
		PollEvery: 5 * time.Millisecond,
		UsageTTL:  time.Millisecond,
	}
	for _, m := range mutate {
		m(&prep)
	}
	folder := replay3d.FolderConfig{StateDir: func() string { return h.stateDir }}
	if h.folder != nil {
		h.folder(&folder)
	}
	svc := replay3d.New(replay3d.Config{
		Capable: true, Grace: 50 * time.Millisecond, Prep: prep, Folder: folder,
		Open: func(_ context.Context, at port.Scene3DPlacement) (port.Scene3D, error) {
			h.b.log("open:" + at.DataDir)
			return &fakeScene{bench: h.b, at: at, handler: h.b.handler}, nil
		},
		Settings: func() (domain.Replay3DSettings, error) {
			st := h.b.settings
			st.CacheCap = h.cap.Load()
			return st, nil
		},
		DataDir: func() string { return h.b.dataDir },
	})
	return svc
}

func (h *harness) start() {
	h.t.Helper()
	h.s.Start(context.Background())
	h.t.Cleanup(func() { h.s.Close(context.Background()) })
}

// match déclare un match du registre : id complet, fin du match, rejeu 2D rangé.
func (h *harness) match(id string, ended time.Time) {
	h.infoMu.Lock()
	defer h.infoMu.Unlock()
	h.infos[id] = port.Replay3DMatchInfo{Known: true, FullID: id, MapName: "Recharge", MapLabels: i18n.Text{i18n.Fallback: "Recharge"}, EndedAt: ended, ArtifactPresent: true}
}

// sceneHolds déclare à la mesure du dossier les matchs de l'index que la scène tient construits : sans cela, le
// démarrage remet à « non prêt » tout match prêt de l'index dont aucun fichier n'est mesuré.
func (h *harness) sceneHolds(ids ...string) {
	h.b.m.mu.Lock()
	defer h.b.m.mu.Unlock()
	h.b.m.usage.Maps = append(h.b.m.usage.Maps, domain.Replay3DMapUsage{MapKey: "tenue", Bytes: gib, MapBytes: gib, MatchIDs: ids})
}

func (h *harness) ref(id string) port.Replay3DRef {
	return port.Replay3DRef{TitleSlug: "halo_infinite", MatchID: id, XUID: "2533274800000001"}
}

// eventuallyWatchdog borne l'attente d'une condition : c'est un garde-fou contre un blocage, jamais un délai dont le
// test dépend. Un test qui passe ne l'atteint pas, quelle que soit la charge de la machine ; il ne sert qu'à rendre un
// échec au lieu d'une suspension. Il est large à dessein : sous charge, vingt-cinq préparations à la suite prennent dix
// fois leur durée à vide.
const eventuallyWatchdog = 30 * time.Second

func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(eventuallyWatchdog)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("délai dépassé : %s", what)
}

func (h *harness) registered() []string {
	return h.b.m.snapshot(func(m *sceneModel) []string { return m.registered })
}

func (h *harness) state(id string) domain.Replay3DMatchState {
	h.t.Helper()
	st, err := h.s.MatchState(context.Background(), h.ref(id))
	if err != nil {
		h.t.Fatalf("MatchState(%s) : %v", id, err)
	}
	return st
}

var t0 = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

func ids(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("m%02d", i)
	}
	return out
}
