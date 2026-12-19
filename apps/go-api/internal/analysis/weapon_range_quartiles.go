package analysis

import "sort"

// WeaponDistanceQuartiles est la distribution des distances des frags d'un joueur avec une arme : effectif,
// premier quartile, médiane, troisième quartile, dans l'unité de MeasuredKill.DistanceM.
type WeaponDistanceQuartiles struct {
	WeaponKey        string
	Kills            int
	P25, Median, P75 float64
}

// WeaponKillQuartiles regroupe les frags mesurés du côté tueur par arme et rend, pour les `limit` armes qui
// ont le plus de frags, leurs quartiles de distance. Une arme sous `minKills` frags n'est pas rendue. Ordre :
// effectif décroissant, puis clé d'arme. Les percentiles sont ceux de WeaponRangeAggregate (interpolation
// linéaire). PUR : l'entrée n'est ni triée ni mutée.
func WeaponKillQuartiles(kills []MeasuredKill, minKills, limit int) []WeaponDistanceQuartiles {
	byWeapon := map[string][]float64{}
	for _, k := range kills {
		if k.Side == SideKiller && k.WeaponKey != "" {
			byWeapon[k.WeaponKey] = append(byWeapon[k.WeaponKey], k.DistanceM)
		}
	}
	out := make([]WeaponDistanceQuartiles, 0, len(byWeapon))
	for key, dist := range byWeapon {
		if len(dist) < minKills {
			continue
		}
		sort.Float64s(dist)
		out = append(out, WeaponDistanceQuartiles{
			WeaponKey: key, Kills: len(dist),
			P25: percentileLinear(dist, 25), Median: percentileLinear(dist, 50), P75: percentileLinear(dist, 75),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Kills != out[j].Kills {
			return out[i].Kills > out[j].Kills
		}
		return out[i].WeaponKey < out[j].WeaponKey
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}
