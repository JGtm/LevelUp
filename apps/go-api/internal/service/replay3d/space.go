package replay3d

// space.go — la place que prend le dossier des fichiers 3D : mesure (mise en cache brève), plafond du cache des
// cartes (D-11 : au-delà, les cartes ouvertes il y a le plus longtemps sont retirées, jamais celle du rejeu
// ouvert ni les bibliothèques communes) et libération à la demande du joueur. Les règles de choix sont pures
// (`analysis/replay3dcache`) ; ce fichier lit les tailles, exécute la décision par la scène et tient l'index.
//
// Le plafond compte les cartes et les calques de leurs matchs ; les bibliothèques communes s'affichent à part.

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

	"levelup/go-api/internal/analysis/replay3dcache"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability"
)

// usageCache garde la dernière mesure du dossier : elle parcourt tous les fichiers construits.
//
// Le verrou mu ne protège que les champs : il n'est JAMAIS tenu pendant le parcours du dossier, qui peut
// durer, sinon une lecture de l'état ou une re-mesure forcée attendrait la fin d'un parcours en cours.
type usageCache struct {
	mu  sync.Mutex
	at  time.Time
	u   domain.Replay3DUsage
	gen uint64 // invalidations vues : un parcours commencé avant la dernière ne se publie pas
	seq uint64 // parcours commencés
	pub uint64 // rang du parcours dont la mesure est publiée : un parcours plus ancien ne la remplace pas

	walks singleflight.Group // les lectures non forcées simultanées partagent un seul parcours
}

// measure mesure le dossier par la scène, ou rend la mesure encore fraîche. force : mesurer maintenant (après une
// construction ou un retrait), sans attendre un parcours déjà en cours.
//
// Le parcours se fait hors verrou ; le verrou ne sert qu'à lire la mesure en cache et à publier le résultat.
// Un parcours que l'invalidation a dépassé (construction ou retrait pendant sa marche) rend sa mesure à son
// appelant sans la publier : elle précède le changement.
func (s *Service) measure(ctx context.Context, h *hosted, force bool) (domain.Replay3DUsage, bool) {
	c := &h.usage
	if force {
		return s.walkUsage(ctx, h)
	}
	if u, fresh := c.fresh(s.cfg.Prep.usageTTL()); fresh {
		return u, true
	}
	type issue struct {
		u  domain.Replay3DUsage
		ok bool
	}
	v, _, _ := c.walks.Do("usage", func() (any, error) {
		u, ok := s.walkUsage(ctx, h)
		return issue{u, ok}, nil
	})
	r := v.(issue)
	return r.u, r.ok
}

// fresh rend la mesure en cache quand elle a moins de ttl.
func (c *usageCache) fresh(ttl time.Duration) (domain.Replay3DUsage, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.at.IsZero() && time.Since(c.at) < ttl {
		return c.u, true
	}
	return domain.Replay3DUsage{}, false
}

// walkUsage parcourt le dossier hors verrou puis publie la mesure. Un échec rend la dernière mesure connue.
func (s *Service) walkUsage(ctx context.Context, h *hosted) (domain.Replay3DUsage, bool) {
	c := &h.usage
	c.mu.Lock()
	gen := c.gen
	c.seq++
	rank := c.seq
	c.mu.Unlock()

	u, err := h.scene.Usage()

	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil {
		slog.WarnContext(ctx, "replay3d: place occupée illisible", "data_dir", h.at.DataDir, "err", err)
		return c.u, false
	}
	if c.gen == gen && rank > c.pub {
		c.u, c.at, c.pub = u, time.Now(), rank
	}
	return u, true
}

// cappedBytes est la place que le plafond mesure : les cartes avec leurs calques.
func cappedBytes(u domain.Replay3DUsage) int64 {
	var total int64
	for _, m := range u.Maps {
		total += m.Bytes
	}
	return total
}

func (h *hosted) invalidateUsage() {
	h.usage.mu.Lock()
	h.usage.at = time.Time{}
	h.usage.gen++
	h.usage.mu.Unlock()
}

// mapEntries rend les cartes de la mesure comme entrées du cache, avec leur dernière ouverture : celle de l'index de
// ce serveur et, quand elle existe, celle du fichier commun (shared, par clé de carte). La carte de protectedKey
// compte dans la place sans pouvoir être retirée (l'entrée vaut alors une bibliothèque).
func (h *hosted) mapEntries(u domain.Replay3DUsage, protectedKey string, shared map[string]time.Time) []replay3dcache.Entry {
	h.mu.Lock()
	defer h.mu.Unlock()
	entries := make([]replay3dcache.Entry, 0, len(u.Maps))
	for _, m := range u.Maps {
		kind := replay3dcache.KindMap
		if protectedKey != "" && m.MapKey == protectedKey {
			kind = replay3dcache.KindLibrary
		}
		entries = append(entries, replay3dcache.Entry{
			Key: m.MapKey, Kind: kind, SizeBytes: m.Bytes, LastOpened: h.mapLastOpenedLocked(m), SharedOpened: shared[m.MapKey],
		})
	}
	return entries
}

// stamp note qu'un match vient d'être construit : sa carte compte comme ouverte à cet instant, sans devenir la carte
// du rejeu ouvert.
func (h *hosted) stamp(ctx context.Context, titleSlug, matchID string, at time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.matchLocked(matchID, titleSlug).LastOpened = at
	h.persistIndexLocked(ctx)
}

// mapKeyOf rend la clé de la carte qui porte le match dans la mesure, "" si aucune.
func mapKeyOf(u domain.Replay3DUsage, matchID string) string {
	for _, m := range u.Maps {
		if slices.Contains(m.MatchIDs, matchID) {
			return m.MapKey
		}
	}
	return ""
}

// mapLastOpenedLocked : la plus récente des ouvertures des matchs de la carte, nulle si aucune n'est connue.
func (h *hosted) mapLastOpenedLocked(m domain.Replay3DMapUsage) time.Time {
	var last time.Time
	for _, id := range m.MatchIDs {
		if im := h.index[id]; im != nil && im.LastOpened.After(last) {
			last = im.LastOpened
		}
	}
	return last
}

// openMapKey rend la clé de la carte du rejeu ouvert en dernier, "" sans rejeu ouvert.
func (h *hosted) openMapKey(u domain.Replay3DUsage) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.openMatch == "" {
		return ""
	}
	for _, m := range u.Maps {
		for _, id := range m.MatchIDs {
			if id == h.openMatch {
				return m.MapKey
			}
		}
	}
	return ""
}

// holdCap tient le plafond du cache après la construction de it. La carte qui vient d'être construite compte comme
// ouverte à cet instant et n'est jamais retirée par cette éviction, pas plus que celle du rejeu ouvert : elle reste
// UTILISABLE, le match est prêt. Quand le plafond ne se tiendrait qu'en la retirant, le dépassement se journalise et
// se lit dans l'état d'ensemble du bureau (`over_cap_bytes`) ; la construction suivante retire d'abord les autres
// cartes, la plus anciennement ouverte en tête, puis celle-ci si elle l'est devenue.
func (s *Service) holdCap(ctx context.Context, h *hosted, it queueItem, out outcome) outcome {
	h.stamp(ctx, it.TitleSlug, it.MatchID, s.now())
	if over := s.enforceCap(ctx, h, it.MatchID); over > 0 {
		slog.WarnContext(ctx, "replay3d: le cache dépasse le plafond, la carte qui vient d'être construite est gardée",
			"match_id", it.MatchID, "over_bytes", over, "cap_bytes", s.capBytes())
	}
	return out
}

// enforceCap ramène le cache des cartes sous le plafond du réglage de CE serveur : les cartes ouvertes il y a le plus
// longtemps, par n'importe quel serveur du dossier, partent d'abord ; la carte de builtMatch et celle du rejeu ouvert ne
// sont jamais retirées, ni, quand un autre serveur est ouvert sur le dossier, toute carte ouverte depuis moins de
// [replay3dcache.ProtectedWindow] (un serveur seul ne s'impose aucune fenêtre). Une carte que la scène refuse de retirer (un autre processus la construit) est comptée, laissée et suivie de la carte suivante dans
// l'ordre. Les matchs d'une carte retirée restent enregistrés : elle se reconstruit à la demande. Rend le dépassement
// qui reste, en octets : zéro quand le plafond est tenu.
func (s *Service) enforceCap(ctx context.Context, h *hosted, builtMatch string) int64 {
	u, ok := s.measure(ctx, h, true)
	if !ok {
		return 0
	}
	builtKey := mapKeyOf(u, builtMatch)
	if builtKey != "" {
		h.touchShared(ctx, builtKey, s.now(), 0) // la carte qui vient d'être construite compte comme ouverte pour tous
	}
	removed := s.evict(ctx, h, u, s.mapEntries(ctx, h, u, h.openMapKey(u)), builtKey)
	total := cappedBytes(u)
	for _, size := range removed {
		total -= size
	}
	return max(total-s.capBytes(), 0)
}

// evict retire des cartes d'entries, dans l'ordre du plan, jusqu'à tenir le plafond. Un refus de la scène sort la
// carte du plan suivant (elle reste sur le disque, comptée dans la place) : le plan se refait sans elle, et chaque
// tour retire ou écarte au moins une carte, donc la boucle s'arrête. Rend les cartes retirées et leur taille.
func (s *Service) evict(ctx context.Context, h *hosted, u domain.Replay3DUsage, entries []replay3dcache.Entry, builtKey string) map[string]int64 {
	sizes := make(map[string]int64, len(u.Maps))
	for _, m := range u.Maps {
		sizes[m.MapKey] = m.Bytes
	}
	removed := map[string]int64{}
	stuck := map[string]bool{}
	window := s.protectedWindow(ctx, h)
	for {
		live := make([]replay3dcache.Entry, 0, len(entries))
		for _, e := range entries {
			if _, gone := removed[e.Key]; gone {
				continue
			}
			if stuck[e.Key] {
				e.Kind = replay3dcache.KindLibrary
			}
			live = append(live, e)
		}
		plan := replay3dcache.PlanEviction(live, s.capBytes(), builtKey, s.now(), window)
		refused := false
		for _, key := range plan.Keys {
			if _, err := s.removeMap(ctx, h, u, key); err != nil {
				stuck[key], refused = true, true
				s.evictionRefused(ctx, key, err)
				continue
			}
			observability.IncCounter(MetricEvicted)
			removed[key] = sizes[key]
			slog.InfoContext(ctx, "replay3d: carte retirée par le plafond du cache", "map_key", key, "cap_bytes", s.capBytes())
		}
		if !refused {
			break
		}
	}
	if len(removed) > 0 {
		h.invalidateUsage()
	}
	return removed
}

// evictionRefused note le refus de la scène de retirer une carte : un autre processus la construit (comptée), ou une
// panne (journalisée) ; dans les deux cas la carte reste et l'éviction passe à la suivante.
func (s *Service) evictionRefused(ctx context.Context, mapKey string, err error) {
	if errors.Is(err, domain.ErrReplay3DBuilding) {
		observability.IncCounter(MetricEvictRefused)
		slog.InfoContext(ctx, "replay3d: carte en construction, non retirée par le plafond", "map_key", mapKey)
		return
	}
	slog.WarnContext(ctx, "replay3d: carte non retirée par le plafond", "map_key", mapKey, "err", err)
}

// removeMap retire une carte par la scène et remet à zéro l'état noté de ses matchs (ils restent enregistrés, mais
// ne sont plus prêts : plus de repère « rejeu 3D » dans les listes). u est la mesure qui nomme les matchs de la carte.
func (s *Service) removeMap(ctx context.Context, h *hosted, u domain.Replay3DUsage, mapKey string) (int64, error) {
	freed, err := h.scene.RemoveMap(mapKey)
	if err != nil {
		return 0, err
	}
	h.forgetShared(ctx, mapKey)
	h.mu.Lock()
	for _, m := range u.Maps {
		if m.MapKey != mapKey {
			continue
		}
		for _, id := range m.MatchIDs {
			if im := h.index[id]; im != nil {
				im.Standard, im.High = indexQuality{}, indexQuality{}
			}
		}
	}
	h.persistIndexLocked(ctx)
	h.mu.Unlock()
	return freed, nil
}

// purged est ce qu'une libération a retiré : la place rendue et le nombre de cartes retirées.
type purged struct {
	freed   int64
	removed int
	// missing : ce qui manque encore sur le disque pour une construction Standard une fois la libération faite ; zéro
	// quand la place est retrouvée (ou quand l'espace libre ne se lit pas : la garde ne décide alors rien).
	missing int64
}

// purge libère de la place à la demande du joueur : une carte, les fichiers d'un match, ou, sans précision, les
// cartes ouvertes il y a le plus longtemps jusqu'à retrouver la place d'une construction Standard.
func (s *Service) purge(ctx context.Context, h *hosted, req domain.Replay3DPurgeRequest) (purged, error) {
	defer h.invalidateUsage()
	switch {
	case req.MapKey != "":
		u, _ := s.measure(ctx, h, true)
		freed, err := s.removeMap(ctx, h, u, req.MapKey)
		return purged{freed: freed, removed: 1}, err
	case req.MatchID != "":
		freed, err := h.scene.RemoveMatch(req.MatchID)
		if err == nil {
			h.markReleased(ctx, req.MatchID)
		}
		return purged{freed: freed}, err
	}
	return s.purgeOldest(ctx, h)
}

// purgeOldest retire les cartes, la plus anciennement ouverte d'abord, jusqu'à ce que la garde d'espace accepte une
// construction Standard. Une carte en construction est sautée.
func (s *Service) purgeOldest(ctx context.Context, h *hosted) (purged, error) {
	u, ok := s.measure(ctx, h, true)
	if !ok {
		return purged{}, errors.New("replay3d: usage unreadable")
	}
	var out purged
	plan := replay3dcache.PlanEviction(s.mapEntries(ctx, h, u, ""), 0, "", s.now(), s.protectedWindow(ctx, h))
	for _, key := range plan.Keys {
		if d, checked := s.spaceDecision(ctx, h, domain.Replay3DQualityStandard); checked && d.Allowed {
			break
		}
		n, err := s.removeMap(ctx, h, u, key)
		if err != nil {
			slog.WarnContext(ctx, "replay3d: carte non retirée par la libération", "map_key", key, "err", err)
			continue
		}
		out.freed += n
		out.removed++
	}
	if d, checked := s.spaceDecision(ctx, h, domain.Replay3DQualityStandard); checked && !d.Allowed {
		out.missing = d.MissingBytes
	}
	return out, nil
}
