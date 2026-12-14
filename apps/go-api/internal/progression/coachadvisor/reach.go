package coachadvisor

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/prestige"
)

// reach.go — preuve d'atteignabilité d'une proposition.
//
// Contrat : une proposition n'est émise que si sa cible a déjà été atteinte par le joueur entre
// ReachMinHits et ReachMaxHits fois sur ses ReachUnits dernières unités (bornes et preuve :
// prestige/reach.go, partagées avec le coach d'escouade).
//
//   - Unité = un match quand le modèle évalue une moyenne sur une fenêtre de matchs ou de
//     sessions (seuil, fenêtre `last_n_matches` ou `session`) : un coup au but est un match dont
//     la valeur atteint la cible.
//   - Unité = une tranche de durée égale dans les autres cas (cumul, fenêtre en jours, échéance) :
//     la tranche dure la fenêtre en jours du modèle, 7 jours à défaut ; un coup au but est une
//     tranche dont la valeur (cumul pour un modèle cumulatif, moyenne sinon) atteint la cible.
//   - Une unité sans match compte pour un échec : « sur 20 » reste 20 pour un joueur récent.
//   - La cible comparée est celle que l'acceptation crée (cible héroïque du modèle).
//
// La preuve (coups au but, sur) est rangée avec la proposition et servie telle quelle.
const (
	ReachUnits   = prestige.ReachUnits
	ReachMinHits = prestige.ReachMinHits
	ReachMaxHits = prestige.ReachMaxHits

	// defaultReachSliceDays : durée d'une tranche quand le modèle n'en porte pas.
	defaultReachSliceDays = 7

	// Clés de ReasonParams où la preuve est rangée.
	reasonParamReachHits = "reach_hits"
	reasonParamReachOf   = "reach_of"
	// reasonParamTarget : cible absolue d'une proposition synthétisée.
	reasonParamTarget = "target"
)

// Reach est la preuve d'atteignabilité (type partagé : prestige.Reach).
type Reach = prestige.Reach

// ReachSource lit, pour le joueur du service, les valeurs passées d'une métrique. Implémenté par
// le fournisseur de baseline de platform/duckdb/prestige.
type ReachSource interface {
	// RecentMatches : les `window` derniers matchs mesurés, le plus récent d'abord.
	RecentMatches(ctx context.Context, titleSlug, metric string, window int) ([]prestige.MatchData, error)
	// SliceValues : `slices` tranches de `sliceDays` jours finissant à now, la plus récente
	// d'abord ; cumul (somme) ou moyenne selon `cumulative`.
	SliceValues(ctx context.Context, titleSlug, metric string, cumulative bool, sliceDays, slices int, now time.Time) ([]float64, error)
}

// reachValues lit les valeurs du joueur sur les ReachUnits dernières unités du modèle (match ou tranche).
func (s *service) reachValues(ctx context.Context, titleSlug string, tmpl prestige.Template, now time.Time) ([]float64, error) {
	var values []float64
	if reachByMatch(tmpl) {
		matches, err := s.deps.Reach.RecentMatches(ctx, titleSlug, tmpl.Metric, ReachUnits)
		if err != nil {
			return nil, fmt.Errorf("recent matches: %w", err)
		}
		values = make([]float64, len(matches))
		for i, m := range matches {
			values[i] = m.MetricValue
		}
	} else {
		var err error
		values, err = s.deps.Reach.SliceValues(ctx, titleSlug, tmpl.Metric,
			tmpl.EvalType == prestige.EvalCumulative, reachSliceDays(tmpl), ReachUnits, now)
		if err != nil {
			return nil, fmt.Errorf("slice values: %w", err)
		}
	}
	return values, nil
}

// measureReach compte les coups au but de la cible du modèle sur les ReachUnits dernières unités.
func (s *service) measureReach(ctx context.Context, titleSlug string, tmpl prestige.Template, now time.Time) (Reach, error) {
	values, err := s.reachValues(ctx, titleSlug, tmpl, now)
	if err != nil {
		return Reach{}, err
	}
	hits := 0
	dir := prestige.MetricDirection(tmpl.Metric)
	for _, v := range values {
		if dir.Reached(v, tmpl.HeroicTarget) {
			hits++
		}
	}
	return Reach{Hits: hits, Of: ReachUnits}, nil
}

// absoluteTargets convertit les ratios d'étirement d'un modèle fabriqué par le coach en valeurs dans
// l'unité de la métrique : la moyenne du joueur sur ses unités mesurées (valeurs strictement positives)
// multipliée par chaque ratio. Une moyenne nulle ou une lecture vide rend faux : sans point de départ, pas de
// cible. Chaque cible est bornée à l'échelle de la métrique (maximum pour « au moins », minimum pour « au plus »). La preuve d'atteignabilité et l'objectif créé portent cette même valeur.
func (s *service) absoluteTargets(ctx context.Context, titleSlug string, tmpl prestige.Template, now time.Time) (prestige.Template, bool) {
	values, err := s.reachValues(ctx, titleSlug, tmpl, now)
	if err != nil {
		slog.WarnContext(ctx, "coach_advisor: synthesized target baseline failed, proposal skipped",
			"err", err, "template_id", tmpl.ID, "metric", tmpl.Metric)
		return prestige.Template{}, false
	}
	var sum float64
	n := 0
	for _, v := range values {
		if v > 0 {
			sum += v
			n++
		}
	}
	if n == 0 {
		slog.DebugContext(ctx, "coach_advisor: no baseline for synthesized target, proposal skipped",
			"template_id", tmpl.ID, "metric", tmpl.Metric)
		return prestige.Template{}, false
	}
	mean := sum / float64(n)
	abs := tmpl
	abs.NormalTarget = capToScale(abs.NormalTarget*mean, tmpl.Metric)
	abs.HeroicTarget = capToScale(abs.HeroicTarget*mean, tmpl.Metric)
	abs.LegendaryTarget = capToScale(abs.LegendaryTarget*mean, tmpl.Metric)
	abs.MythicTarget = capToScale(abs.MythicTarget*mean, tmpl.Metric)
	// Une cible bornée qui n'est plus plus dure que la moyenne n'est plus un effort : pas de proposition.
	if !prestige.MetricDirection(tmpl.Metric).Harder(abs.HeroicTarget, mean) {
		slog.DebugContext(ctx, "coach_advisor: synthesized target capped at scale limit is no effort, proposal skipped",
			"template_id", tmpl.ID, "metric", tmpl.Metric, "mean", mean, "target", abs.HeroicTarget)
		return prestige.Template{}, false
	}
	return abs, true
}

// capToScale borne une cible fabriquée à l'échelle de sa métrique : au maximum (prestige.MetricCeiling) pour une
// cible « au moins », au minimum (prestige.MetricFloor) pour une cible « au plus ». Une métrique sans borne
// n'est pas bornée.
func capToScale(target float64, metric string) float64 {
	if prestige.MetricDirection(metric).AtMost() {
		if floor := prestige.MetricFloor(metric); floor > 0 && target < floor {
			return floor
		}
		return target
	}
	if ceiling := prestige.MetricCeiling(metric); ceiling > 0 && target > ceiling {
		return ceiling
	}
	return target
}

// reachByMatch : l'unité est le match (moyenne sur une fenêtre de matchs ou de sessions).
func reachByMatch(tmpl prestige.Template) bool {
	return tmpl.EvalType == prestige.EvalThreshold &&
		(tmpl.WindowType == prestige.WindowLastNMatches || tmpl.WindowType == prestige.WindowSession)
}

// reachSliceDays : durée d'une tranche, la fenêtre en jours du modèle ou 7 jours.
func reachSliceDays(tmpl prestige.Template) int {
	if tmpl.WindowType == prestige.WindowRollingDays {
		if n, err := strconv.Atoi(tmpl.WindowValue); err == nil && n > 0 {
			return n
		}
	}
	return defaultReachSliceDays
}

// reachable mesure la preuve du modèle et dit si la proposition peut être émise. Une mesure
// impossible n'émet rien : sans preuve, pas de proposition.
func (s *service) reachable(ctx context.Context, in GenerateInput, tmpl prestige.Template) (Reach, bool) {
	titleSlug, now := in.TitleSlug, in.Now
	r, err := s.measureReach(ctx, titleSlug, tmpl, now)
	if err != nil {
		slog.WarnContext(ctx, "coach_advisor: reach measure failed, proposal skipped",
			"err", err, "template_id", tmpl.ID, "metric", tmpl.Metric)
		return Reach{}, false
	}
	s.recordReach(ctx, in, tmpl.ID, r)
	if !r.Acceptable() {
		slog.DebugContext(ctx, "coach_advisor: target out of reach bounds, proposal skipped",
			"template_id", tmpl.ID, "metric", tmpl.Metric, "hits", r.Hits, "of", r.Of)
		return r, false
	}
	return r, true
}

// weakestReach : la preuve la plus faible (le moins de coups au but) d'une suite d'étapes.
func weakestReach(rs []Reach) Reach {
	if len(rs) == 0 {
		return Reach{}
	}
	w := rs[0]
	for _, r := range rs[1:] {
		if r.Hits < w.Hits {
			w = r
		}
	}
	return w
}

// setParams range la preuve dans les paramètres de motif d'une proposition.
func setReachParams(r Reach, params map[string]any) {
	params[reasonParamReachHits] = r.Hits
	params[reasonParamReachOf] = r.Of
}

// ReachFromParams relit la preuve rangée dans ReasonParams. ok est faux pour une proposition
// sans preuve (écrite avant son introduction) ou un JSON illisible.
func ReachFromParams(reasonParams string) (Reach, bool) {
	var raw struct {
		Hits *int `json:"reach_hits"`
		Of   *int `json:"reach_of"`
	}
	if err := json.Unmarshal([]byte(reasonParams), &raw); err != nil || raw.Hits == nil || raw.Of == nil {
		return Reach{}, false
	}
	return Reach{Hits: *raw.Hits, Of: *raw.Of}, true
}

// targetFromParams relit la cible absolue rangée dans ReasonParams ; 0 pour une proposition du catalogue ou
// un JSON illisible (la cible du modèle s'applique alors).
func targetFromParams(reasonParams string) float64 {
	var raw struct {
		Target float64 `json:"target"`
	}
	if err := json.Unmarshal([]byte(reasonParams), &raw); err != nil {
		return 0
	}
	return raw.Target
}

// recordReach range le jugement du filtre d'atteignabilité d'une candidate dans la télémétrie Prestige du
// joueur (INSERT seul) : retenue, trop facile (cible déjà atteinte plus de ReachMaxHits fois) ou trop dure
// (moins de ReachMinHits). Sans dépôt de télémétrie, rien n'est rangé ; un échec d'écriture est journalisé et
// ne change pas la décision.
//
// Le jugement n'est rangé que s'il diffère du dernier rangé pour ce joueur et ce modèle (le suivi compte des
// changements, pas des synchronisations) ; le modèle est rangé dans l'identifiant d'objectif de l'événement,
// qu'un jugement n'utilise pas autrement. Sans lecteur de jugement (ReachJudgementReader), tout est rangé.
func (s *service) recordReach(ctx context.Context, in GenerateInput, templateID string, r Reach) {
	if s.deps.Telemetry == nil {
		return
	}
	kind := domain.CoachReachKept
	switch {
	case r.Of > 0 && r.Hits < prestige.ReachMinHits:
		kind = domain.CoachReachTooHard
	case !r.Acceptable():
		kind = domain.CoachReachTooEasy
	}
	if reader, ok := s.deps.Telemetry.(ReachJudgementReader); ok {
		last, found, err := reader.LastReachJudgement(ctx, in.UserID, templateID)
		if err != nil {
			slog.WarnContext(ctx, "coach_advisor: last reach judgement unreadable, judgement stored", "err", err, "template_id", templateID)
		} else if found && last == kind {
			return
		}
	}
	ev := prestige.PrestigeTelemetry{
		ID: s.deps.IDGen(), UserID: in.UserID, ChallengeID: templateID, EventType: kind,
		Source: prestige.ChallengeSourceCoach, CreatedAt: in.Now.UTC(),
	}
	if err := s.deps.Telemetry.Emit(ctx, ev); err != nil {
		slog.WarnContext(ctx, "coach_advisor: reach telemetry write failed", "err", err, "event", kind)
	}
}
