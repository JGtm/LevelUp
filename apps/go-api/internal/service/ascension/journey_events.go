package ascension

import (
	"context"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"time"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/prestige"
	"levelup/go-api/internal/progression/milestones"
	"levelup/go-api/internal/progression/records"
	"levelup/go-api/internal/progression/streaks"
)

// Les fonctions de ce fichier transforment des lignes déjà lues en événements du journal. Elles sont pures :
// elles ne lisent rien et n'écrivent rien. Une ligne sans date n'entre pas au journal, puisqu'une date
// inventée placerait l'événement au mauvais endroit.

// journeyObjectiveEvents rend un événement par objectif terminé. Un objectif réussi qui appartient à un arc
// est l'étape d'un arc (genre `arc`) ; tout autre objectif terminé est un événement `objectif`.
func journeyObjectiveEvents(objs []port.JourneyObjective, loc i18n.Locale) []domain.AscensionJourneyEvent {
	out := make([]domain.AscensionJourneyEvent, 0, len(objs))
	for _, o := range objs {
		if o.At.IsZero() {
			continue
		}
		ev := domain.AscensionJourneyEvent{ID: o.ID, Kind: domain.JourneyKindObjective, Date: o.At}
		params := i18n.Params{"label": o.Label}
		switch {
		case o.Status == port.JourneyObjectiveCompleted && o.ArcID != "":
			ev.Kind = domain.JourneyKindArc
			ev.Label = i18n.Msg(loc, "ascension.journey.arc.step", params)
		case o.Status == port.JourneyObjectiveCompleted:
			ev.Label = i18n.Msg(loc, "ascension.journey.objective.completed", params)
		case o.Status == port.JourneyObjectiveExpired:
			ev.Label = i18n.Msg(loc, "ascension.journey.objective.expired", params)
		case o.Status == port.JourneyObjectiveAbandoned:
			ev.Label = i18n.Msg(loc, "ascension.journey.objective.abandoned", params)
		default:
			continue
		}
		if o.Status == port.JourneyObjectiveCompleted {
			var points string
			if o.Points > 0 {
				points = i18n.Msg(loc, "ascension.journey.points", i18n.Params{"points": o.Points})
			}
			ev.Detail = joinJourneyDetail(journeyReachedDetail(o, loc), points)
		}
		out = append(out, ev)
	}
	return out
}

// journeySquadObjectiveEvents rend un événement `objectif` par réussite d'objectif d'escouade (un événement de
// points de source `squad_challenge`) : le libellé de l'objectif d'escouade n'est pas lu, l'événement dit la
// réussite et les points reçus.
func journeySquadObjectiveEvents(events []prestige.PrestigeEvent, loc i18n.Locale) []domain.AscensionJourneyEvent {
	var out []domain.AscensionJourneyEvent
	for _, e := range events {
		if e.SourceType != prestige.SourceSquadChallenge || e.CreatedAt.IsZero() {
			continue
		}
		ev := domain.AscensionJourneyEvent{
			ID:    e.ID,
			Kind:  domain.JourneyKindObjective,
			Date:  e.CreatedAt,
			Label: i18n.Msg(loc, "ascension.journey.squad_objective.completed", nil),
		}
		if e.PPAmount > 0 {
			ev.Detail = i18n.Msg(loc, "ascension.journey.points", i18n.Params{"points": e.PPAmount})
		}
		out = append(out, ev)
	}
	return out
}

// journeyArcEvents rend un événement par arc terminé.
func journeyArcEvents(arcs []port.JourneyArc, loc i18n.Locale) []domain.AscensionJourneyEvent {
	out := make([]domain.AscensionJourneyEvent, 0, len(arcs))
	for _, a := range arcs {
		if a.CompletedAt.IsZero() {
			continue
		}
		ev := domain.AscensionJourneyEvent{
			ID:    a.ID,
			Kind:  domain.JourneyKindArc,
			Date:  a.CompletedAt,
			Label: i18n.Msg(loc, "ascension.journey.arc.completed", i18n.Params{"title": a.Title}),
		}
		if a.BonusPoints > 0 {
			ev.Detail = i18n.Msg(loc, "ascension.journey.points", i18n.Params{"points": a.BonusPoints})
		}
		out = append(out, ev)
	}
	return out
}

// journeyRecordEvents rend un événement par record battu depuis `since`. Une valeur hors des bornes de vraisemblance de sa métrique
// (ligne d'historique écrite avant ces bornes, précision en 0..100) n'entre pas au journal.
func journeyRecordEvents(ctx context.Context, history []records.RecordHistory, since time.Time, loc i18n.Locale) []domain.AscensionJourneyEvent {
	out := make([]domain.AscensionJourneyEvent, 0, len(history))
	for _, h := range history {
		if h.AchievedAt.IsZero() || h.AchievedAt.Before(since) {
			continue
		}
		if !records.IsPlausibleValue(records.TrackedMetric(h.Metric), h.Value) {
			slog.WarnContext(ctx, "ascension journey: valeur de record hors bornes ignorée", "metric", h.Metric, "value", h.Value)
			continue
		}
		out = append(out, domain.AscensionJourneyEvent{
			ID:   h.ID,
			Kind: domain.JourneyKindRecord,
			Date: h.AchievedAt,
			Label: i18n.Msg(loc, "ascension.journey.record.broken", i18n.Params{
				"metric": journeyMetricLabel(h.Metric, loc),
				"value":  formatJourneyValue(h.Metric, h.Value, loc),
			}),
			Detail: journeyPeriodLabel(string(h.Period), loc),
		})
	}
	return out
}

// journeyMilestoneEvents rend un événement par jalon obtenu depuis `since`.
func journeyMilestoneEvents(list []port.MilestoneStatus, since time.Time, loc i18n.Locale) []domain.AscensionJourneyEvent {
	out := make([]domain.AscensionJourneyEvent, 0, len(list))
	for _, m := range list {
		if !m.Earned || m.EarnedAt == nil || m.EarnedAt.Before(since) {
			continue
		}
		out = append(out, domain.AscensionJourneyEvent{
			ID:   m.Entry.ID,
			Kind: domain.JourneyKindMilestone,
			Date: *m.EarnedAt,
			Label: i18n.Msg(loc, "ascension.journey.milestone.earned", i18n.Params{
				"title": m.Entry.Title.Pick(loc),
			}),
			Detail: m.Entry.ConditionText.PickOptional(loc),
		})
	}
	return out
}

// journeyStreakEvents rend un événement par série : l'interruption d'une série rompue, ou le palier de bonus
// d'une série en cours (à partir du premier multiplicateur). Une seule ligne par série : l'historique des
// longueurs successives n'est pas lu. L'interruption d'une série plus courte que `journeyMinBrokenLength` n'est pas listée.
func journeyStreakEvents(list []streaks.Streak, since time.Time, loc i18n.Locale) []domain.AscensionJourneyEvent {
	out := make([]domain.AscensionJourneyEvent, 0, len(list))
	for _, s := range list {
		name := journeyStreakName(s.Type, loc)
		length := strconv.Itoa(s.CurrentLength)
		switch {
		case s.Status == streaks.StreakStatusBroken && s.BrokenAt != nil && !s.BrokenAt.Before(since) &&
			s.CurrentLength >= journeyMinBrokenLength(s.Type):
			out = append(out, domain.AscensionJourneyEvent{
				ID:     s.ID,
				Kind:   domain.JourneyKindStreak,
				Date:   *s.BrokenAt,
				Label:  i18n.Msg(loc, "ascension.journey.streak.broken", i18n.Params{"name": name, "length": length}),
				Detail: i18n.Msg(loc, "ascension.journey.streak.best", i18n.Params{"best": s.BestLength}),
			})
		case s.Status != streaks.StreakStatusBroken && s.LastIncrementAt != nil && !s.LastIncrementAt.Before(since) &&
			streaks.PPMultiplier(s.CurrentLength) > 1:
			out = append(out, domain.AscensionJourneyEvent{
				ID:    s.ID,
				Kind:  domain.JourneyKindStreak,
				Date:  *s.LastIncrementAt,
				Label: i18n.Msg(loc, "ascension.journey.streak.active", i18n.Params{"name": name, "length": length}),
				Detail: i18n.Msg(loc, "ascension.journey.streak.bonus", i18n.Params{
					"bonus": strconv.FormatFloat(streaks.PPMultiplier(s.CurrentLength), 'f', -1, 64),
				}),
			})
		}
	}
	return out
}

// journeyTierEvents rend un événement par palier de note gagné. La notification de montée ne garde pas de
// libellé de palier : il est reconstruit dans la langue de la requête.
func journeyTierEvents(gains []port.JourneyTierGain, loc i18n.Locale) []domain.AscensionJourneyEvent {
	out := make([]domain.AscensionJourneyEvent, 0, len(gains))
	for _, g := range gains {
		if g.At.IsZero() {
			continue
		}
		sub := g.SubTier
		label := analysis.BuildCSRTierLabel(g.Tier, &sub, loc)
		if label == nil {
			continue
		}
		out = append(out, domain.AscensionJourneyEvent{
			ID:    g.ID,
			Kind:  domain.JourneyKindTier,
			Date:  g.At,
			Label: i18n.Msg(loc, "ascension.journey.tier.reached", i18n.Params{"tier": *label}),
		})
	}
	return out
}

// journeyKnownStreakTypes : les types de série dont le nom est au catalogue.
var journeyKnownStreakTypes = map[streaks.StreakType]struct{}{
	streaks.StreakTypeDailyPlay:          {},
	streaks.StreakTypeDailyPerf:          {},
	streaks.StreakTypeWeeklyPlay:         {},
	streaks.StreakTypeWeeklyKDAThreshold: {},
}

// journeyStreakName rend le nom d'un type de série dans la langue `loc` ; un type inconnu se rend par son
// identifiant.
func journeyStreakName(t streaks.StreakType, loc i18n.Locale) string {
	if _, ok := journeyKnownStreakTypes[t]; ok {
		return i18n.Msg(loc, "ascension.journey.streak.type."+string(t), nil)
	}
	return i18n.Msg(loc, "ascension.journey.streak.type.other", i18n.Params{"type": string(t)})
}

// journeyMetricLabel rend le libellé d'une métrique de record ; une métrique hors catalogue (que
// ProgressionService n'a pas servie) se rend par son identifiant.
func journeyMetricLabel(metric string, loc i18n.Locale) string {
	if !records.IsKnownMetric(metric) {
		return metric
	}
	return i18n.Msg(loc, "ascension.journey.metric."+metric, nil)
}

// journeyPeriods : les périodes de record dont le libellé est au catalogue.
var journeyPeriods = map[string]struct{}{
	string(records.RecordPeriod30d):     {},
	string(records.RecordPeriod90d):     {},
	string(records.RecordPeriodAllTime): {},
}

// journeyPeriodLabel rend le libellé d'une période de record ; une période inconnue n'a pas de libellé.
func journeyPeriodLabel(period string, loc i18n.Locale) string {
	if _, ok := journeyPeriods[period]; !ok {
		return ""
	}
	return i18n.Msg(loc, "ascension.journey.period."+period, nil)
}

// formatJourneyValue écrit la valeur d un record dans la langue `loc` : une part (précision, 0..1 selon l ADR 0006)
// en pourcentage, le reste avec deux décimales au plus.
func formatJourneyValue(metric string, v float64, loc i18n.Locale) string {
	if metric == string(records.MetricAccuracy) {
		return i18n.FormatDecimal(loc, v*journeyPercentScale, journeyPercentDecimals) + " %"
	}
	return i18n.FormatDecimal(loc, v, journeyValueDecimals)
}

const (
	// journeyPercentScale passe une part 0..1 en pourcentage.
	journeyPercentScale = 100
	// journeyPercentDecimals et journeyValueDecimals : décimales au plus des valeurs de record.
	journeyPercentDecimals = 1
	journeyValueDecimals   = 2
)

// journeyMilestoneLabel rend le titre d'un jalon du catalogue dans la langue `loc`.
func journeyMilestoneLabel(e milestones.CatalogEntry, loc i18n.Locale) string {
	return e.Title.Pick(loc)
}

// filterJourneyKinds ne garde que les événements des genres demandés ; une liste vide garde tout.
func filterJourneyKinds(events []domain.AscensionJourneyEvent, kinds []string) []domain.AscensionJourneyEvent {
	if len(kinds) == 0 {
		return events
	}
	want := make(map[string]struct{}, len(kinds))
	for _, k := range kinds {
		want[strings.TrimSpace(k)] = struct{}{}
	}
	out := make([]domain.AscensionJourneyEvent, 0, len(events))
	for _, e := range events {
		if _, ok := want[e.Kind]; ok {
			out = append(out, e)
		}
	}
	return out
}

// sortJourneyEvents trie du plus récent au plus ancien ; à date égale, l'identifiant départage pour que
// l'ordre reste stable d'une requête à l'autre.
func sortJourneyEvents(events []domain.AscensionJourneyEvent) {
	sort.SliceStable(events, func(i, j int) bool {
		if !events[i].Date.Equal(events[j].Date) {
			return events[i].Date.After(events[j].Date)
		}
		return events[i].ID < events[j].ID
	})
}

// journeyLevelEvents rend un événement par niveau de prestige gagné. Une notification de montée qui saute
// plusieurs niveaux d'un coup ne donne qu'une ligne, celle du niveau atteint.
func journeyLevelEvents(gains []port.JourneyLevelGain, loc i18n.Locale) []domain.AscensionJourneyEvent {
	out := make([]domain.AscensionJourneyEvent, 0, len(gains))
	for _, g := range gains {
		if g.At.IsZero() || g.Name == "" {
			continue
		}
		out = append(out, domain.AscensionJourneyEvent{
			ID:    g.ID,
			Kind:  domain.JourneyKindLevel,
			Date:  g.At,
			Label: i18n.Msg(loc, "ascension.journey.level.reached", i18n.Params{"name": g.Name}),
		})
	}
	return out
}
