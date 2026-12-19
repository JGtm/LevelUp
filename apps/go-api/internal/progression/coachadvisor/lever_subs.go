package coachadvisor

// lever_subs.go — les sous-leviers d'un levier de la note : les mesures du profil qui le servent. Chacune suit le
// chemin d'une mesure « à travailler » (measureTargets) ; le coach les essaie avant le levier lui-même.
//
// Fonction PURE — pas d'I/O.

// subLeverSignals convertit les sous-leviers d'un levier en signaux, dans l'ordre reçu (l'ordre servi par le
// profil, qu'on ne retrie pas). Une mesure sans objectif mesurable (measureTargets) est laissée de côté. La
// force est celle du levier : le sous-levier est choisi par la formule de la note, pas par un éloignement de la
// médiane, et doit pouvoir être synthétisé comme le levier (I5).
func subLeverSignals(l LeverRef) []Signal {
	out := make([]Signal, 0, len(l.Subs))
	for _, m := range l.Subs {
		tgt, ok := measureTargets[m.Key]
		if !ok {
			continue
		}
		tgt = leverTarget(l.Component, m.Key, tgt)
		metric := tgt.metric
		if metric == "" {
			metric = m.Key
		}
		ref := m
		out = append(out, Signal{
			Kind:          SignalNoteLever,
			Metric:        metric,
			LUSRComponent: tgt.component,
			RadarAxis:     m.Dimension,
			Strength:      max(leverSignalStrength, profileStrength(m.Position)),
			Measure:       &ref,
			Lever:         l.Component,
		})
	}
	return out
}

// leverTarget rend où se mesure la proposition d'un sous-levier. Une mesure dont l'objectif est elle-même
// (dégâts par frag) garde sa cible. Une mesure qui ne se mesure que par la métrique d'une AUTRE composante (les
// frags parfaits par les frags rapportés aux attendus, alors que le levier est la conversion offensive) prend
// la métrique du levier servi (leverMetrics), pour que le titre, le motif et la portée parlent de l'objectif
// réellement proposé. Un levier sans métrique directe laisse la cible de la mesure.
func leverTarget(lever, measureKey string, tgt measureTarget) measureTarget {
	if tgt.metric == measureKey {
		return tgt
	}
	if metric, ok := leverMetrics[lever]; ok {
		return measureTarget{component: lever, metric: metric}
	}
	return tgt
}
