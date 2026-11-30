// Package scheduler — auto_sync_inflight.go : les joueurs du cycle d'auto-sync en cours.
//
// Le SyncGate ne suit les cycles de l'auto-sync que si le coordinateur du watcher y est branché ; sans
// watcher (bureau, `watcher_presence_enabled` faux) c'est un NopSyncGate qui ne voit rien. Ce suivi propre
// à l'ordonnanceur ne dépend pas du gate : un joueur est « en vol » de l'ouverture du cycle, dès que la liste
// de ses joueurs est connue, à sa fin, y compris les joueurs que le cycle n'a pas encore atteints.
package scheduler

import (
	"strings"

	"levelup/go-api/internal/domain"
	titlePkg "levelup/go-api/internal/domain/title"
)

// cycleKey est la clé d'un couple (titre, joueur) : titre vide ou par défaut identiques, gamertag insensible
// à la casse et aux espaces de bord.
func cycleKey(titleSlug, gamertag string) string {
	if titleSlug == "" {
		titleSlug = titlePkg.DefaultSlug
	}
	return titleSlug + "\x00" + strings.ToLower(strings.TrimSpace(gamertag))
}

// markCyclePlayers déclare les joueurs du cycle en vol et rend la fonction qui les retire ; elle se diffère
// au début du cycle. Un seul cycle tourne à la fois (cycleRunning) : l'ensemble est remplacé en entier.
func (s *AutoSyncScheduler) markCyclePlayers(players []domain.PlayerSummary) (end func()) {
	set := make(map[string]struct{}, len(players))
	for _, p := range players {
		set[cycleKey(p.TitleSlug, p.Gamertag)] = struct{}{}
	}
	s.cycleMembersMu.Lock()
	s.cycleMembers = set
	s.cycleMembersMu.Unlock()
	return func() {
		s.cycleMembersMu.Lock()
		s.cycleMembers = nil
		s.cycleMembersMu.Unlock()
	}
}

// CycleEnVol dit si le cycle d'auto-sync en cours (tick, rattrapage ou « Synchroniser maintenant ») porte ce
// joueur : lecture seule, vraie du chargement de la liste des joueurs du cycle jusqu'à sa fin, que le watcher
// soit actif ou non. Un cycle qui n'a pas encore ouvert sa liste ne se voit pas.
func (s *AutoSyncScheduler) CycleEnVol(titleSlug, gamertag string) bool {
	s.cycleMembersMu.Lock()
	defer s.cycleMembersMu.Unlock()
	_, ok := s.cycleMembers[cycleKey(titleSlug, gamertag)]
	return ok
}
