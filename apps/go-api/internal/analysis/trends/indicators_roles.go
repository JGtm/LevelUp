package trends

import "levelup/go-api/internal/domain"

// RoleSample porte le temps d'un match MESURÉ passé MVP, LVP et classé (rôles MVP et LVP dans le
// temps), en millisecondes. Un match non mesuré n'a pas d'échantillon.
type RoleSample struct {
	MVPMS, LVPMS, RankedMS int64
}

// AttachRoles pose les échantillons de rôle sur les matchs, par identifiant.
func AttachRoles(matches []Match, roles map[string]RoleSample) {
	for i := range matches {
		if r, ok := roles[matches[i].ID]; ok {
			r := r
			matches[i].Roles = &r
		}
	}
}

// roleIndicators : part du temps de jeu passée MVP (plus haut = mieux) et LVP (plus bas = mieux).
func roleIndicators() []indicator {
	res := domain.TrendsGroupResults
	ratio := domain.TrendsUnitRatio
	return []indicator{
		{key: domain.TrendsKeyRoleMVPShare, group: res, unit: ratio, decimals: decimalsRatio, better: betterHigh, inMatrix: true,
			eval: roleShare(func(r *RoleSample) int64 { return r.MVPMS })},
		{key: domain.TrendsKeyRoleLVPShare, group: res, unit: ratio, decimals: decimalsRatio, better: betterLow, inMatrix: true,
			eval: roleShare(func(r *RoleSample) int64 { return r.LVPMS })},
	}
}

// roleShare : somme des durées du rôle / somme des durées classées, sur les matchs mesurés (une part
// du temps de jeu, pas une moyenne de parts par match). Absent quand aucun match mesuré n'a de temps
// classé.
func roleShare(get func(*RoleSample) int64) evalFunc {
	return func(ms []Match) (float64, bool) {
		var role, ranked int64
		for i := range ms {
			r := ms[i].Roles
			if r == nil || r.RankedMS <= 0 {
				continue
			}
			role += get(r)
			ranked += r.RankedMS
		}
		if ranked == 0 {
			return 0, false
		}
		return float64(role) / float64(ranked), true
	}
}
