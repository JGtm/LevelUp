package sync

import "levelup/go-api/internal/domain"

// truncateByHistoryLimit rend les entrées d'une page de la liste de l'API (à la position `start`) qui
// précèdent la première que la limite d'historique exclut, et vrai quand elle en a exclu une. La liste va du
// plus récent au plus ancien : tout ce qui suit l'entrée exclue l'est aussi.
func truncateByHistoryLimit(limit domain.HistoryLimit, entries []MatchHistoryEntry, start int) ([]MatchHistoryEntry, bool) {
	for i, e := range entries {
		if limit.Excludes(start+i, e.StartTime) {
			return entries[:i], true
		}
	}
	return entries, false
}
