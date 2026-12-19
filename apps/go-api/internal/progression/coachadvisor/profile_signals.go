package coachadvisor

import (
	"sort"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/analysis/playerdims"
)

// profile_signals.go — signaux issus du profil par dimensions : chaque mesure « à travailler » du profil
// (champ `to_improve`) devient un signal du coach. Le choix de la proposition ne dépend plus des axes de
// l'ancien radar : le modèle se trouve par la composante de note ou la métrique que la mesure commande, la
// dimension du profil sert de portée de supersession.
//
// Fonction PURE — pas d'I/O.

// Genres d'une mesure « à travailler » (AscensionHighlight.Kind).
const (
	MeasureKindLevel = "level"
	MeasureKindTrend = "trend"
)

// MeasureRef décrit une mesure « à travailler » du profil : de quoi choisir une proposition et composer son
// motif (la mesure, la valeur du joueur, celle des autres, sa position).
type MeasureRef struct {
	Key       string
	Dimension string
	Unit      string
	Value     float64
	// Reference est la valeur moyenne des autres joueurs des mêmes matchs ; nil si elle n'est pas connue.
	Reference *float64
	// Position est le rang en pourcentage du joueur (50 = médiane).
	Position float64
	// Kind vaut MeasureKindLevel ou MeasureKindTrend.
	Kind string
}

// measureTarget dit où se mesure une proposition qui fait progresser une mesure : la composante de note
// (appariement au catalogue) et la métrique de la grammaire de synthèse. Une métrique vide se remplace par la
// clé de la mesure (aucune synthèse possible, le catalogue seul répond).
type measureTarget struct{ component, metric string }

// measureTargets liste les mesures du profil pour lesquelles le coach sait proposer un objectif. Une mesure
// absente de la table n'a pas d'objectif mesurable : elle reste au profil, sans proposition. Les mesures où
// « moins est mieux » (distance au coéquipier, dégâts par frag) ont leur modèle « au plus » ; la part de morts
// isolées n'en a pas, sa valeur se calcule en Go (analyse de coordination) et pas par une expression SQL que
// le fournisseur de mesures sache compter.
var measureTargets = map[string]measureTarget{
	playerdims.MeasureAccuracy:            {componentAccuracyDelta, metricAccuracy},
	playerdims.MeasureWeaponAccuracy:      {componentAccuracyDelta, metricAccuracy},
	playerdims.MeasureDamagePerKill:       {"", playerdims.MeasureDamagePerKill},
	playerdims.MeasurePerfectKills:        {analysis.PerfMetricKillsVsExpected, analysis.PerfMetricKillsVsExpected},
	playerdims.MeasureLifeDuration:        {analysis.PerfMetricDeathsVsExpected, analysis.PerfMetricDeathsVsExpected},
	playerdims.MeasureDamageTakenPerDeath: {componentDefensiveResistance, ""},
	playerdims.MeasureShieldRecharges:     {analysis.PerfMetricDeathsVsExpected, analysis.PerfMetricDeathsVsExpected},
	playerdims.MeasureIsolatedDeathShare:  {analysis.PerfMetricDeathsVsExpected, analysis.PerfMetricDeathsVsExpected},
	playerdims.MeasureFirstBloodBalance:   {analysis.PerfMetricKillsVsExpected, analysis.PerfMetricKillsVsExpected},
	playerdims.MeasureShieldlessKills:     {analysis.PerfMetricKillsVsExpected, analysis.PerfMetricKillsVsExpected},
	playerdims.MeasureRevengeKills:        {analysis.PerfMetricKillsVsExpected, analysis.PerfMetricKillsVsExpected},
	playerdims.MeasureAssists:             {metricAssistsPerKill, metricAssistsPerKill},
	playerdims.MeasurePreparedKillShare:   {metricAssistsPerKill, metricAssistsPerKill},
	playerdims.MeasureObjectiveTakeShare:  {componentWinFactor, metricWinRate},
	playerdims.MeasureObjectiveDefShare:   {componentWinFactor, metricWinRate},
	playerdims.MeasureObjectiveHoldShare:  {componentWinFactor, metricWinRate},
	playerdims.MeasureObjectiveKills:      {componentWinFactor, metricWinRate},
	// Mesures du film : aucune composante de note ne les commande, le modèle se trouve par la métrique
	// (la même que la mesure) et par la dimension du profil.
	playerdims.MeasureMVPShare:            {"", playerdims.MeasureMVPShare},
	playerdims.MeasureFlagGrabsNet:        {"", playerdims.MeasureFlagGrabsNet},
	playerdims.MeasurePowerWeaponsTaken:   {"", playerdims.MeasurePowerWeaponsTaken},
	playerdims.MeasurePowerKillsPerPickup: {"", playerdims.MeasurePowerKillsPerPickup},
	playerdims.MeasureBonusTaken:          {"", playerdims.MeasureBonusTaken},
	playerdims.MeasureBonusKills:          {"", playerdims.MeasureBonusKills},
	playerdims.MeasureEquipmentUsedShare:  {"", playerdims.MeasureEquipmentUsedShare},
	playerdims.MeasureNearTeammateTime:    {"", playerdims.MeasureNearTeammateTime},
	playerdims.MeasureTeammateDistance:    {"", playerdims.MeasureTeammateDistance},
}

// ProfileMeasureSupported dit si une proposition peut naître de la mesure `key` du profil.
func ProfileMeasureSupported(key string) bool {
	_, ok := measureTargets[key]
	return ok
}

// profileStrength : éloignement de la position médiane, de 0 (médiane) à 1 (dernier rang).
func profileStrength(position float64) float64 {
	return clamp01((playerdims.MedianPosition - position) / playerdims.MedianPosition)
}

// SignalsFromProfile convertit les mesures « à travailler » en signaux, du plus fort au plus faible. Une mesure
// sans objectif mesurable est laissée de côté ; deux mesures qui commandent la même composante et la même
// métrique ne donnent qu'un signal (le plus fort), pour ne pas proposer deux fois le même objectif.
func SignalsFromProfile(measures []MeasureRef) []Signal {
	out := make([]Signal, 0, len(measures))
	for _, m := range measures {
		tgt, ok := measureTargets[m.Key]
		if !ok {
			continue
		}
		metric := tgt.metric
		if metric == "" {
			metric = m.Key
		}
		ref := m
		out = append(out, Signal{
			Kind:          SignalProfileToImprove,
			Metric:        metric,
			LUSRComponent: tgt.component,
			RadarAxis:     m.Dimension,
			Strength:      profileStrength(m.Position),
			Measure:       &ref,
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Strength > out[j].Strength })
	seen := map[string]bool{}
	kept := out[:0]
	for _, s := range out {
		k := s.LUSRComponent + "|" + s.Metric
		if seen[k] {
			continue
		}
		seen[k] = true
		kept = append(kept, s)
	}
	return kept
}

// Clés de métrique et de composante partagées par la table des cibles et la grammaire des signaux.
const (
	metricAssistsPerKill   = "assists_per_kill"
	metricWinRate          = "win_rate"
	metricAccuracy         = "accuracy"
	componentWinFactor     = "win_factor"
	componentAccuracyDelta = "accuracy_delta"
	// Composantes de la note qui sont aussi des métriques d'objectif du même nom.
	componentOffensiveConversion = "offensive_conversion"
	componentDefensiveResistance = "defensive_resistance"
)
