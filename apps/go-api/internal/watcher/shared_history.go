package watcher

import (
	"context"
	"sync"
	"time"

	"levelup/go-api/internal/ctxkeys"
)

// SharedHistoryTTL est la durée pendant laquelle une lecture de l'historique sert aux autres lecteurs : les deux
// boucles qui lisent l'historique d'un joueur (le poller de matchs du suivi de présence et la vérification rapide
// du jeu) tournent chacune sur une période de 30 s, de phases quelconques ; au-delà de la moitié de la période, l'une
// ou l'autre rencontre toujours la lecture de sa voisine, donc une seule lecture par cycle.
const SharedHistoryTTL = 20 * time.Second

// SharedHistory est un [MatchFetcher] qui partage la dernière lecture réussie de chaque (titre, joueur, fenêtre)
// entre ses appelants pendant sa durée de validité. Les lectures simultanées d'une même clé n'en font qu'une. Une
// lecture en échec n'est jamais gardée : l'erreur est rendue telle quelle à l'appelant qui l'a provoquée, et les
// suivants retentent.
type SharedHistory struct {
	inner MatchFetcher
	ttl   time.Duration
	now   func() time.Time

	mu      sync.Mutex
	entries map[historyKey]*historyEntry
}

type historyKey struct {
	title, xuid string
	count       int
}

// historyEntry : la lecture d'une clé ; son verrou sérialise les lectures concurrentes.
type historyEntry struct {
	mu  sync.Mutex
	at  time.Time
	ids []string
	ok  bool
}

// NewSharedHistory enveloppe `inner` ; ttl <= 0 vaut [SharedHistoryTTL].
func NewSharedHistory(inner MatchFetcher, ttl time.Duration) *SharedHistory {
	if ttl <= 0 {
		ttl = SharedHistoryTTL
	}
	return &SharedHistory{inner: inner, ttl: ttl, now: time.Now, entries: make(map[historyKey]*historyEntry)}
}

// FetchRecentMatchIDs rend la lecture partagée si elle est encore valide, sinon lit et la range.
func (h *SharedHistory) FetchRecentMatchIDs(ctx context.Context, xuid string, count int) ([]string, error) {
	key := historyKey{title: ctxkeys.TitleSlug(ctx), xuid: xuid, count: count}
	h.mu.Lock()
	e := h.entries[key]
	if e == nil {
		e = &historyEntry{}
		h.entries[key] = e
	}
	h.mu.Unlock()

	e.mu.Lock()
	defer e.mu.Unlock()
	if e.ok && h.now().Sub(e.at) < h.ttl {
		return append([]string(nil), e.ids...), nil
	}
	ids, err := h.inner.FetchRecentMatchIDs(ctx, xuid, count)
	if err != nil {
		e.ok = false
		return nil, err
	}
	e.at, e.ids, e.ok = h.now(), append([]string(nil), ids...), true
	return ids, nil
}

var _ MatchFetcher = (*SharedHistory)(nil)
