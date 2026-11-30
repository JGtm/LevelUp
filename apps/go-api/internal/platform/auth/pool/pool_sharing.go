package pool

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// sharedLeaseData est leaseData réservé au round-robin public : un slot exclu
// (propriétaire sans consentement) n'est pas acquérable, quel que soit son état de santé.
// L'état d'exclusion et la santé sont lus sous UN SEUL RLock.
func (s *slot) sharedLeaseData(now time.Time) (resolved *ResolvedTokens, gamertag string, limiter *rate.Limiter, ok bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.excluded || !s.healthy || now.Before(s.rateLimitedUntil) {
		return nil, "", nil, false
	}
	return s.resolved, s.gamertag, s.limiter, true
}

// consentDecision : la dernière décision de consentement enregistrée pour un xuid, et son instant.
type consentDecision struct {
	at     time.Time
	shared bool
}

// consentLog garde les décisions de SetShared, pour qu'une source lue avant elles (scan du magasin, appel
// d'AddOrUpdateSource qui résout une à trois secondes) ne les écrase pas (ADR 0038). Une entrée par xuid
// ayant reçu une décision depuis le démarrage : le journal reste de la taille du parc. Valeur zéro prête à
// l'emploi.
type consentLog struct {
	mu   sync.Mutex
	last map[string]consentDecision
}

// record enregistre la décision prise maintenant pour ce xuid.
func (c *consentLog) record(xuid string, shared bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.last == nil {
		c.last = make(map[string]consentDecision)
	}
	c.last[xuid] = consentDecision{at: time.Now(), shared: shared}
}

// since rend la dernière décision de ce xuid prise à partir de bound, faux s'il n'y en a pas.
func (c *consentLog) since(xuid string, bound time.Time) (shared, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	d, found := c.last[xuid]
	if !found || d.at.Before(bound) {
		return false, false
	}
	return d.shared, true
}

// applyConsent fait prévaloir sur src le consentement le plus récent que le pool connaît. Par ordre :
//  1. une décision de SetShared prise depuis la lecture de la source (src.ScannedAt, sinon `callAt`, le début
//     de l'appel) : la source ne la connaît pas ;
//  2. le compte encore à résoudre en tâche de fond (`pending`) qui porte une exclusion : rien ne dit laquelle
//     des deux lectures est la plus récente, la source ne le rend pas servable (défaut sûr, le re-scan suivant
//     tranche, le slot existant) ;
//  3. sinon la source.
//
// Une décision antérieure à la lecture de la source ne la masque pas : elle date d'avant le scan qui l'a
// produite.
func (p *poolImpl) applyConsent(src *CredentialSource, callAt time.Time, pending *CredentialSource) {
	bound := src.ScannedAt
	if bound.IsZero() {
		bound = callAt
	}
	if src.XUID != "" {
		if shared, ok := p.consent.since(src.XUID, bound); ok {
			src.PoolExcluded = !shared
			return
		}
	}
	if pending != nil && pending.PoolExcluded {
		src.PoolExcluded = true
	}
}

// slotFor retourne le slot d'un gamertag (nil si absent), index lu sous slotMu.
func (p *poolImpl) slotFor(gamertag string) *slot {
	p.slotMu.RLock()
	defer p.slotMu.RUnlock()
	idx, ok := p.slotsByKey[gtKey(p.titleSlug, gamertag)]
	if !ok {
		return nil
	}
	return p.slots[idx]
}

// IsWithheld implémente Pool.IsWithheld().
func (p *poolImpl) IsWithheld(gamertag string) bool {
	p.slotMu.RLock()
	idx, ok := p.slotsByKey[gtKey(p.titleSlug, gamertag)]
	if !ok {
		// Un compte encore à résoudre (résolution de fond) a déjà sa décision : sans accord, il ne
		// doit pas emprunter les jetons des autres le temps que son slot arrive.
		pending, isPending := p.fill.pendingSource(gtKey(p.titleSlug, gamertag))
		p.slotMu.RUnlock()
		return isPending && pending.PoolExcluded
	}
	s := p.slots[idx]
	p.slotMu.RUnlock()
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.excluded
}

// slotForXUID retourne le slot qui porte ce xuid (nil si aucun). Parcours linéaire : le
// pool compte quelques dizaines de slots au plus, et l'appel suit une action utilisateur.
func (p *poolImpl) slotForXUID(xuid string) *slot {
	if xuid == "" {
		return nil
	}
	p.slotMu.RLock()
	defer p.slotMu.RUnlock()
	for _, s := range p.slots {
		if s.xuidSnapshot() == xuid {
			return s
		}
	}
	return nil
}

// SetShared implémente Pool.SetShared().
func (p *poolImpl) SetShared(xuid string, shared bool) bool {
	if xuid != "" {
		// Avant toute application : une résolution en cours (AddOrUpdateSource) la voit, même sans slot.
		p.consent.record(xuid, shared)
	}
	s := p.slotForXUID(xuid)
	if s == nil {
		// Aucun slot : peut-être un compte encore à résoudre. Sa décision est portée par sa source en
		// attente, appliquée à son slot à la création. La recherche se fait sous slotMu : un slot
		// installé entre les deux ne passe pas inaperçu.
		p.slotMu.RLock()
		defer p.slotMu.RUnlock()
		for _, sl := range p.slots {
			if sl.xuidSnapshot() == xuid {
				s = sl
				break
			}
		}
		if s == nil {
			return p.fill.setShared(xuid, shared)
		}
	}
	s.mu.Lock()
	changed := s.excluded == shared
	s.excluded = !shared
	gamertag := s.gamertag
	s.mu.Unlock()
	if shared {
		p.fill.signal() // un consentement rendu rouvre le tour de rôle public aux acquisitions en attente
	}
	if changed {
		slog.InfoContext(context.Background(), "pool: consentement de mise en commun appliqué",
			"gamertag", gamertag, "xuid", xuid, "shared", shared)
	}
	return true
}
