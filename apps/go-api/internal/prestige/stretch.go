package prestige

// stretch.go — calcul du stretch ratio (écart cible/baseline).
//
// Formule selon Annexe B du plan conceptuel :
//   - Métriques bornées (ratio/score avec plafond) : stretch normalisé sur le headroom
//   - Métriques compteurs (kills/min, damage/min) : ratio brut

// MetricKind classe les métriques selon leur type pour adapter le calcul.
type MetricKind int

const (
	// MetricCount : compteur sans plafond (kills/min, damage/min...).
	MetricCount MetricKind = iota
	// MetricRatio : ratio borné [0, ceiling] (KDA, accuracy, win_rate).
	MetricRatio
)

// ComputeStretchRatio calcule l'écart relatif entre une cible et une baseline.
//
// Pour MetricCount (compteurs purs) : stretch = target / baseline.
//
// Pour MetricRatio (bornés) : stretch normalisé sur le headroom restant
//
//	stretch = 1 + (target - baseline) / max(ceiling - baseline, epsilon)
//
// La forme MetricRatio donne un stretch interprétable comme "fraction du
// headroom restant que l'objectif vise à conquérir" (ramené à 1+x pour
// rester comparable aux thresholds 1.08/1.25/1.50/1.85).
//
// Une baseline nulle ou négative ne se divise pas : pour un compteur (MetricCount) le ratio n'existe pas
// (retourne 0). Pour une métrique bornée (MetricRatio), la valeur nulle ou négative est une vraie valeur (la
// FDA par match est un écart frags + assistances/3 - morts, négatif pour un joueur qui meurt plus qu'il ne
// fait de frags) : la forme sur le headroom s'applique, et une cible qui ne dépasse pas la baseline retourne 0.
func ComputeStretchRatio(target, baseline, ceiling float64, kind MetricKind) float64 {
	if baseline <= 0 {
		if kind != MetricRatio || target <= baseline {
			return 0
		}
	} else if target <= baseline {
		return target / baseline // < 1, rejeté plus en aval
	}
	switch kind {
	case MetricRatio:
		headroom := ceiling - baseline
		if headroom <= epsilonHeadroom {
			headroom = epsilonHeadroom
		}
		return 1.0 + (target-baseline)/headroom
	default:
		// MetricCount
		return target / baseline
	}
}

const epsilonHeadroom = 0.01

// StretchFor calcule le stretch d'une cible pour une métrique, dans le sens de la métrique : pour une cible
// « au plus » (moins est mieux), l'effort demandé est le rapport baseline / cible (une cible à 80 % de la
// baseline vaut 1,25, comme une cible « au moins » à 125 %). Le plafond et le genre de la métrique viennent de
// ses tables. Une baseline ou une cible nulle rend 0 (rejet implicite).
func StretchFor(metric string, target, baseline float64) float64 {
	if MetricDirection(metric).AtMost() {
		if baseline <= 0 || target <= 0 {
			return 0
		}
		return baseline / target
	}
	return ComputeStretchRatio(target, baseline, MetricCeiling(metric), metricKindFor(metric))
}
