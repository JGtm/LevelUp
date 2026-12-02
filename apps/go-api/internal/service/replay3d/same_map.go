package replay3d

// same_map.go — la préparation de fond des autres matchs d'une carte déjà construite. Une carte construite sert à
// tous ses matchs : un match de plus n'ajoute que son propre calque (et son enregistrement auprès de la scène). Quand
// un match vient d'être prêt en Standard, LevelUp range donc, sans clic, les autres matchs des joueurs suivis joués sur
// la même carte, pour que leur repère « rejeu 3D » s'allume.
//
// Règles :
//   - Réglage `meme_carte_auto` (actif par défaut). Coupé : rien ne se range, et les préparations de fond qui n'ont pas
//     commencé sortent de la file ([Service.SettingsChanged]).
//   - Passage : à chaque fin de travail Standard prêt, et une fois à l'ouverture de la scène (rattrapage), pour chaque
//     carte que l'index tient pour construite (un match prêt en Standard). La carte du match qui vient de finir passe
//     en premier.
//   - Un match est rangé quand il date des trente derniers jours ([port.Replay3DSameMapWindow] ; le reste se prépare à
//     l'ouverture), qu'il est joué par un joueur suivi, que son rejeu 2D existe et que son mode se rejoue (lecture
//     [port.Replay3DSameMapSource]), qu'il n'est ni prêt, ni en file, ni en cours, et que la préparation ne l'a pas écarté :
//     échec, annulation ou libération par le joueur à l'index, ou déjà tenté de fond dans ce processus.
//   - La file garde au plus [replay3dqueue.DefaultMaxBackground] préparations de fond en attente ; chaque fin de travail
//     en remet, jusqu'à épuisement des matchs. Elles passent après toute demande du joueur et toute préparation
//     automatique de la synchronisation ([replay3dqueue.Order]), et suivent les mêmes règles que les autres : un travail à
//     la fois, aucune ne démarre pendant une partie, garde d'espace libre.
//   - Le cache ne se remplit pas par le fond : sans la place d'une construction Standard sous le plafond du cache, ni au
//     rangement ni au départ du travail, rien ne se prépare de fond (une préparation de fond ne fait jamais retirer une
//     carte que le joueur a ouverte).
//
// Aucune écriture en base : la lecture du registre passe par le port, la file et l'index sont les fichiers du serveur.

import (
	"context"
	"log/slog"
	"slices"
	"sort"

	"levelup/go-api/internal/analysis/replay3dcache"
	"levelup/go-api/internal/analysis/replay3dqueue"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability"
)

// MetricSameMapQueued compte les préparations de fond rangées.
const MetricSameMapQueued = "replay3d_same_map_queued_total"

// mapRef désigne une carte du registre d'un titre.
type mapRef struct {
	title string
	mapID string
}

// sameMapEnabled dit si le réglage est actif et si la lecture du registre est câblée.
func (s *Service) sameMapEnabled(ctx context.Context) bool {
	if s.cfg.Prep.SameMap == nil || s.cfg.Settings == nil {
		return false
	}
	st, err := s.cfg.Settings()
	if err != nil {
		slog.WarnContext(ctx, "replay3d: réglage illisible, préparation des autres matchs d'une carte sautée", "err", err)
		return false
	}
	return st.SameMapAuto
}

func (c PrepConfig) maxBackground() int {
	if c.MaxBackground > 0 {
		return c.MaxBackground
	}
	return replay3dqueue.DefaultMaxBackground
}

// fillSameMap range les préparations de fond des cartes construites, celle de first d'abord (zéro : aucune en tête),
// dans la limite des places libres de la file.
func (s *Service) fillSameMap(ctx context.Context, h *hosted, first mapRef) {
	if !s.sameMapEnabled(ctx) {
		return
	}
	free := s.cfg.Prep.maxBackground() - h.backgroundQueued()
	if free <= 0 {
		return
	}
	if !s.sameMapRoom(ctx, h) {
		slog.InfoContext(ctx, "replay3d: pas de place pour la préparation de fond des autres matchs d'une carte")
		return
	}
	for _, m := range s.builtMaps(ctx, h, first) {
		if free -= s.enqueueMapMatches(ctx, h, m, free); free <= 0 {
			return
		}
	}
}

// sameMapRoom dit s'il reste la place d'une construction Standard : sur le disque (garde d'espace libre) et sous le
// plafond du cache des cartes. Une mesure illisible ne bloque pas : la garde d'espace du travail reste.
func (s *Service) sameMapRoom(ctx context.Context, h *hosted) bool {
	if d, checked := s.spaceDecision(ctx, h, domain.Replay3DQualityStandard); checked && !d.Allowed {
		return false
	}
	u, ok := s.measure(ctx, h, false)
	if !ok {
		return true
	}
	var total int64
	for _, m := range u.Maps {
		total += m.Bytes
	}
	return total+replay3dcache.EstimatedSize(false) <= s.capBytes()
}

// builtMaps rend les cartes que l'index tient pour construites : celles des matchs prêts en Standard, lues au registre,
// triées par titre puis carte, first en tête quand elle est connue. Une lecture qui échoue est journalisée et ne rend
// que first.
func (s *Service) builtMaps(ctx context.Context, h *hosted, first mapRef) []mapRef {
	byTitle := h.readyStandardByTitle()
	titles := make([]string, 0, len(byTitle))
	for t := range byTitle {
		titles = append(titles, t)
	}
	sort.Strings(titles)
	var maps []mapRef
	for _, t := range titles {
		ids, err := s.cfg.Prep.SameMap.MapIDs(ctx, t, byTitle[t])
		if err != nil {
			slog.WarnContext(ctx, "replay3d: cartes des matchs prêts illisibles, préparation de fond sautée pour ce titre",
				"title_slug", t, "err", err)
			continue
		}
		seen := map[string]bool{}
		var mine []string
		for _, mapID := range ids {
			if !seen[mapID] {
				seen[mapID] = true
				mine = append(mine, mapID)
			}
		}
		sort.Strings(mine)
		for _, mapID := range mine {
			maps = append(maps, mapRef{title: t, mapID: mapID})
		}
	}
	if first.mapID != "" {
		maps = slices.DeleteFunc(maps, func(m mapRef) bool { return m == first })
		maps = slices.Insert(maps, 0, first)
	}
	return maps
}

// readyStandardByTitle rend, par titre que la préparation gère, les matchs que l'index tient pour prêts en Standard.
func (h *hosted) readyStandardByTitle() map[string][]string {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := map[string][]string{}
	for id, m := range h.index {
		if m != nil && m.TitleSlug != "" && m.Standard.State == indexReady {
			out[m.TitleSlug] = append(out[m.TitleSlug], id)
		}
	}
	return out
}

// enqueueMapMatches range au plus free préparations de fond parmi les matchs de la carte m, le plus récent d'abord, et
// rend leur nombre.
func (s *Service) enqueueMapMatches(ctx context.Context, h *hosted, m mapRef, free int) int {
	rows, err := s.cfg.Prep.SameMap.MatchesOnMap(ctx, m.title, m.mapID, s.now())
	if err != nil {
		slog.WarnContext(ctx, "replay3d: matchs de la carte illisibles, préparation de fond sautée",
			"title_slug", m.title, "map_id", m.mapID, "err", err)
		return 0
	}
	now := s.now()
	added := 0
	h.mu.Lock()
	for _, r := range rows {
		if added >= free {
			break
		}
		it := queueItem{TitleSlug: m.title, MatchID: r.MatchID, XUID: r.XUID, Quality: domain.Replay3DQualityStandard,
			EnqueuedAt: now, EndedAt: r.EndedAt, Origin: originSameMap}
		if r.XUID == "" || h.skipBackgroundLocked(it) {
			continue
		}
		h.seq++
		it.Seq = h.seq
		h.items = append(h.items, it)
		h.bgTried[it.key()] = true
		added++
	}
	if added > 0 {
		h.persistQueueLocked(ctx)
	}
	h.mu.Unlock()
	for range added {
		observability.IncCounter(MetricSameMapQueued)
	}
	if added > 0 {
		slog.InfoContext(ctx, "replay3d: préparation de fond des autres matchs d'une carte en file",
			"title_slug", m.title, "map_id", m.mapID, "candidates", len(rows), "added", added)
		h.kick()
	}
	return added
}

// skipBackgroundLocked : le match n'est pas à ranger de fond. h.mu est tenu.
func (h *hosted) skipBackgroundLocked(it queueItem) bool {
	if h.knownLocked(it) || h.bgTried[it.key()] {
		return true
	}
	if m := h.index[it.MatchID]; m != nil {
		switch m.quality(it.Quality).State {
		case indexFailed, indexCancelled, indexReleased:
			return true
		}
	}
	return false
}

// backgroundQueued rend le nombre de préparations de fond en attente.
func (h *hosted) backgroundQueued() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	n := 0
	for _, it := range h.items {
		if it.background() {
			n++
		}
	}
	return n
}

// dropBackground retire de la file les préparations de fond qui n'ont pas commencé et rend leur nombre.
func (h *hosted) dropBackground(ctx context.Context) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	n := 0
	h.items = slices.DeleteFunc(h.items, func(q queueItem) bool {
		if !q.background() {
			return false
		}
		delete(h.bgTried, q.key())
		n++
		return true
	})
	if n > 0 {
		h.persistQueueLocked(ctx)
	}
	return n
}

// forgetBackgroundTried permet de ranger de nouveau une préparation de fond que son départ a refusée faute de place.
func (h *hosted) forgetBackgroundTried(key string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.bgTried, key)
}

// backgroundAllowed dit si une préparation de fond peut démarrer maintenant : réglage actif et place sous le plafond.
// Faux : la demande se ferme sans rien noter, et un passage ultérieur pourra la ranger de nouveau.
func (s *Service) backgroundAllowed(ctx context.Context, h *hosted, it queueItem) bool {
	if s.sameMapEnabled(ctx) && s.sameMapRoom(ctx, h) {
		return true
	}
	h.forgetBackgroundTried(it.key())
	slog.InfoContext(ctx, "replay3d: préparation de fond écartée (réglage coupé ou cache plein)",
		"title_slug", it.TitleSlug, "match_id", it.MatchID)
	return false
}

// sameMapSettingChanged applique un changement du réglage à la file : coupé, les préparations de fond en attente
// sortent ; rallumé, un rattrapage se fait à la prochaine passe de la boucle.
func (s *Service) sameMapSettingChanged(ctx context.Context, prev, next domain.Replay3DSettings) {
	if prev.SameMapAuto == next.SameMapAuto {
		return
	}
	h := s.current()
	if h == nil {
		return
	}
	if next.SameMapAuto {
		h.catchUp.Store(true)
		h.kick()
		return
	}
	n := h.dropBackground(ctx)
	slog.InfoContext(ctx, "replay3d: préparation des autres matchs d'une carte coupée, file de fond vidée", "removed", n)
}

// takeCatchUp rend vrai une fois par demande de rattrapage : à l'ouverture de la scène et au rallumage du réglage.
func (h *hosted) takeCatchUp() bool { return h.catchUp.Swap(false) }
