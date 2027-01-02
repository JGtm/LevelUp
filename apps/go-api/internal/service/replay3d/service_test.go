package replay3d_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service/replay3d"
)

// fakeScene est un hôte de la scène simulé : il note ce qu'on lui demande dans le journal partagé du banc.
type fakeScene struct {
	bench   *bench
	at      port.Scene3DPlacement
	handler http.Handler
}

func (f *fakeScene) Handler() http.Handler { return f.handler }

// PrepareLibraries note la demande ; comme la scène, elle ne connaît l'état du jeu qu'à partir de cet appel.
func (f *fakeScene) PrepareLibraries() {
	f.bench.log("prepare:" + f.at.DataDir)
	m := &f.bench.m
	m.mu.Lock()
	seen, delay := m.seenByPrepare, m.prepareDelay
	m.mu.Unlock()
	if seen == nil {
		return
	}
	time.Sleep(delay)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.libraries = *seen
}
func (f *fakeScene) Close(time.Duration) { f.bench.log("close:" + f.at.DataDir) }

// fakePresenceFile est le nom du fichier de présence que la scène simulée dit tenir.
const fakePresenceFile = "presence-simulee.lock"

func (f *fakeScene) PresenceFile() string { return fakePresenceFile }

// bench réunit l'hôte simulé, le réglage et le dossier 3D que le service lit.
type bench struct {
	m        sceneModel
	mu       sync.Mutex
	events   []string
	openErr  error
	handler  http.Handler
	settings domain.Replay3DSettings
	dataDir  string
}

func newBench() *bench {
	return &bench{dataDir: "/3d", handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})}
}

func (b *bench) log(e string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.events = append(b.events, e)
}

func (b *bench) journal() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]string(nil), b.events...)
}

func (b *bench) service(capable bool) *replay3d.Service {
	return replay3d.New(replay3d.Config{
		Capable: capable,
		Open: func(_ context.Context, at port.Scene3DPlacement) (port.Scene3D, error) {
			if b.openErr != nil {
				b.log("open-failed:" + at.DataDir)
				return nil, b.openErr
			}
			b.log("open:" + at.DataDir + "|" + at.GameRoot)
			return &fakeScene{bench: b, at: at, handler: b.handler}, nil
		},
		Settings: func() (domain.Replay3DSettings, error) { return b.settings, nil },
		DataDir:  func() string { return b.dataDir },
		Grace:    50 * time.Millisecond,
	})
}

func actif(deploy string) domain.Replay3DSettings {
	return domain.Replay3DSettings{State: domain.Replay3DStateActive, Deploy: deploy}
}

func equalLog(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("journal = %v, attendu %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("journal = %v, attendu %v", got, want)
		}
	}
}

func serve(s *replay3d.Service) (int, bool) {
	w := httptest.NewRecorder()
	served := s.ServeScene(w, httptest.NewRequest(http.MethodGet, "/api/x", nil))
	return w.Code, served
}

// Au démarrage, la scène s'ouvre quand le profil l'offre et que le rejeu 3D est actif avec un jeu désigné ; les
// bibliothèques communes sont mises en file à chaque ouverture (une bibliothèque qu'une fermeture a interrompue
// repart, et le ménage des fichiers temporaires se fait).
func TestStartOuvreLaSceneSeulementActiveSurLeBureau(t *testing.T) {
	for _, tc := range []struct {
		nom      string
		capable  bool
		settings domain.Replay3DSettings
		opened   bool
	}{
		{"actif sur le bureau", true, actif("/jeu"), true},
		{"profil sans la capacité", false, actif("/jeu"), false},
		{"non demandé", true, domain.Replay3DSettings{State: domain.Replay3DStateNotAsked, Deploy: "/jeu"}, false},
		{"refusé", true, domain.Replay3DSettings{State: domain.Replay3DStateRefused, Deploy: "/jeu"}, false},
		{"actif sans jeu désigné", true, actif(""), false},
	} {
		t.Run(tc.nom, func(t *testing.T) {
			b := newBench()
			b.settings = tc.settings
			s := b.service(tc.capable)
			s.Start(context.Background())
			if tc.opened {
				equalLog(t, b.journal(), []string{"open:/3d|/jeu", "prepare:/3d"})
				if code, served := serve(s); !served || code != http.StatusTeapot {
					t.Fatalf("la scène ouverte doit servir : servi=%v code=%d", served, code)
				}
				return
			}
			equalLog(t, b.journal(), nil)
			if _, served := serve(s); served {
				t.Fatal("aucune scène ouverte : ServeScene doit rendre faux")
			}
		})
	}
}

// Un échec d'ouverture est journalisé, aucune scène ne sert (la 2D reste intacte), et le réglage suivant retente.
func TestEchecDOuvertureLaisseLaSceneFermeePuisRetente(t *testing.T) {
	b := newBench()
	b.settings = actif("/jeu")
	b.openErr = errors.New("scène indisponible")
	s := b.service(true)
	s.Start(context.Background())
	if _, served := serve(s); served {
		t.Fatal("ouverture échouée : rien ne doit servir")
	}
	b.openErr = nil
	s.SettingsChanged(context.Background(), b.settings, b.settings)
	if _, served := serve(s); !served {
		t.Fatal("après un réglage, l'ouverture est retentée")
	}
}

// L3.9 : passer le réglage à actif met en file les bibliothèques communes, par la scène qui vient de s'ouvrir.
func TestActivationMetLesBibliothequesEnFile(t *testing.T) {
	b := newBench()
	s := b.service(true)
	s.Start(context.Background())
	equalLog(t, b.journal(), nil)

	prev := domain.Replay3DSettings{State: domain.Replay3DStateNotAsked}
	b.settings = actif("/jeu")
	s.SettingsChanged(context.Background(), prev, b.settings)
	equalLog(t, b.journal(), []string{"open:/3d|/jeu", "prepare:/3d"})

	// Un réglage qui ne change rien à l'emplacement ne remet rien en file.
	s.SettingsChanged(context.Background(), b.settings, b.settings)
	equalLog(t, b.journal(), []string{"open:/3d|/jeu", "prepare:/3d"})
}

// Un échec d'ouverture à l'activation ne met rien en file : il n'y a pas de scène.
func TestActivationSansSceneNeMetRienEnFile(t *testing.T) {
	b := newBench()
	b.openErr = errors.New("indisponible")
	s := b.service(true)
	b.settings = actif("/jeu")
	s.SettingsChanged(context.Background(), domain.Replay3DSettings{}, b.settings)
	equalLog(t, b.journal(), []string{"open-failed:/3d"})
}

// Un profil sans la capacité n'ouvre jamais la scène, même activée par un réglage.
func TestSansLaCapaciteAucuneScene(t *testing.T) {
	b := newBench()
	s := b.service(false)
	b.settings = actif("/jeu")
	s.SettingsChanged(context.Background(), domain.Replay3DSettings{}, b.settings)
	equalLog(t, b.journal(), nil)
}

// Le changement du dossier du jeu ou du dossier des fichiers 3D ferme l'hôte AVANT d'en ouvrir un autre (la
// scène n'en admet qu'un par processus) et met en file les bibliothèques du nouvel emplacement.
func TestChangementDeDossierFermeAvantDeRouvrir(t *testing.T) {
	b := newBench()
	b.settings = actif("/jeu")
	s := b.service(true)
	s.Start(context.Background())

	b.settings = actif("/autre-jeu")
	s.SettingsChanged(context.Background(), actif("/jeu"), b.settings)
	b.dataDir = "/3d-bis"
	s.SettingsChanged(context.Background(), b.settings, b.settings)

	equalLog(t, b.journal(), []string{
		"open:/3d|/jeu", "prepare:/3d",
		"close:/3d", "open:/3d|/autre-jeu", "prepare:/3d",
		"close:/3d", "open:/3d-bis|/autre-jeu", "prepare:/3d-bis",
	})
}

// Quitter l'état actif ferme la scène : plus rien ne sert.
func TestDesactivationFermeLaScene(t *testing.T) {
	b := newBench()
	b.settings = actif("/jeu")
	s := b.service(true)
	s.Start(context.Background())

	refuse := domain.Replay3DSettings{State: domain.Replay3DStateRefused, Deploy: "/jeu"}
	s.SettingsChanged(context.Background(), b.settings, refuse)
	equalLog(t, b.journal(), []string{"open:/3d|/jeu", "prepare:/3d", "close:/3d"})
	if _, served := serve(s); served {
		t.Fatal("scène fermée : ServeScene doit rendre faux")
	}
}

// La fermeture attend la requête que la scène sert, puis ferme l'hôte ; ensuite plus rien ne s'ouvre.
func TestCloseAttendLesRequetesEnCoursPuisInterditLaReouverture(t *testing.T) {
	b := newBench()
	entered, release := make(chan struct{}), make(chan struct{})
	b.handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(entered)
		<-release
		w.WriteHeader(http.StatusOK)
	})
	b.settings = actif("/jeu")
	s := replay3d.New(replay3d.Config{
		Capable: true, Grace: 2 * time.Second,
		Open: func(_ context.Context, at port.Scene3DPlacement) (port.Scene3D, error) {
			b.log("open")
			return &fakeScene{bench: b, at: at, handler: b.handler}, nil
		},
		Settings: func() (domain.Replay3DSettings, error) { return b.settings, nil },
		DataDir:  func() string { return "/3d" },
	})
	s.Start(context.Background())

	done := make(chan struct{})
	go func() {
		serve(s)
		close(done)
	}()
	<-entered
	closed := make(chan struct{})
	go func() {
		s.Close(context.Background())
		close(closed)
	}()
	select {
	case <-closed:
		t.Fatal("Close doit attendre la requête en cours")
	case <-time.After(100 * time.Millisecond):
	}
	if _, served := serve(s); served {
		t.Fatal("scène en cours de fermeture : une nouvelle requête ne doit plus être servie")
	}
	close(release)
	<-done
	<-closed
	equalLog(t, b.journal(), []string{"open", "prepare:/3d", "close:/3d"})

	s.SettingsChanged(context.Background(), domain.Replay3DSettings{}, b.settings)
	equalLog(t, b.journal(), []string{"open", "prepare:/3d", "close:/3d"})
}

// Une requête qui ne finit pas ne retient pas la fermeture au-delà du délai.
func TestCloseNeDepasseJamaisLeDelai(t *testing.T) {
	b := newBench()
	block := make(chan struct{})
	t.Cleanup(func() { close(block) })
	entered := make(chan struct{})
	var once sync.Once
	b.handler = http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		once.Do(func() { close(entered) })
		<-block
	})
	b.settings = actif("/jeu")
	s := b.service(true)
	s.Start(context.Background())
	go serve(s)
	<-entered // la requête est dans le gestionnaire : la fermeture a une requête à attendre

	start := time.Now()
	s.Close(context.Background())
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("Close a retenu %s, le délai est 50 ms", elapsed)
	}
	equalLog(t, b.journal(), []string{"open:/3d|/jeu", "prepare:/3d", "close:/3d"})
}
