// Package inflight : la définition unique de « une synchronisation du joueur est en vol ».
package inflight

import syncpkg "levelup/go-api/internal/sync"

// Cycles : les cycles d'auto-sync en cours (`*scheduler.AutoSyncScheduler`), en lecture seule.
type Cycles interface {
	CycleEnVol(titleSlug, gamertag string) bool
}

// SyncInFlight dit si une synchronisation du joueur est en vol sur ce titre. C'est LA composition des deux
// suivis : le gate (cycles du watcher et du HTTP ; un NopSyncGate qui ne voit rien sans suivi de présence) et
// les cycles de l'auto-sync (leur propre suivi, indépendant du gate). gate ou cycles nil : ce suivi ne voit rien.
func SyncInFlight(gate syncpkg.SyncGate, cycles Cycles, titleSlug, gamertag string) bool {
	if gate != nil && gate.IsInFlightT(titleSlug, gamertag) {
		return true
	}
	return cycles != nil && cycles.CycleEnVol(titleSlug, gamertag)
}
