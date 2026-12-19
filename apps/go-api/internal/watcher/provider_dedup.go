package watcher

import (
	"sort"
	"strings"
	"time"
)

// UniquePlayers fusionne les entrées d'un même joueur dans la liste d'un état du suivi.
//
// Le daemon tient une entrée par joueur ET par titre suivi : un joueur suivi sur deux titres sort deux fois de
// [StateProvider.GetStatus], avec le même xuid (la présence par titre, elle, lit cette liste telle quelle). Pour
// l'affichage de l'état du suivi, un joueur n'est listé qu'une fois : l'entrée gardée est la plus active
// (synchronisation, puis surveillance, puis refroidissement, puis repos) ; à activité égale, celle dont le dernier
// événement est le plus récent, puis la première rencontrée. Le joueur est identifié par son xuid, ou par son
// gamertag quand l'entrée n'en porte pas. Le résultat est trié par gamertag (l'ordre d'une table Go est aléatoire),
// puis par xuid. La liste reçue n'est pas modifiée.
func UniquePlayers(players []PlayerPresenceStatus) []PlayerPresenceStatus {
	best := make(map[string]PlayerPresenceStatus, len(players))
	for _, p := range players {
		key := p.XUID
		if key == "" {
			key = "gt:" + strings.ToLower(p.Gamertag)
		}
		cur, seen := best[key]
		if !seen || moreActive(p, cur) {
			best[key] = p
		}
	}
	out := make([]PlayerPresenceStatus, 0, len(best))
	for _, p := range best {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := strings.ToLower(out[i].Gamertag), strings.ToLower(out[j].Gamertag)
		if a != b {
			return a < b
		}
		return out[i].XUID < out[j].XUID
	})
	return out
}

// activityRank ordonne les états de la machine d'états du joueur, du plus actif au moins actif.
func activityRank(state string) int {
	switch state {
	case StateSyncing.String():
		return 3
	case StateWatching.String():
		return 2
	case StateCooling.String():
		return 1
	default:
		return 0
	}
}

// moreActive dit si a est strictement plus active que b : état plus actif, ou à état égal dernier événement plus récent.
func moreActive(a, b PlayerPresenceStatus) bool {
	if ra, rb := activityRank(a.State), activityRank(b.State); ra != rb {
		return ra > rb
	}
	return eventTime(a).After(eventTime(b))
}

// eventTime lit LastEventAt (RFC3339) ; vide ou illisible donne le temps zéro (« aucun événement »).
func eventTime(p PlayerPresenceStatus) time.Time {
	t, err := time.Parse(time.RFC3339, p.LastEventAt)
	if err != nil {
		return time.Time{}
	}
	return t
}
