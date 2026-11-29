package pool

// pool_cooldown.go — les cooldowns du pool : global (429/503 sans token identifié) et par token
// (429 imputé à un compte, avec réduction AIMD de son débit).

import (
	"context"
	"log/slog"
	"time"

	"levelup/go-api/internal/platform/ratebudget"
)

// maxBackoffShift borne le décalage exponentiel du cooldown 429 (globalCooldown<<shift).
// maxCooldown borne la durée totale d'un cooldown (Retry-After ou backoff).
const (
	maxBackoffShift = 4
	maxCooldown     = 5 * time.Minute
)

// Cooldown per-token sur 429 (rate-limit d'API imputable à UN token précis).
const (
	// perToken429BaseCooldown : durée par défaut de mise à l'écart d'un token
	// rate-limité quand le serveur ne fournit pas de Retry-After.
	perToken429BaseCooldown = 2 * time.Second
	// perToken429MaxCooldown : plafond d'un cooldown per-token.
	perToken429MaxCooldown = 60 * time.Second
	// perToken429WarnCooldown : au-delà, la mise à l'écart d'un token n'est plus un simple ralentissement
	// absorbé (INFO) mais une pause longue, signalée en WARN.
	perToken429WarnCooldown = 30 * time.Second
)

// cooldownDuration rend la durée du cooldown global : max(Retry-After, backoff exponentiel sur
// globalCooldown), planchée à globalCooldown et bornée à maxCooldown. cooldownMu tenu par l'appelant
// (consecutive429).
func (p *poolImpl) cooldownDuration(retryAfter time.Duration) time.Duration {
	shift := p.consecutive429
	if shift > maxBackoffShift {
		shift = maxBackoffShift
	}
	dur := p.globalCooldown << shift
	if retryAfter > dur {
		dur = retryAfter
	}
	if dur < p.globalCooldown {
		dur = p.globalCooldown // plancher : jamais sous le cooldown de base
	}
	if dur > maxCooldown {
		dur = maxCooldown
	}
	return dur
}

// OnHTTPError signale une erreur HTTP (429/503) et déclenche un cooldown global.
// Non-bloquant : tous les tokens sont marqués malsains et le refresher est suspendu.
// retryAfter > 0 = durée du header Retry-After (prioritaire) ; sinon backoff
// exponentiel sur globalCooldown pour les 429 répétés, borné à maxCooldown.
//
// Machine à états backoff/cooldown cohésive (Retry-After vs exponentiel, marquage
// tokens, suspension refresher) — un seul flux de décision (K3f, exemption).
//
//nolint:funlen
func (p *poolImpl) OnHTTPError(statusCode int, retryAfter time.Duration) {
	if statusCode != 429 && statusCode != 503 {
		// Ignorer les autres codes d'erreur.
		return
	}

	p.cooldownMu.Lock()
	defer p.cooldownMu.Unlock()

	// Si le cooldown précédent a EXPIRÉ, on en est sortis sainement → repartir du
	// palier de base (ne pas dépendre du seul tick 10s du refresher pour reset le
	// backoff). Sans ça, un 429 frais juste après l'expiration réutiliserait un
	// consecutive429 gonflé → cooldown de 5min au lieu de ~30s.
	if p.coolingDown && !time.Now().Before(p.cooldownUntil) {
		p.coolingDown = false
		p.consecutive429 = 0
	}

	// Durée de cooldown : max(Retry-After, backoff exponentiel), planchée à
	// globalCooldown. Le backoff N'EST PLUS neutralisé par la présence d'un
	// Retry-After (ancien bug : Retry-After=1s remettait consecutive429=0 → thrash
	// loop d'1s à vie). Des rate-errors répétées escaladent donc toujours, même
	// quand le serveur renvoie un petit Retry-After. NB : consecutive429 n'est
	// incrémenté QUE dans les branches qui posent/prolongent réellement le cooldown
	// (pas dans la branche « ignoré pendant un cooldown plus long ») — sinon un
	// burst de 429 concurrents sur-escaladerait le backoff jusqu'à maxCooldown.
	honored := retryAfter > 0
	dur := p.cooldownDuration(retryAfter)
	newUntil := time.Now().Round(0).Add(dur) // horloge murale, voir tokencache.cacheExpiryFor

	// Déjà en cooldown : n'écraser QUE si le nouveau délai est plus tardif (un
	// Retry-After plus long ne doit pas être ignoré). Les métriques ne sont
	// comptées que si le cooldown est RÉELLEMENT (ré)appliqué — un 429 ignoré
	// pendant un cooldown plus long ne doit pas incrémenter cooldowns_total ni
	// retry_after_honored_total.
	if p.coolingDown && time.Now().Before(p.cooldownUntil) {
		if newUntil.After(p.cooldownUntil) {
			p.cooldownUntil = newUntil
			p.consecutive429++ // escalade uniquement quand on prolonge réellement
			cooldownExtendedTotal.Add(1)
			recordCooldownMetrics(statusCode, honored)
			lastCooldownSeconds.Set(int64(dur.Seconds()))
			slog.WarnContext(context.Background(), "pool: cooldown prolongé",
				"status", statusCode, "cooldown_s", dur.Seconds(), "retry_after_honored", honored)
		} else {
			slog.DebugContext(context.Background(), "pool: OnHTTPError ignoré pendant cooldown plus long",
				"status", statusCode)
		}
		return
	}

	// Déclencher le cooldown global.
	p.coolingDown = true
	p.cooldownUntil = newUntil
	p.consecutive429++ // escalade uniquement quand on déclenche réellement
	recordCooldownMetrics(statusCode, honored)
	lastCooldownSeconds.Set(int64(dur.Seconds()))

	slog.WarnContext(context.Background(), "pool: cooldown global déclenché",
		"status", statusCode, "cooldown_s", dur.Seconds(), "retry_after_honored", honored)

	// Marquer tous les tokens comme malsains (non-bloquant). Snapshot de p.slots
	// sous slotMu (append concurrent possible) — ordre cooldownMu→slotMu, sans cycle.
	p.slotMu.RLock()
	slots := p.slots
	p.slotMu.RUnlock()
	for _, slot := range slots {
		slot.mu.Lock()
		slot.healthy = false
		slot.mu.Unlock()
	}

	slog.InfoContext(context.Background(), "pool: tous les tokens marqués malsains (cooldown)",
		"count", len(slots))
}

// On429ForToken implémente Pool.On429ForToken : cooldown TEMPOREL borné sur le seul
// token fautif, sans cooldown global ni re-exchange. Le token reste valide (un 429
// est un throttle d'API, pas un échec d'auth) — il est juste skippé par l'acquisition
// jusqu'à expiration du cooldown, puis redevient acquérable seul. Les autres tokens
// continuent de servir : fini le scorched-earth où un 429 isolé mettait les 7 en pause.
func (p *poolImpl) On429ForToken(gamertag string, retryAfter time.Duration) {
	if gamertag == "" {
		// Sans token identifiable, filet global borné plutôt qu'ignorer le signal.
		p.OnHTTPError(429, retryAfter)
		return
	}
	p.slotMu.RLock()
	slotIdx, ok := p.slotsByKey[gtKey(p.titleSlug, gamertag)]
	p.slotMu.RUnlock()
	if !ok {
		// Gamertag hors pool (source retirée) : ne PAS nuke le pool, juste tracer.
		slog.DebugContext(context.Background(), "pool: On429ForToken gamertag inconnu, ignoré",
			"gamertag", gamertag)
		return
	}

	cooldown := retryAfter
	if cooldown <= 0 {
		cooldown = perToken429BaseCooldown
	}
	if cooldown > perToken429MaxCooldown {
		cooldown = perToken429MaxCooldown
	}
	until := time.Now().Add(cooldown)

	p.slotMu.RLock()
	slot := p.slots[slotIdx]
	p.slotMu.RUnlock()
	slot.mu.Lock()
	if until.After(slot.rateLimitedUntil) {
		slot.rateLimitedUntil = until
	}
	xuid := slot.xuid
	slot.mu.Unlock()

	// AIMD (sujet 2 T2) : multiplicative decrease — le débit du COMPTE est
	// divisé par 2 (plancher ratebudget.minRPS). Comme le limiteur est partagé
	// par-xuid (T1), le ralentissement s'applique immédiatement à TOUS les
	// consommateurs du compte (pool, career_live, worldenrich). La restauration
	// additive se fait au tick du refresher (comptes sains uniquement).
	newRPS := ratebudget.HalveRPS(xuid)

	perToken429Absorbed.Add(1)
	// Un 429 absorbé par la mise à l'écart du token est nominal (INFO, compté) ; une pause longue reste un WARN.
	level := slog.LevelInfo
	if cooldown > perToken429WarnCooldown {
		level = slog.LevelWarn
	}
	slog.Log(context.Background(), level, "pool: token rate-limité (429) — cooldown per-token + AIMD",
		"gamertag", gamertag, "cooldown_s", cooldown.Seconds(), "rps_after_halve", newRPS)
}
