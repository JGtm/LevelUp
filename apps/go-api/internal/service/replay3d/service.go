// Package replay3d tient la scène du rejeu 3D dans le processus : elle s'ouvre quand le réglage « Rejeu 3D »
// est actif et que le profil de déploiement offre l'installation du jeu, elle se rouvre quand le dossier du jeu
// ou celui des fichiers 3D change, et elle se ferme avant la fin propre du serveur.
//
// Le paquet ne connaît pas la scène : il ouvre ses hôtes par un [port.Scene3DOpener] que le câblage fournit. La
// scène n'en admet qu'un par processus, d'où la fermeture de l'ancien hôte avant l'ouverture du suivant.
// Une scène qui ne s'ouvre pas est journalisée et laisse le rejeu 2D intact : la requête de la page reçoit 404.
package replay3d

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"levelup/go-api/internal/analysis/replay3dcache"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/platform/readbudget"
	"levelup/go-api/internal/port"
)

// feedStopWait borne l'attente de l'arrêt de la boucle de préparation à la fermeture : elle sort aussitôt que ses
// appels (qui portent son contexte) rendent la main.
const feedStopWait = 10 * time.Second

// DefaultGrace est le délai laissé à une construction en cours pour s'arrêter quand la scène se ferme.
const DefaultGrace = 3 * time.Second

// Config est ce que [New] reçoit du câblage.
type Config struct {
	// Open ouvre un hôte de la scène à un emplacement.
	Open port.Scene3DOpener
	// Capable dit si le profil de déploiement offre l'installation du jeu (capacité `UseGameInstall`) : sans
	// elle, la scène ne s'ouvre jamais.
	Capable bool
	// Settings lit le réglage « Rejeu 3D » enregistré.
	Settings func() (domain.Replay3DSettings, error)
	// DataDir rend le dossier effectif des fichiers 3D, lu à chaque ouverture (il se change à chaud).
	DataDir func() string
	// Grace est le délai de fermeture d'un hôte ; vide : [DefaultGrace].
	Grace time.Duration

	// Folder est ce que le service demande au serveur pour partager le dossier des fichiers 3D ; voir [FolderConfig].
	Folder FolderConfig

	// Prep est ce que la préparation 3D (file, index, garde d'espace) demande au serveur ; voir [PrepConfig].
	Prep PrepConfig
}

// Service implémente [port.Replay3DService].
type Service struct {
	cfg Config

	// op sérialise les changements d'état (démarrage, réglage, arrêt) : l'ouverture d'un hôte attend la
	// fermeture du précédent.
	op     sync.Mutex
	closed bool

	// rw garde cur, que les requêtes lisent sans attendre un changement d'état.
	rw  sync.RWMutex
	cur *hosted

	// started : Start a fini (la scène est ouverte ou ne l'a pas pu), voir [Service.Starting].
	started atomic.Bool

	// fallback est la raison pour laquelle la scène est ouverte sur le dossier par défaut (garde de format), nil sinon.
	fallback atomic.Pointer[formatFallback]
}

// hosted est un hôte ouvert, avec les requêtes qu'il sert en ce moment et la préparation qu'il porte (file, index,
// boucle qui donne les matchs à la scène un par un : voir feed.go).
type hosted struct {
	scene    port.Scene3D
	at       port.Scene3DPlacement
	shared   port.Scene3DShared // dates d'ouverture communes du dossier ; nil : désarmé
	dates    sharedDates
	stateDir string // dossier d'état de ce serveur : file et index ; vide, rien ne se range sur disque
	handler  http.Handler
	inflight sync.WaitGroup

	// mu garde tout ce qui suit.
	mu         sync.Mutex
	items      []queueItem // demandes en attente, hors la demande en cours
	active     *activeItem
	seq        int64
	index      map[string]*indexMatch
	endedTried map[string]bool // dates de fin déjà demandées au registre dans ce processus
	// bgTried : les demandes (clés) déjà rangées de fond dans ce processus ; une demande n'est rangée de fond qu'une fois.
	bgTried map[string]bool
	// refreshTried : les matchs dont le nouvel enregistrement (révision d'enregistrement périmée) a échoué dans ce processus.
	refreshTried map[string]bool
	// meta : ce que le registre dit des matchs vus par la page des tâches (par identifiant complet) ; metaTried : les
	// matchs dont la lecture a déjà été tentée dans ce processus, qu'elle ait réussi ou non.
	meta       map[string]matchInfo
	metaTried  map[string]bool
	now        func() time.Time
	openMatch  string
	indexDirty bool
	indexSaved time.Time
	usage      usageCache
	// libMissing : place qui manque pour construire les éléments communs, que la garde d'espace a refusés ; zéro
	// quand rien n'est refusé. La boucle de préparation relance la construction dès que la place est revenue.
	libMissing int64
	// libAsked : dernière demande de construction des éléments communs à la scène.
	libAsked time.Time

	// refolding : un repli sur le dossier par défaut est en cours (voir [Service.refold]) ; formatReadFailing : la
	// dernière lecture du tampon de format a échoué (une seule journalisation par série d'échecs).
	refolding atomic.Bool
	// catchUp : un passage de la préparation de fond sur toutes les cartes construites est demandé (voir same_map.go).
	catchUp           atomic.Bool
	formatReadFailing atomic.Bool

	wake   chan struct{}
	cancel context.CancelFunc
	done   chan struct{}
}

var _ port.Replay3DService = (*Service)(nil)

// New rend un service dont aucune scène n'est ouverte : [Service.Start] l'ouvre selon le réglage.
func New(cfg Config) *Service {
	if cfg.Grace <= 0 {
		cfg.Grace = DefaultGrace
	}
	return &Service{cfg: cfg}
}

// Start ouvre la scène selon le réglage enregistré. Les bibliothèques communes sont mises en file à chaque
// ouverture : une bibliothèque interrompue par une fermeture repart, et la scène nettoie au passage les fichiers
// temporaires d'une construction tuée.
func (s *Service) Start(ctx context.Context) {
	defer s.started.Store(true)
	s.op.Lock()
	defer s.op.Unlock()
	if s.closed || !s.cfg.Capable {
		return
	}
	st, err := s.cfg.Settings()
	if err != nil {
		slog.ErrorContext(ctx, "replay3d: réglage illisible, la scène 3D n'est pas ouverte", "err", err)
		return
	}
	s.openedNow(ctx, s.reconcile(ctx, st), false)
}

// SettingsChanged met la scène en accord avec le réglage enregistré. Les bibliothèques communes sont mises en
// file quand la scène s'ouvre à cette occasion : à l'activation, comme après un changement de dossier (le
// nouveau dossier n'en a pas).
func (s *Service) SettingsChanged(ctx context.Context, prev, next domain.Replay3DSettings) {
	s.op.Lock()
	defer s.op.Unlock()
	if s.closed || !s.cfg.Capable {
		return
	}
	s.openedNow(ctx, s.reconcile(ctx, next), prev.State != domain.Replay3DStateActive)
	s.sameMapSettingChanged(ctx, prev, next)
}

// openedNow met en file les bibliothèques communes d'un hôte qui vient de s'ouvrir (rien quand reconcile n'en a pas
// ouvert) : une bibliothèque qu'une fermeture a interrompue repart, et le ménage des fichiers temporaires d'une
// construction tuée se fait à chaque ouverture, au passage.
func (s *Service) openedNow(ctx context.Context, h *hosted, activation bool) {
	if h == nil {
		return
	}
	slog.InfoContext(ctx, "replay3d: bibliothèques communes mises en file", "activation", activation)
	s.prepareLibraries(ctx, h)
	s.startFeed(ctx, h)
}

// startFeed lance la boucle de préparation d'un hôte. Elle part après la première demande des éléments communs : la
// scène ne sait qu'à partir de là si le jeu se télécharge. Appelé sous s.op.
func (s *Service) startFeed(ctx context.Context, h *hosted) {
	feedCtx, cancel := context.WithCancel(readbudget.Detach(ctx))
	h.cancel = cancel
	go s.feed(feedCtx, h)
}

// prepareLibraries met en file la construction des éléments communs sous la même garde d'espace libre que les
// matchs (ADR 0051 D-4) : des éléments déjà construits ne demandent rien ; sinon, sans la place, rien ne se
// construit et le refus se lit sur l'état d'ensemble (`no_space`) comme sur celui des matchs, jusqu'à ce que la
// boucle de préparation voie la place revenue.
func (s *Service) prepareLibraries(ctx context.Context, h *hosted) {
	if h.scene.LibrariesStatus().State != domain.Replay3DBuildReady {
		d, checked := s.freeSpaceDecision(ctx, h, replay3dcache.EstimatedLibrariesBuildBytes)
		if checked && !d.Allowed {
			h.setLibrariesMissing(d.MissingBytes)
			observability.IncCounter(MetricNoSpace)
			slog.WarnContext(ctx, "replay3d: place insuffisante, éléments communs non construits", "missing_bytes", d.MissingBytes)
			return
		}
	}
	h.setLibrariesMissing(0)
	h.mu.Lock()
	h.libAsked = time.Now()
	h.mu.Unlock()
	h.scene.PrepareLibraries()
}

// retryLibraries relance la construction des éléments communs : celle que la garde d'espace avait refusée, quand
// la place est revenue ; celle qu'un jeu en cours de téléchargement empêche, toutes les
// [PrepConfig.LibrariesRetryEvery], la scène regardant de nouveau le jeu à chaque demande.
func (s *Service) retryLibraries(ctx context.Context, h *hosted) {
	h.mu.Lock()
	refused := h.libMissing > 0
	due := time.Since(h.libAsked) >= s.cfg.Prep.librariesRetryEvery()
	h.mu.Unlock()
	if refused || (due && errors.Is(h.scene.LibrariesStatus().Err, domain.ErrReplay3DGameDownloading)) {
		s.prepareLibraries(ctx, h)
	}
}

func (h *hosted) setLibrariesMissing(missing int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.libMissing = missing
}

// librariesMissing rend la place qui manque aux éléments communs refusés ; zéro quand rien n'est refusé.
func (h *hosted) librariesMissing() int64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.libMissing
}

// Close ferme la scène ouverte, après les requêtes qu'elle sert (dans la limite du délai), et empêche toute
// ouverture ensuite. Sans effet sur un service sans scène.
func (s *Service) Close(ctx context.Context) {
	s.op.Lock()
	defer s.op.Unlock()
	s.closed = true
	s.release(ctx)
}

// ServeScene sert la requête par la scène ouverte, ou rend faux sans rien écrire.
func (s *Service) ServeScene(w http.ResponseWriter, r *http.Request) bool {
	s.rw.RLock()
	h := s.cur
	if h != nil {
		h.inflight.Add(1)
	}
	s.rw.RUnlock()
	if h == nil {
		return false
	}
	defer h.inflight.Done()
	h.handler.ServeHTTP(w, r)
	return true
}

func (s *Service) current() *hosted {
	s.rw.RLock()
	defer s.rw.RUnlock()
	return s.cur
}

// wanted rend l'emplacement que le réglage demande, ou faux quand la scène ne doit pas être ouverte : rejeu
// 3D inactif, ou aucune installation du jeu désignée.
func (s *Service) wanted(st domain.Replay3DSettings) (port.Scene3DPlacement, bool) {
	if st.State != domain.Replay3DStateActive || st.Deploy == "" {
		return port.Scene3DPlacement{}, false
	}
	return port.Scene3DPlacement{DataDir: s.cfg.DataDir(), GameRoot: st.Deploy}, true
}

// reconcile ouvre, rouvre ou ferme la scène pour qu'elle corresponde au réglage. Appelé sous s.op. Rend l'hôte
// qu'il vient d'ouvrir, nil quand rien ne s'est ouvert : l'appelant le passe à [Service.openedNow], qui lance sa boucle.
func (s *Service) reconcile(ctx context.Context, st domain.Replay3DSettings) *hosted {
	at, want := s.wanted(st)
	cur := s.current()
	if want {
		// La garde se rejoue même sur un hôte déjà ouvert : un autre serveur a pu poser un tampon plus récent depuis.
		at = s.guardFormat(ctx, at)
		if cur != nil && cur.at == at {
			return nil // déjà ouvert à l'emplacement que la garde laisse (le dossier choisi, ou le dossier par défaut de son repli)
		}
	} else {
		s.fallback.Store(nil)
	}
	s.release(ctx)
	if !want {
		return nil
	}
	stateDir := s.stateDir()
	s.adoptLegacyLedger(ctx, stateDir, at.DataDir)
	scene, err := s.cfg.Open(ctx, at)
	if err != nil {
		slog.ErrorContext(ctx, "replay3d: ouverture de la scène 3D impossible, le rejeu 2D reste disponible",
			"err", err, "data_dir", at.DataDir)
		return nil
	}
	s.stampFormat(ctx, at.DataDir)
	h := &hosted{scene: scene, at: at, stateDir: stateDir, handler: scene.Handler(), index: map[string]*indexMatch{}, endedTried: map[string]bool{}, bgTried: map[string]bool{},
		meta: map[string]matchInfo{}, metaTried: map[string]bool{}, now: s.now, wake: make(chan struct{}, 1), done: make(chan struct{}),
		shared: s.cfg.Folder.Shared, dates: sharedDates{touched: map[string]time.Time{}}}
	h.loadLedger(ctx)
	h.catchUp.Store(true)
	s.rw.Lock()
	s.cur = h
	s.rw.Unlock()
	slog.InfoContext(ctx, "replay3d: scène 3D ouverte", "data_dir", at.DataDir)
	return h
}

// release retire l'hôte courant du service, attend les requêtes qu'il sert dans la limite du délai, puis le
// ferme : sa file de constructions s'arrête, et un autre hôte peut s'ouvrir. Appelé sous s.op.
func (s *Service) release(ctx context.Context) {
	s.rw.Lock()
	h := s.cur
	s.cur = nil
	s.rw.Unlock()
	if h == nil {
		return
	}
	// La boucle de préparation s'arrête d'abord : elle appelle la scène, qui ne doit pas se fermer sous elle. Une
	// demande en cours reste dans le fichier de la file et reprend à l'ouverture suivante.
	h.cancel()
	select {
	case <-h.done:
	case <-time.After(feedStopWait):
		slog.WarnContext(ctx, "replay3d: la boucle de préparation ne s'arrête pas, fermeture de la scène quand même")
	}
	h.flushIndex(ctx)
	drained := make(chan struct{})
	go func() {
		h.inflight.Wait()
		close(drained)
	}()
	select {
	case <-drained:
	case <-time.After(s.cfg.Grace):
		slog.WarnContext(ctx, "replay3d: requêtes de la scène 3D encore en cours à la fermeture", "grace", s.cfg.Grace)
	}
	h.scene.Close(s.cfg.Grace)
	slog.InfoContext(ctx, "replay3d: scène 3D fermée", "data_dir", h.at.DataDir)
}
