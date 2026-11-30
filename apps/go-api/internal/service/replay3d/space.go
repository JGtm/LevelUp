package replay3d

// space.go — la place que prend le dossier des fichiers 3D : mesure (mise en cache brève), plafond du cache des
// cartes (D-11 : au-delà, les cartes ouvertes il y a le plus longtemps sont retirées, jamais celle du rejeu
// ouvert ni les bibliothèques communes) et libération à la demande du joueur. Les règles de choix sont pures
// (`analysis/replay3dcache`) ; ce fichier lit les tailles, exécute la décision par la scène et tient l'index.
//
// Le plafond compte les cartes et les calques de leurs matchs ; les bibliothèques communes et le dépôt de
// textures s'affichent à part.

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"time"

	"levelup/go-api/internal/analysis/replay3dcache"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability"
)

// usageCache garde la dernière mesure du dossier : elle parcourt tous les fichiers construits.
type usageCache struct {
	mu sync.Mutex
	at time.Time
	u  domain.Replay3DUsage
}

// measure mesure le dossier par la scène, ou rend la mesure encore fraîche. force : mesurer maintenant (après une
// construction ou un retrait).
func (s *Service) measure(ctx context.Context, h *hosted, force bool) (domain.Replay3DUsage, bool) {
	h.usage.mu.Lock()
	defer h.usage.mu.Unlock()
	if !force && !h.usage.at.IsZero() && time.Since(h.usage.at) < s.cfg.Prep.usageTTL() {
		return h.usage.u, true
	}
	u, err := h.scene.Usage()
	if err != nil {
		slog.WarnContext(ctx, "replay3d: place occupée illisible", "data_dir", h.at.DataDir, "err", err)
		return h.usage.u, false
	}
	h.usage.u, h.usage.at = u, time.Now()
	return u, true
}

func (h *hosted) invalidateUsage() {
	h.usage.mu.Lock()
	h.usage.at = time.Time{}
	h.usage.mu.Unlock()
}

// mapEntries rend les cartes de la mesure comme entrées du cache, avec leur dernière ouverture. La carte de
// protectedKey compte dans la place sans pouvoir être retirée (l'entrée vaut alors une bibliothèque).
func (h *hosted) mapEntries(u domain.Replay3DUsage, protectedKey string) []replay3dcache.Entry {
	h.mu.Lock()
	defer h.mu.Unlock()
	entries := make([]replay3dcache.Entry, 0, len(u.Maps))
	for _, m := range u.Maps {
		kind := replay3dcache.KindMap
		if protectedKey != "" && m.MapKey == protectedKey {
			kind = replay3dcache.KindLibrary
		}
		entries = append(entries, replay3dcache.Entry{
			Key: m.MapKey, Kind: kind, SizeBytes: m.Bytes, LastOpened: h.mapLastOpenedLocked(m),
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

// enforceCap ramène le cache des cartes sous le plafond du réglage : les cartes ouvertes il y a le plus longtemps
// partent d'abord ; la carte de builtMatch et celle du rejeu ouvert ne sont jamais retirées, ni une carte que l'on
// construit (la scène refuse). Les matchs d'une carte retirée restent enregistrés : elle se reconstruit à la
// demande. Rend le dépassement qui reste, en octets : zéro quand le plafond est tenu.
func (s *Service) enforceCap(ctx context.Context, h *hosted, builtMatch string) int64 {
	u, ok := s.measure(ctx, h, true)
	if !ok {
		return 0
	}
	builtKey := mapKeyOf(u, builtMatch)
	plan := replay3dcache.PlanEviction(h.mapEntries(u, h.openMapKey(u)), s.capBytes(), builtKey)
	sizes := make(map[string]int64, len(u.Maps))
	var total int64
	for _, m := range u.Maps {
		sizes[m.MapKey] = m.Bytes
		total += m.Bytes
	}
	for _, key := range plan.Keys {
		if _, err := s.removeMap(ctx, h, u, key); err != nil {
			slog.WarnContext(ctx, "replay3d: carte non retirée par le plafond", "map_key", key, "err", err)
			continue
		}
		observability.IncCounter(MetricEvicted)
		total -= sizes[key]
		slog.InfoContext(ctx, "replay3d: carte retirée par le plafond du cache", "map_key", key, "cap_bytes", s.capBytes())
	}
	if len(plan.Keys) > 0 {
		h.invalidateUsage()
	}
	return max(total-s.capBytes(), 0)
}

// removeMap retire une carte par la scène et remet à zéro l'état noté de ses matchs (ils restent enregistrés).
// u est la mesure qui nomme les matchs de la carte.
func (s *Service) removeMap(ctx context.Context, h *hosted, u domain.Replay3DUsage, mapKey string) (int64, error) {
	freed, err := h.scene.RemoveMap(mapKey)
	if err != nil {
		return 0, err
	}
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

// purge libère de la place à la demande du joueur : une carte, les fichiers d'un match, ou, sans précision, les
// cartes ouvertes il y a le plus longtemps jusqu'à retrouver la place d'une construction Standard.
func (s *Service) purge(ctx context.Context, h *hosted, req domain.Replay3DPurgeRequest) (domain.Replay3DPurgeResult, error) {
	defer h.invalidateUsage()
	switch {
	case req.MapKey != "":
		u, _ := s.measure(ctx, h, true)
		freed, err := s.removeMap(ctx, h, u, req.MapKey)
		return s.purgeResult(ctx, h, freed, 1, err)
	case req.MatchID != "":
		freed, err := h.scene.RemoveMatch(req.MatchID)
		if err == nil {
			h.markUnregistered(ctx, req.MatchID)
		}
		return s.purgeResult(ctx, h, freed, 0, err)
	}
	return s.purgeOldest(ctx, h)
}

// purgeOldest retire les cartes, la plus anciennement ouverte d'abord, jusqu'à ce que la garde d'espace accepte une
// construction Standard. Une carte en construction est sautée.
func (s *Service) purgeOldest(ctx context.Context, h *hosted) (domain.Replay3DPurgeResult, error) {
	u, ok := s.measure(ctx, h, true)
	if !ok {
		return domain.Replay3DPurgeResult{}, errors.New("replay3d: usage unreadable")
	}
	var freed int64
	removed := 0
	for _, key := range replay3dcache.PlanEviction(h.mapEntries(u, ""), 0, "").Keys {
		if d, checked := s.spaceDecision(ctx, h, domain.Replay3DQualityStandard); checked && d.Allowed {
			break
		}
		n, err := s.removeMap(ctx, h, u, key)
		if err != nil {
			slog.WarnContext(ctx, "replay3d: carte non retirée par la libération", "map_key", key, "err", err)
			continue
		}
		freed += n
		removed++
	}
	return s.purgeResult(ctx, h, freed, removed, nil)
}

// purgeResult compose la réponse de la libération.
func (s *Service) purgeResult(ctx context.Context, h *hosted, freed int64, removed int, err error) (domain.Replay3DPurgeResult, error) {
	if err != nil {
		return domain.Replay3DPurgeResult{}, err
	}
	d, checked := s.spaceDecision(ctx, h, domain.Replay3DQualityStandard)
	res := domain.Replay3DPurgeResult{FreedBytes: freed, RemovedMaps: removed, Satisfied: !checked || d.Allowed}
	res.Message = purgeMessage(ctx, freed, removed)
	return res, nil
}
