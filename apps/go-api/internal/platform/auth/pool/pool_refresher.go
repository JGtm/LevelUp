package pool

// pool_refresher.go — la boucle de fond du pool : levée du cooldown global, restauration AIMD du débit
// des comptes sains, refresh des jetons malsains ou proches de l'expiration.

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"levelup/go-api/internal/observability/logging"
	"levelup/go-api/internal/platform/ratebudget"
)

// Refresh proactif near-expiry : la sonde de fond rafraîchit un token SAIN dont
// l'expiry approche, pour qu'aucune requête ne DÉCOUVRE l'expiration par un échec.
const (
	proactiveRefreshThreshold   = 15 * time.Minute
	proactiveRefreshMinInterval = 60 * time.Second
)

// refresherLoop en arrière-plan, rafraîchit les tokens malsains ou proches de l'expiration.
//
// Boucle goroutine ticker+select+shutdown cohésive ; découper le corps du select
// romprait la lisibilité du cycle de vie (K3f, exemption).
//
//nolint:funlen
func (p *poolImpl) refresherLoop(baseCtx context.Context) {
	// Sprint B1 commit 17 : event_id sur la loop globale. Les opérations
	// individuelles (Refresh par slot) génèrent leur propre sous-event_id
	// via Resolver.Refresh.
	baseCtx, loopID := logging.WithEvent(baseCtx, "auth.refresher_loop")
	slog.InfoContext(baseCtx, "pool: refresher loop démarré", "event", loopID)

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-p.stopCh:
			return

		case <-ticker.C:
			// Vérifier cooldown global.
			p.cooldownMu.Lock()
			if p.coolingDown && time.Now().Before(p.cooldownUntil) {
				p.cooldownMu.Unlock()
				continue
			}
			if p.coolingDown {
				p.coolingDown = false
				p.consecutive429 = 0 // reset du backoff à la sortie saine du cooldown
				slog.InfoContext(baseCtx, "pool: cooldown global levé")
			}
			p.cooldownMu.Unlock()

			// Snapshot de p.slots sous RLock : AddOrUpdateSource peut append
			// (réalloc du backing array) concurremment (re-scan Discovery 15min).
			p.slotMu.RLock()
			slots := p.slots
			p.slotMu.RUnlock()

			// Parcourir les slots : refresh les malsains (réactif) ET, PROACTIVEMENT,
			// les tokens sains dont l'expiry approche — pour qu'aucune requête ne
			// découvre l'expiration par un échec (sonde de santé de fond).
			// AIMD (sujet 2 T2) : restauration additive du débit des comptes SAINS
			// et hors cooldown 429 (+aimdRestorePerTick par tick 10s, plafonnée au
			// nominal par ratebudget).
			for _, sl := range slots {
				if sl.acquirableForRestore() {
					ratebudget.RestoreStep(sl.xuidSnapshot(), aimdRestorePerTick)
				}
			}
			for _, sl := range slots {
				sl.mu.RLock()
				healthy := sl.healthy
				lastAttempt := sl.lastAttempt
				var expiresAt time.Time
				if sl.resolved != nil {
					expiresAt = sl.resolved.ExpiresAt
				}
				sl.mu.RUnlock()

				// Proactif : token SAIN proche de l'expiry, throttlé pour ne pas
				// re-exchanger en boucle si l'échange échoue.
				nearExpiry := !expiresAt.IsZero() && time.Until(expiresAt) < proactiveRefreshThreshold
				proactive := healthy && nearExpiry && time.Since(lastAttempt) > proactiveRefreshMinInterval

				if !healthy || proactive {
					// reason distingue le refresh réactif (token 401/403 mort) du refresh
					// PROACTIF de la sonde de fond — pour qu'un opérateur voie dans logs/
					// que la sonde tourne (répond à la demande « savoir en background si
					// un token est sain »).
					reason := "reactive"
					if proactive {
						reason = "proactive"
						slog.DebugContext(baseCtx, "pool: sonde santé — refresh proactif near-expiry déclenché",
							"gamertag", sl.gamertag, "expires_in_s", time.Until(expiresAt).Seconds())
					}
					sl.mu.Lock()
					sl.lastAttempt = time.Now()
					sl.mu.Unlock()
					// Asynchronously refresh sans bloquer la loop. On passe le *slot
					// capturé (pas d'index) → aucune lecture de p.slots hors lock.
					go func(s *slot, gt, reason string) {
						ctx, cancel := context.WithTimeout(baseCtx, 10*time.Second)
						defer cancel()

						refreshed, err := p.resolver.Refresh(ctx, gt)
						if err != nil {
							// Échec permanent récent servi par le cache négatif :
							// Debug (la loop repasse toutes les 10s, le WARN initial
							// a déjà été émis par le resolver).
							if errors.Is(err, ErrPermanentAuthFailure) {
								slog.DebugContext(ctx, "pool: refresh court-circuité (échec permanent récent)",
									"gamertag", gt, "reason", reason)
								return
							}
							slog.ErrorContext(ctx, "pool: refresh échoué",
								"gamertag", gt, "reason", reason, "err", err)
							return
						}

						// Mettre à jour le slot (pointeur capturé, pas de p.slots hors lock).
						s.mu.Lock()
						s.resolved = refreshed
						s.healthy = true
						s.lastRefresh = time.Now()
						s.mu.Unlock()
						p.fill.signal() // retour de santé : réveille les acquisitions en attente (résolution de fond)

						slog.InfoContext(ctx, "pool: token rafraîchi avec succès",
							"gamertag", gt, "reason", reason)
					}(sl, sl.gamertag, reason)
				}
			}
		}
	}
}
