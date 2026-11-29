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
			p.refreshTick(baseCtx)
		}
	}
}

// refreshTick : un tick de la boucle. Sans effet pendant le cooldown global ; sinon restaure le débit des
// comptes sains (AIMD) puis lance le refresh des slots qui en ont besoin.
func (p *poolImpl) refreshTick(baseCtx context.Context) {
	if p.stillCoolingDown(baseCtx) {
		return
	}

	// Snapshot de p.slots sous RLock : AddOrUpdateSource peut append
	// (réalloc du backing array) concurremment (re-scan Discovery 15min).
	p.slotMu.RLock()
	slots := p.slots
	p.slotMu.RUnlock()

	// AIMD (sujet 2 T2) : restauration additive du débit des comptes SAINS
	// et hors cooldown 429 (+aimdRestorePerTick par tick 10s, plafonnée au
	// nominal par ratebudget).
	for _, sl := range slots {
		if sl.acquirableForRestore() {
			ratebudget.RestoreStep(sl.xuidSnapshot(), aimdRestorePerTick)
		}
	}
	// Refresh des malsains (réactif) ET, PROACTIVEMENT, des tokens sains dont l'expiry approche — pour
	// qu'aucune requête ne découvre l'expiration par un échec (sonde de santé de fond).
	for _, sl := range slots {
		p.refreshIfNeeded(baseCtx, sl)
	}
}

// stillCoolingDown rend vrai tant que le cooldown global court ; à son échéance, le lève et remet le
// backoff à zéro.
func (p *poolImpl) stillCoolingDown(baseCtx context.Context) bool {
	p.cooldownMu.Lock()
	defer p.cooldownMu.Unlock()
	if p.coolingDown && time.Now().Before(p.cooldownUntil) {
		return true
	}
	if p.coolingDown {
		p.coolingDown = false
		p.consecutive429 = 0 // reset du backoff à la sortie saine du cooldown
		slog.InfoContext(baseCtx, "pool: cooldown global levé")
	}
	return false
}

// refreshIfNeeded lance, sans bloquer la boucle, le refresh d'un slot malsain (réactif) ou sain proche de
// l'expiry (proactif, throttlé pour ne pas re-exchanger en boucle si l'échange échoue).
func (p *poolImpl) refreshIfNeeded(baseCtx context.Context, sl *slot) {
	sl.mu.RLock()
	healthy := sl.healthy
	lastAttempt := sl.lastAttempt
	var expiresAt time.Time
	if sl.resolved != nil {
		expiresAt = sl.resolved.ExpiresAt
	}
	sl.mu.RUnlock()

	nearExpiry := !expiresAt.IsZero() && time.Until(expiresAt) < proactiveRefreshThreshold
	proactive := healthy && nearExpiry && time.Since(lastAttempt) > proactiveRefreshMinInterval
	if healthy && !proactive {
		return
	}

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
	// Asynchrone, sans bloquer la loop. On passe le *slot capturé (pas d'index) → aucune lecture de
	// p.slots hors lock.
	go p.refreshSlot(baseCtx, sl, sl.gamertag, reason)
}

// refreshSlot re-échange le token d'un slot et le remet sain en cas de succès.
func (p *poolImpl) refreshSlot(baseCtx context.Context, s *slot, gt, reason string) {
	ctx, cancel := context.WithTimeout(baseCtx, 10*time.Second)
	defer cancel()

	refreshed, err := p.resolver.Refresh(ctx, gt)
	if err != nil {
		// Échec permanent récent servi par le cache négatif : Debug (la loop repasse toutes les 10s, le
		// WARN initial a déjà été émis par le resolver).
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
}
