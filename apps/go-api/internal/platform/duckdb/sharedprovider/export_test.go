package sharedprovider

import (
	"context"
	"sync"
	"time"

	"levelup/go-api/internal/platform/readbudget"
)

// Helpers test-only exposés dans le scope `_test` du package (compilés
// uniquement quand `go test` est invoqué). Permettent aux tests black-box
// (`package sharedprovider_test`) de manipuler des champs internes sans
// élargir l'API publique.

// SetReadyTimeoutForTest configure le délai max d'attente d'un Get pendant
// un swap. Par défaut 30s — réduit à ~100ms en tests pour ne pas allonger
// inutilement la suite.
func SetReadyTimeoutForTest(p Provider, d time.Duration) {
	p.(*providerImpl).readyTimeout = d
}

// SetRetryBaseBackoffForTest configure le délai initial du retry loop reopen
// RO. Par défaut 1s (5 tentatives sur ~30s, aligné production). Réduit à
// ~50ms en tests pour valider la récupération sans attendre des secondes.
func SetRetryBaseBackoffForTest(p Provider, d time.Duration) {
	p.(*providerImpl).retryBaseBackoff = d
}

// SetFailNextReopenForTest arme un hook qui fait échouer le prochain appel
// à tryReopenROLocked sans tenter l'OpenReadOnly. Le flag est consommé après
// un seul échec (CompareAndSwap), permettant au retry loop de réussir
// ensuite — utile pour valider le contrat dégradé/recovery (T11).
func SetFailNextReopenForTest(p Provider, fail bool) {
	p.(*providerImpl).failNextReopen.Store(fail)
}

// SetDrainTimeoutForTest configure le délai max d'attente du drain des
// readers en vol pendant la phase 2 d'AcquireWriter. Par défaut 5s — réduit
// à ~200ms en tests pour valider rapidement le rollback sur drain expiré.
func SetDrainTimeoutForTest(p Provider, d time.Duration) {
	p.(*providerImpl).drainTimeout = d
}

// SetRWHoldWatchdogForTest configure le seuil du watchdog de détention du
// writer RW. Par défaut 2s (defaultRWHoldWatchdog) — réduit à ~50ms en tests
// pour valider le fire sans allonger la suite. À appeler AVANT AcquireWriter
// (le timer s'arme à l'acquisition). d <= 0 désactive le watchdog.
func SetRWHoldWatchdogForTest(p Provider, d time.Duration) {
	p.(*providerImpl).rwHoldWatchdog = d
}

// SetSlowSwapThresholdForTest configure le seuil au-delà duquel une phase du
// cycle B-swap est journalisée en INFO au lieu de DEBUG. Par défaut 2s
// (defaultSlowSwapThreshold) — abaissé à ~1ns en tests pour qualifier n'importe
// quel cycle de « lent » sans devoir en fabriquer un vraiment long. d <= 0
// désactive la remontée INFO (tout le nominal reste en DEBUG).
func SetSlowSwapThresholdForTest(p Provider, d time.Duration) {
	p.(*providerImpl).slowSwapThreshold = d
}

// OpenRWRefusalsForTest rend le compteur des OpenReadWrite refusés pendant un swap
// (shared_provider_swap_failures_total{reason="open_rw"}), process-wide.
func OpenRWRefusalsForTest() int64 {
	initMetrics()
	return mapInt(swapFailuresTotal, failReasonOpenRW)
}

// SetSlowReaderThresholdForTest configure le seuil au-delà duquel une lecture est journalisée
// au relâchement (défaut defaultSlowReaderThreshold). d <= 0 désactive le journal.
func SetSlowReaderThresholdForTest(p Provider, d time.Duration) {
	p.(*providerImpl).slowReaderThreshold = d
}

// SlowReadersForTest rend le compteur shared_provider_reader_slow_total, process-wide.
func SlowReadersForTest() int64 {
	initMetrics()
	return readerSlowTotal.Value()
}

// SetHoldAlarmForTest configure le second seuil (prise du writer et lecture) au-delà duquel une ligne est
// écrite quel que soit l'épisode en cours. d <= 0 le désactive.
func SetHoldAlarmForTest(p Provider, d time.Duration) {
	impl := p.(*providerImpl)
	impl.rwHoldAlarm, impl.readerAlarm = d, d
}

// SetReaderTurnForTest configure l'attente maximale du passage des lectures en attente avant la
// fermeture de la porte (timeout <= 0 : pas de tour) et la fenêtre de lecture qui le suit
// (window <= 0 : pas de fenêtre). À appeler hors de toute prise d'écrivain.
func SetReaderTurnForTest(p Provider, timeout, window time.Duration) {
	impl := p.(*providerImpl)
	impl.readerTurnTimeout, impl.readerWindow = timeout, window
}

// ReadersWaitingForTest rend le nombre de lectures endormies sur le provider.
func ReadersWaitingForTest(p Provider) int {
	impl := p.(*providerImpl)
	impl.mu.Lock()
	defer impl.mu.Unlock()
	return impl.lecteursEnAttente
}

// HoldWaitingReaderForTest inscrit une lecture en attente fictive qui ne passe jamais d'elle-même ;
// la fonction rendue la retire du compte.
func HoldWaitingReaderForTest(p Provider) (rendre func()) {
	impl := p.(*providerImpl)
	impl.mu.Lock()
	impl.lecteurEntreEnAttenteLocked()
	impl.mu.Unlock()
	return sync.OnceFunc(func() {
		impl.mu.Lock()
		impl.lecteurQuitteAttenteLocked()
		impl.mu.Unlock()
	})
}

// ReaderTurnTimeoutsForTest rend le compteur shared_provider_reader_turn_timeout_total, process-wide.
func ReaderTurnTimeoutsForTest() int64 {
	initMetrics()
	return readerTurnTimeoutTotal.Value()
}

// WithSwapWaitBudgetCapForTest est WithSwapWaitBudget avec un plafond total d'attente à l'échelle du test.
func WithSwapWaitBudgetCapForTest(ctx context.Context, budget, totalCap time.Duration) context.Context {
	return readbudget.WithTotalCap(ctx, budget, totalCap)
}
