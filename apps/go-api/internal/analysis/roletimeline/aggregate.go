package roletimeline

// aggregate.go : les sommes servies sur plusieurs matchs (Sessions, Séries temporelles, Escouade).
// Les durées s'additionnent ; un match non mesuré (absent de la lecture) n'entre ni au numérateur ni
// au dénominateur d'une part. Un ensemble sans match mesuré ne rend rien, jamais un zéro.

import (
	"sort"
	"time"

	"levelup/go-api/internal/domain"
)

// Sum additionne le temps par rôle de `xuid` sur les matchs `matchIDs` mesurés où il est classé
// (`byMatch` : la lecture de port.RoleTimelineRepository.LoadRoleTime). Un identifiant répété compte
// une fois. Faux : aucun match mesuré pour ce joueur.
func Sum(byMatch map[string]map[string]PlayerTime, matchIDs []string, xuid string) (domain.RoleTime, bool) {
	var out domain.RoleTime
	seen := make(map[string]bool, len(matchIDs))
	for _, id := range matchIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		p, ok := byMatch[id][xuid]
		if !ok {
			continue
		}
		addPlayerTime(&out, p)
	}
	return out, out.Matches > 0
}

// addPlayerTime ajoute le temps d'un match mesuré au total.
func addPlayerTime(out *domain.RoleTime, p PlayerTime) {
	out.MVPMS += p.MVPMS
	out.LVPMS += p.LVPMS
	out.RankedMS += p.RankedMS
	out.Matches++
}

// SessionMatch est un match vu par la série par session : son identifiant, son début et sa session.
type SessionMatch struct {
	ID, Session string
	Start       time.Time
}

// TimePoint est le temps dans chaque rôle d'un regroupement de matchs mesurés (une session, une
// semaine, un mois), daté par son début.
type TimePoint struct {
	Label string
	Start time.Time
	Time  domain.RoleTime
}

// BySession regroupe les matchs par session et rend, par session, le temps de `xuid` dans chaque
// rôle sur les matchs mesurés, de la plus ancienne à la plus récente. Une session est datée par son
// premier match mesuré ; une session sans match mesuré est absente.
func BySession(matches []SessionMatch, byMatch map[string]map[string]PlayerTime, xuid string) []TimePoint {
	bySession := map[string]*TimePoint{}
	for _, m := range matches {
		p, ok := byMatch[m.ID][xuid]
		if !ok {
			continue
		}
		cur := bySession[m.Session]
		if cur == nil {
			cur = &TimePoint{Label: m.Session, Start: m.Start}
			bySession[m.Session] = cur
		}
		if m.Start.Before(cur.Start) {
			cur.Start = m.Start
		}
		addPlayerTime(&cur.Time, p)
	}
	return orderedPoints(bySession)
}

// Rollup regroupe des points par la période que `bucket` donne à leur début (sa clé, qui devient le
// libellé, et son premier instant), du plus ancien au plus récent. Les durées s'additionnent.
func Rollup(points []TimePoint, bucket func(time.Time) (string, time.Time)) []TimePoint {
	byKey := map[string]*TimePoint{}
	for _, p := range points {
		key, start := bucket(p.Start)
		cur := byKey[key]
		if cur == nil {
			cur = &TimePoint{Label: key, Start: start}
			byKey[key] = cur
		}
		cur.Time.MVPMS += p.Time.MVPMS
		cur.Time.LVPMS += p.Time.LVPMS
		cur.Time.RankedMS += p.Time.RankedMS
		cur.Time.Matches += p.Time.Matches
	}
	return orderedPoints(byKey)
}

// orderedPoints rend les points par début croissant, à égalité par libellé.
func orderedPoints(byKey map[string]*TimePoint) []TimePoint {
	out := make([]TimePoint, 0, len(byKey))
	for _, p := range byKey {
		out = append(out, *p)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].Start.Equal(out[j].Start) {
			return out[i].Start.Before(out[j].Start)
		}
		return out[i].Label < out[j].Label
	})
	return out
}

// Member est un membre de l'escouade : son identifiant et son nom affiché.
type Member struct {
	XUID, Gamertag string
}

// ByMember rend le temps de chaque membre dans chaque rôle sur les matchs `matchIDs` mesurés, dans
// l'ordre de `members`. Un membre sans match mesuré est absent.
func ByMember(byMatch map[string]map[string]PlayerTime, matchIDs []string, members []Member) []domain.SquadMemberRoleTime {
	var out []domain.SquadMemberRoleTime
	for _, m := range members {
		total, ok := Sum(byMatch, matchIDs, m.XUID)
		if !ok {
			continue
		}
		out = append(out, domain.SquadMemberRoleTime{XUID: m.XUID, Gamertag: m.Gamertag, RoleTime: total})
	}
	return out
}
