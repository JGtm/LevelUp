package roletimeline

// aggregate.go : les sommes servies sur plusieurs matchs (Sessions, Séries temporelles, Escouade).
// Les durées s'additionnent ; un match non mesuré (absent de la lecture) n'entre ni au numérateur ni
// au dénominateur d'une part. Un ensemble sans match mesuré ne rend rien, jamais un zéro.

import (
	"sort"
	"time"

	"levelup/go-api/internal/analysis"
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

// PeriodMatch est un match du périmètre vu par la série par période : son identifiant et son début.
type PeriodMatch struct {
	ID    string
	Start time.Time
}

// ByPeriod regroupe les matchs par période ([analysis.PeriodOf] pour `totalDays`, la granularité des
// issues par période de la même page) et rend, par période, le temps de `xuid` dans chaque rôle sur
// les matchs mesurés. Une période sans match mesuré est absente ; nil quand aucune ne l'est.
func ByPeriod(matches []PeriodMatch, byMatch map[string]map[string]PlayerTime, xuid string, totalDays int) *domain.RolesOverTime {
	type periode struct {
		start time.Time
		point domain.RolePeriodPoint
	}
	byKey := map[string]*periode{}
	granularity := ""
	for _, m := range matches {
		p, ok := byMatch[m.ID][xuid]
		if !ok {
			continue
		}
		b := analysis.PeriodOf(m.Start, totalDays)
		granularity = b.Granularity
		cur := byKey[b.Key]
		if cur == nil {
			cur = &periode{start: b.Start, point: domain.RolePeriodPoint{PeriodLabel: b.Label}}
			byKey[b.Key] = cur
		}
		addPlayerTime(&cur.point.RoleTime, p)
	}
	if len(byKey) == 0 {
		return nil
	}
	ordered := make([]*periode, 0, len(byKey))
	for _, p := range byKey {
		ordered = append(ordered, p)
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].start.Before(ordered[j].start) })
	points := make([]domain.RolePeriodPoint, 0, len(ordered))
	for _, p := range ordered {
		points = append(points, p.point)
	}
	return &domain.RolesOverTime{Granularity: granularity, Points: points}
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
