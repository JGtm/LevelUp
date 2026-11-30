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
	"log/slog"
	"net/http"
	"sync"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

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
}

// hosted est un hôte ouvert, avec les requêtes qu'il sert en ce moment.
type hosted struct {
	scene    port.Scene3D
	at       port.Scene3DPlacement
	handler  http.Handler
	inflight sync.WaitGroup
}

var _ port.Replay3DService = (*Service)(nil)

// New rend un service dont aucune scène n'est ouverte : [Service.Start] l'ouvre selon le réglage.
func New(cfg Config) *Service {
	if cfg.Grace <= 0 {
		cfg.Grace = DefaultGrace
	}
	return &Service{cfg: cfg}
}

// Start ouvre la scène selon le réglage enregistré. Il ne met pas en file les bibliothèques : elles le sont au
// passage à l'état actif ([Service.SettingsChanged]).
func (s *Service) Start(ctx context.Context) {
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
	s.reconcile(ctx, st)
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
	before := s.current()
	s.reconcile(ctx, next)
	after := s.current()
	if after == nil || after == before {
		return
	}
	slog.InfoContext(ctx, "replay3d: bibliothèques communes mises en file",
		"activation", prev.State != domain.Replay3DStateActive)
	after.scene.PrepareLibraries()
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

// reconcile ouvre, rouvre ou ferme la scène pour qu'elle corresponde au réglage. Appelé sous s.op.
func (s *Service) reconcile(ctx context.Context, st domain.Replay3DSettings) {
	at, want := s.wanted(st)
	cur := s.current()
	if want && cur != nil && cur.at == at {
		return
	}
	s.release(ctx)
	if !want {
		return
	}
	scene, err := s.cfg.Open(ctx, at)
	if err != nil {
		slog.ErrorContext(ctx, "replay3d: ouverture de la scène 3D impossible, le rejeu 2D reste disponible",
			"err", err, "data_dir", at.DataDir)
		return
	}
	h := &hosted{scene: scene, at: at, handler: scene.Handler()}
	s.rw.Lock()
	s.cur = h
	s.rw.Unlock()
	slog.InfoContext(ctx, "replay3d: scène 3D ouverte", "data_dir", at.DataDir)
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
