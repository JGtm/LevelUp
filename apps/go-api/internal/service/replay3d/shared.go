package replay3d

// shared.go — ce que le service dit et lit, dans le dossier des fichiers 3D, pour que deux serveurs qui le partagent
// ne s'évincent pas à l'aveugle : la dernière ouverture COMMUNE de chaque carte (un fichier vide par carte, daté à
// chaque ouverture par n'importe quel serveur) et le ménage des fichiers de verrou orphelins. L'index de ce serveur
// reste la référence quand le fichier commun manque ; le plafond reste celui du réglage de ce serveur. Sans
// [FolderConfig.Shared], rien de ceci ne s'écrit ni ne se lit.

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"levelup/go-api/internal/analysis/replay3dcache"
	"levelup/go-api/internal/domain"
)

const (
	// sharedTouchEvery borne les écritures du fichier commun dues aux relevés d'état d'un rejeu ouvert : la fenêtre
	// de protection se compte en quinze minutes, la minute suffit.
	sharedTouchEvery = time.Minute
	// sharedRefreshEvery est l'intervalle où la carte du rejeu ouvert en dernier est redatée, tant que la scène est
	// ouverte : un rejeu resté ouvert longtemps ne tombe pas hors de la fenêtre de protection des autres serveurs.
	sharedRefreshEvery = 10 * time.Minute
)

// sharedDates est le suivi, par hôte, des dates d'ouverture que ce serveur a écrites au fichier commun.
type sharedDates struct {
	mu      sync.Mutex
	touched map[string]time.Time // carte -> dernière écriture de ce serveur
	openKey string               // carte du rejeu ouvert en dernier
}

// markOpened note l'ouverture d'un rejeu : l'index de ce serveur, puis le fichier commun de sa carte.
func (s *Service) markOpened(ctx context.Context, h *hosted, titleSlug, matchID string) {
	h.touch(ctx, titleSlug, matchID)
	if h.shared == nil {
		return
	}
	u, ok := s.measure(ctx, h, false)
	if !ok {
		return
	}
	if key := mapKeyOf(u, matchID); key != "" {
		h.dates.setOpenKey(key)
		h.touchShared(ctx, key, s.now(), sharedTouchEvery)
	}
}

// refreshLoop redate la carte du rejeu ouvert en dernier, jusqu'à l'annulation de ctx. Elle tourne à côté de la boucle
// de préparation, qu'une longue suite de constructions occupe sans repos. Elle se réveille au rythme de la relève de la
// boucle (la lecture est une comparaison de dates en mémoire) et n'écrit au fichier commun qu'au plus toutes les
// [sharedRefreshEvery], d'après l'horloge du service.
func (s *Service) refreshLoop(ctx context.Context, h *hosted) {
	if h.shared == nil {
		return
	}
	tick := time.NewTicker(s.cfg.Prep.pollEvery())
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			s.refreshOpened(ctx, h)
		}
	}
}

// refreshOpened redate la carte du rejeu ouvert en dernier quand sa date commune a plus de [sharedRefreshEvery].
func (s *Service) refreshOpened(ctx context.Context, h *hosted) {
	if key := h.dates.currentOpenKey(); key != "" {
		h.touchShared(ctx, key, s.now(), sharedRefreshEvery)
	}
}

// protectedWindow rend la durée pendant laquelle une carte ouverte n'est pas retirée : [replay3dcache.ProtectedWindow]
// quand un AUTRE hôte tient une présence sur le dossier (il peut afficher la carte sans que ce serveur le voie), zéro
// sinon : un serveur seul se comporte comme avant le partage du dossier. Une présence illisible se tient pour un autre
// hôte (journalisé) : mieux vaut garder une carte de trop qu'en retirer une qu'un autre serveur affiche.
func (s *Service) protectedWindow(ctx context.Context, h *hosted) time.Duration {
	if h.shared == nil || s.cfg.Folder.PeerPresence == nil {
		return 0
	}
	other, err := s.cfg.Folder.PeerPresence(h.at.DataDir, h.scene.PresenceFile())
	if err != nil {
		slog.WarnContext(ctx, "replay3d: présence des autres hôtes illisible, fenêtre de protection des cartes appliquée",
			"data_dir", h.at.DataDir, "err", err)
		return replay3dcache.ProtectedWindow
	}
	if other {
		return replay3dcache.ProtectedWindow
	}
	return 0
}

// mapEntries rend les cartes de la mesure comme entrées du cache, avec leur dernière ouverture commune lue au
// fichier partagé (repli sur l'index de ce serveur quand il manque ou ne se lit pas).
func (s *Service) mapEntries(ctx context.Context, h *hosted, u domain.Replay3DUsage, protectedKey string) []replay3dcache.Entry {
	return h.mapEntries(u, protectedKey, h.sharedOpened(ctx, u))
}

// sharedOpened lit les dernières ouvertures communes des cartes de u. Nil sans fichier commun consultable ; une
// lecture en échec se journalise : l'ordre se fait alors sur l'index de ce serveur.
func (h *hosted) sharedOpened(ctx context.Context, u domain.Replay3DUsage) map[string]time.Time {
	if h.shared == nil || len(u.Maps) == 0 {
		return nil
	}
	keys := make([]string, len(u.Maps))
	for i, m := range u.Maps {
		keys[i] = m.MapKey
	}
	dates, err := h.shared.OpenedAt(h.at.DataDir, keys)
	if err != nil {
		slog.WarnContext(ctx, "replay3d: dernières ouvertures communes illisibles en partie, repli sur l'index de ce serveur",
			"data_dir", h.at.DataDir, "err", err)
	}
	return dates
}

// touchShared date à now l'ouverture de la carte key au fichier commun, sauf si ce serveur l'y a datée il y a moins
// de every. Un échec se journalise : la date de l'index reste, et l'écriture se retente à la prochaine ouverture.
func (h *hosted) touchShared(ctx context.Context, key string, now time.Time, every time.Duration) {
	if h.shared == nil {
		return
	}
	h.dates.mu.Lock()
	defer h.dates.mu.Unlock()
	if last, ok := h.dates.touched[key]; ok {
		if d := now.Sub(last); d >= 0 && d < every {
			return
		}
	}
	if err := h.shared.TouchOpened(h.at.DataDir, key, now); err != nil {
		slog.WarnContext(ctx, "replay3d: dernière ouverture commune non écrite", "map_key", key, "err", err)
		return
	}
	h.dates.touched[key] = now
}

// forgetShared retire la date commune d'une carte que la scène vient de retirer.
func (h *hosted) forgetShared(ctx context.Context, key string) {
	if h.shared == nil {
		return
	}
	h.dates.mu.Lock()
	delete(h.dates.touched, key)
	h.dates.mu.Unlock()
	if err := h.shared.ForgetOpened(h.at.DataDir, key); err != nil {
		slog.WarnContext(ctx, "replay3d: dernière ouverture commune non retirée", "map_key", key, "err", err)
	}
}

func (d *sharedDates) setOpenKey(key string) {
	d.mu.Lock()
	d.openKey = key
	d.mu.Unlock()
}

func (d *sharedDates) currentOpenKey() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.openKey
}

// purgeLocks supprime les fichiers de verrou de construction que plus aucune carte ni aucun match n'appelle : ceux
// des cartes de u, moins celles que cette éviction vient de retirer (removed), restent. Un verrou tenu par un autre
// processus n'est jamais supprimé.
func (s *Service) purgeLocks(ctx context.Context, h *hosted, u domain.Replay3DUsage, removed map[string]int64) {
	if h.shared == nil {
		return
	}
	maps := make([]domain.Replay3DMapUsage, 0, len(u.Maps))
	for _, m := range u.Maps {
		if _, gone := removed[m.MapKey]; !gone {
			maps = append(maps, m)
		}
	}
	n, err := h.shared.PurgeBuildLocks(h.at.DataDir, maps)
	if err != nil {
		slog.WarnContext(ctx, "replay3d: ménage des verrous de construction incomplet", "data_dir", h.at.DataDir, "removed", n, "err", err)
	}
	if n > 0 {
		slog.InfoContext(ctx, "replay3d: verrous de construction orphelins supprimés", "removed", n)
	}
}
