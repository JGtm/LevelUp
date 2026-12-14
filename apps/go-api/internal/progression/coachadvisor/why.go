package coachadvisor

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"

	"levelup/go-api/internal/analysis/gameunits"
	"levelup/go-api/internal/i18n"
)

// why.go — motif d'une proposition : la mesure du profil qui la motive et sa référence, composés par le
// catalogue des messages dans la langue demandée. La mesure est rangée dans ReasonParams à la génération ;
// le texte se compose à la lecture, donc dans la langue de la requête.

// Clés de ReasonParams où la mesure du profil est rangée.
const (
	reasonParamMeasureKey       = "measure_key"
	reasonParamMeasureUnit      = "measure_unit"
	reasonParamMeasureValue     = "measure_value"
	reasonParamMeasureReference = "measure_reference"
	reasonParamMeasurePosition  = "measure_position"
	reasonParamMeasureKind      = "measure_kind"
	// reasonParamLever : la composante de la note qu'une proposition née d'un sous-levier sert.
	reasonParamLever = "lever_key"
)

// setParams range la mesure dans les paramètres de motif d'une proposition.
func (m *MeasureRef) setParams(params map[string]any) {
	if m == nil {
		return
	}
	params[reasonParamMeasureKey] = m.Key
	params[reasonParamMeasureUnit] = m.Unit
	params[reasonParamMeasureValue] = m.Value
	params[reasonParamMeasurePosition] = m.Position
	params[reasonParamMeasureKind] = m.Kind
	if m.Reference != nil {
		params[reasonParamMeasureReference] = *m.Reference
	}
}

// MeasureFromParams relit la mesure rangée dans ReasonParams ; ok est faux pour une proposition sans mesure
// (née d'un signal du coach) ou un JSON illisible.
func MeasureFromParams(reasonParams string) (MeasureRef, bool) {
	var raw struct {
		Key       string   `json:"measure_key"`
		Unit      string   `json:"measure_unit"`
		Value     float64  `json:"measure_value"`
		Reference *float64 `json:"measure_reference"`
		Position  float64  `json:"measure_position"`
		Kind      string   `json:"measure_kind"`
	}
	if err := json.Unmarshal([]byte(reasonParams), &raw); err != nil || raw.Key == "" {
		return MeasureRef{}, false
	}
	return MeasureRef{
		Key: raw.Key, Unit: raw.Unit, Value: raw.Value, Reference: raw.Reference,
		Position: raw.Position, Kind: raw.Kind,
	}, true
}

// leverFromParams relit la composante de la note servie par la proposition ; vide sans sous-levier.
func leverFromParams(reasonParams string) string {
	var raw struct {
		Lever string `json:"lever_key"`
	}
	if err := json.Unmarshal([]byte(reasonParams), &raw); err != nil {
		return ""
	}
	return raw.Lever
}

// MeasureLabel rend le libellé de la mesure dans la langue `l`.
func MeasureLabel(key string, l i18n.Locale) string {
	return i18n.Msg(l, "ascension.measure."+key, nil)
}

// Why compose le motif d'une proposition dans la langue `l`. Une proposition née d'une mesure du profil cite
// la mesure, la valeur du joueur, la référence et la position ; un arc rend sa description ; une proposition
// née d'un signal du coach rend la phrase de ce signal. Vide quand rien ne se dit.
func Why(p Proposal, l i18n.Locale) string {
	if m, ok := MeasureFromParams(p.ReasonParams); ok {
		why := whyMeasure(m, l)
		if lever := leverFromParams(p.ReasonParams); lever != "" {
			why += " " + i18n.Msg(l, "coach.why.serves_lever", i18n.Params{"lever": i18n.Msg(l, "ascension.component."+lever, nil)})
		}
		return why
	}
	if p.Kind == ProposalKindArc {
		if resolved, err := ResolveReasonParams(p.ReasonParams, l); err == nil {
			var params map[string]any
			if json.Unmarshal([]byte(resolved), &params) == nil {
				return stringFromMap(params, ReasonParamDescription)
			}
		}
		return ""
	}
	switch p.SourceSignal {
	case SignalNoteLever, SignalLOWESSSoftNegative, SignalCombatPatternActive, SignalCombatPatternDiscreet,
		SignalCombatPatternFragile, SignalRecordApproach, SignalMilestoneApproach:
		return i18n.Msg(l, "coach.why.signal."+string(p.SourceSignal), nil)
	}
	return ""
}

func whyMeasure(m MeasureRef, l i18n.Locale) string {
	name := MeasureKindLevel
	if m.Kind == MeasureKindTrend {
		name = MeasureKindTrend
	}
	params := i18n.Params{
		"measure":  MeasureLabel(m.Key, l),
		"value":    formatMeasureValue(m.Unit, m.Value, l),
		"position": strconv.Itoa(int(math.Round(m.Position))),
	}
	if m.Reference == nil {
		name += "_no_reference"
	} else {
		params["reference"] = formatMeasureValue(m.Unit, *m.Reference, l)
	}
	return i18n.Msg(l, "coach.why.measure."+name, params)
}

// formatMeasureValue écrit une valeur selon son unité : une fraction en pourcentage entier, un compte ou un rapport avec une
// décimale, le reste arrondi à l'entier ; le séparateur décimal est celui de la langue.
func formatMeasureValue(unit string, v float64, l i18n.Locale) string {
	decimals := 0
	if unit == "game_units" {
		v, unit = gameunits.UnitsToMeters(v), "meters"
	}
	switch unit {
	case "fraction":
		v *= 100
	case "count", "ratio":
		decimals = 1
	}
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	s = strings.Replace(s, ".", i18n.Msg(l, "coach.why.decimal_sep", nil), 1)
	switch unit {
	case "fraction", "count", "ratio", "seconds", "meters", "damage":
		return i18n.Msg(l, "coach.why.value."+unit, i18n.Params{"v": s})
	}
	return s
}

// ObjectiveMeasure rend la mesure à montrer sous « Mesure et portée » quand la proposition naît d'un
// sous-levier dont l'objectif n'est pas la mesure elle-même : la métrique de l'objectif proposé (clé et nom dans
// la langue `l`), pas la mesure du profil, dont la portée (« atteinte H fois sur N ») ne parle pas. ok est faux
// pour toute autre proposition : la mesure du profil se montre alors telle quelle.
func ObjectiveMeasure(p Proposal, l i18n.Locale) (key, label string, ok bool) {
	m, found := MeasureFromParams(p.ReasonParams)
	if !found || leverFromParams(p.ReasonParams) == "" || p.SourceMetric == "" || p.SourceMetric == m.Key {
		return "", "", false
	}
	label = humanMetric(l, p.SourceMetric)
	if label == p.SourceMetric {
		return "", "", false
	}
	return p.SourceMetric, label, true
}
