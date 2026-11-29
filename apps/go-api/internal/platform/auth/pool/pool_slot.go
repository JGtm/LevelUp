package pool

// pool_slot.go — le slot : un jeton résolu, son limiteur de débit et son état de santé.

import (
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// slot encapsule l'état d'un token dans le pool.
// Chaque slot possède son propre *rate.Limiter (Option 2 de l'audit 2026-05-21) :
// PerTokenRPS appliqué par identité distincte → throughput global = PerTokenRPS × Size().
type slot struct {
	gamertag    string
	xuid        string
	resolved    *ResolvedTokens
	limiter     *rate.Limiter // rate-limit par-token, partagé entre tous les leases sortants
	mu          sync.RWMutex
	healthy     bool // faux après 401/403, remis vrai après Refresh réussi
	lastRefresh time.Time
	// rateLimitedUntil : le token a pris un 429 (rate-limit d'API, PAS un échec
	// d'auth) — il reste VALIDE mais est skippé par l'acquisition jusqu'à cette
	// date. Auto-résorption temporelle, SANS re-exchange (un 429 ne justifie pas
	// de refaire la chaîne XBL/XSTS). Distinct de healthy (401/403 = token mort).
	rateLimitedUntil time.Time
	// lastAttempt : dernière tentative de refresh (réactive ou proactive), pour
	// throttler le refresh proactif near-expiry.
	lastAttempt time.Time
	// excluded : le propriétaire n'a pas consenti à la mise en commun (cf. pool_sharing.go).
	// Le slot n'est alors jamais servi par PolicyAnyPublic.
	excluded bool
}

// leaseData retourne, sous UN SEUL RLock, si le slot est acquérable MAINTENANT
// (sain — pas de 401/403 — ET hors cooldown de rate-limit 429) et les données
// nécessaires à un Lease capturées de façon COHÉRENTE. Capturer resolved/limiter
// ici (et non hors verrou comme avant) élimine la data race avec le refresher
// async et AddOrUpdateSource, qui réassignent slot.resolved sous slot.mu. Le
// *ResolvedTokens pointé est immuable après création (le refresher REMPLACE le
// pointeur, ne le mute pas), donc lire resolved.Tokens après le RUnlock est sûr.
func (s *slot) leaseData(now time.Time) (resolved *ResolvedTokens, gamertag string, limiter *rate.Limiter, ok bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.healthy || now.Before(s.rateLimitedUntil) {
		return nil, "", nil, false
	}
	return s.resolved, s.gamertag, s.limiter, true
}

// gtKey construit la clé composite (titleSlug, gamertag) du registre de slots
// (Phase 1.6). Le séparateur NUL ne peut apparaître dans un gamertag Xbox ni
// dans un slug, ce qui évite toute collision entre deux titres pour un même
// gamertag. Un titleSlug vide (sources legacy/tests sans titre) dégrade
// proprement vers une clé gamertag-only — comportement historique inchangé.
func gtKey(titleSlug, gamertag string) string {
	return titleSlug + "\x00" + gamertag
}

// aimdRestorePerTick : pas de restauration additive du débit d'un compte sain
// par tick du refresher (10s) → ~+0,6 RPS/min, plafonné au nominal (ratebudget).
// Lent volontairement : après un 429, on re-teste la limite en douceur.
const aimdRestorePerTick = 0.1

// acquirableForRestore : le compte du slot mérite une restauration AIMD —
// sain (pas de 401/403) ET hors cooldown 429.
func (s *slot) acquirableForRestore() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.healthy && !time.Now().Before(s.rateLimitedUntil)
}

// xuidSnapshot lit le xuid sous lock (AddOrUpdateSource peut le réécrire).
func (s *slot) xuidSnapshot() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.xuid
}
