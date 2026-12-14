package coachadvisor

import "levelup/go-api/internal/analysis"

// lever_signals.go — signaux issus des leviers de la note : la composante de la note LUSR au plus gros gain
// (profil par dimensions, champ `levers`) devient un signal du coach, s'il existe une métrique d'objectif qui
// la commande directement.
//
// Fonction PURE — pas d'I/O.

// LeverRef est un levier de la note : une composante et le gain de note par match qu'elle promet.
type LeverRef struct {
	// Component est la clé de la composante (CompositeWeights).
	Component string
	// Gain est le gain de note attendu, en points par match.
	Gain float64
	// Subs sont les sous-leviers du levier : les mesures du profil qui le servent, dans l'ordre servi (la plus
	// basse position d'abord).
	Subs []MeasureRef
}

// ProfileInput réunit ce que le profil fournit au coach : ses leviers, du plus gros gain au plus petit, puis
// ses mesures « à travailler ».
type ProfileInput struct {
	Levers   []LeverRef
	Measures []MeasureRef
}

// leverMetrics associe une composante de la note à la métrique d'objectif qui la commande directement, par la
// définition de la composante (internal/sync/skill/skill_rating_composite.go) :
//
//   - kills_vs_expected : frags rapportés aux frags attendus ; la métrique du même nom.
//   - deaths_vs_expected : morts rapportées aux morts attendues ; la métrique du même nom.
//   - accuracy_delta : précision du match rapportée à la moyenne glissante du joueur ; la précision.
//   - win_factor : 1 pour une victoire, 0 pour une défaite ; le taux de victoire.
//   - offensive_conversion : frags pondérés par la vie effective rapportés aux dégâts infligés ; la métrique
//     du même nom.
//   - defensive_resistance : dégâts reçus rapportés à la vie effective et aux morts ; la métrique du même nom.
//
// Sans entrée : damage_efficiency (part des dégâts infligés dans les dégâts échangés) et medal_exploit (score
// pondéré des médailles du match) n'ont aucune métrique d'objectif qui les reproduise ; leur levier est laissé
// de côté et le coach passe au suivant.
var leverMetrics = map[string]string{
	analysis.PerfMetricKillsVsExpected:  analysis.PerfMetricKillsVsExpected,
	analysis.PerfMetricDeathsVsExpected: analysis.PerfMetricDeathsVsExpected,
	componentAccuracyDelta:              metricAccuracy,
	componentWinFactor:                  metricWinRate,
	componentOffensiveConversion:        componentOffensiveConversion,
	componentDefensiveResistance:        componentDefensiveResistance,
}

// leverSignalStrength : force d'un signal de levier. Le levier est choisi par la formule de la note, pas par
// un écart à la médiane : la force n'est pas un éloignement mais le plancher de la synthèse (I5), pour que
// la synthèse reste possible quand aucun modèle du catalogue ne convient.
const leverSignalStrength = 0.6

// SignalsFromProfileInput convertit le profil en signaux : d'abord les leviers de la note, dans l'ordre reçu,
// puis les mesures « à travailler ». Un levier porte ses sous-leviers (voir subLeverSignals) ; sans métrique
// directe ni sous-levier mesurable, il est laissé de côté. Une mesure qui
// commande la même composante et la même métrique qu'un levier ne donne pas de second signal.
func SignalsFromProfileInput(in ProfileInput) []Signal {
	out := make([]Signal, 0, len(in.Levers)+len(in.Measures))
	seen := map[string]bool{}
	for _, l := range in.Levers {
		metric, ok := leverMetrics[l.Component]
		subs := subLeverSignals(l)
		if (!ok && len(subs) == 0) || (ok && seen[l.Component+"|"+metric]) {
			continue
		}
		if ok {
			seen[l.Component+"|"+metric] = true
		}
		out = append(out, Signal{
			Kind:          SignalNoteLever,
			Metric:        metric,
			LUSRComponent: l.Component,
			Strength:      leverSignalStrength,
			Subs:          subs,
		})
	}
	for _, s := range SignalsFromProfile(in.Measures) {
		if !seen[s.LUSRComponent+"|"+s.Metric] {
			out = append(out, s)
		}
	}
	return out
}
