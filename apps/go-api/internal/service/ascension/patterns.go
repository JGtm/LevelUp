package ascension

import (
	"context"
	"log/slog"
	"math"
	"sort"

	"levelup/go-api/internal/analysis/patterns"
	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
)

// Bornes des contextes et de la lecture des matchs qui les nourrissent.
const (
	patternRowsLimit   = 500
	maxContextsPerKind = 3
	contextKindMap     = "map"
	contextKindMode    = "mode"
)

// addPatterns pose les contextes (cartes et modes) et la courbe de session, calculés sur les matchs de la
// sélection (fenêtre et périmètre) par le moteur de patterns. Sans lecteur de patterns, ou en cas d'échec (journalisé), ils restent
// vides.
func (s *Service) addPatterns(ctx context.Context, sc Scope, sel playerdims.Selection, out *domain.AscensionProfile, loc i18n.Locale) {
	rng := sel.Range
	if sc.Patterns == nil {
		return
	}
	rows, err := sc.Patterns.LoadRowsBetween(ctx, rng.From, rng.To)
	if err != nil {
		slog.WarnContext(ctx, "ascension: matchs des contextes illisibles", "err", err)
		return
	}
	if out.Scope != string(playerdims.ScopeAll) {
		rows = inSelection(rows, sel)
	}
	report := patterns.Analyze(patterns.AnalyzeInput{
		Rows: rows, Config: patterns.DefaultPatternConfig(), Now: rng.To, Locale: loc,
	})
	out.Contexts = s.contexts(ctx, sc, report.ContextPatterns, loc)
	for _, p := range patterns.SessionCurve(rows) {
		out.SessionCurve = append(out.SessionCurve, domain.AscensionSessionPoint{Rank: p.Rank, FDA: p.FDA})
	}
}

// contexts retient, par type, les contextes dont le taux de victoire s'écarte le plus du niveau global.
func (s *Service) contexts(ctx context.Context, sc Scope, all []patterns.ContextualPattern, loc i18n.Locale) []domain.AscensionContext {
	out := make([]domain.AscensionContext, 0, 2*maxContextsPerKind)
	var mapIDs []string
	for _, p := range all {
		if p.Type == patterns.ContextByMap {
			mapIDs = append(mapIDs, p.Key)
		}
	}
	labels := map[string]string{}
	if len(mapIDs) > 0 {
		resolved, err := sc.Patterns.ResolveMapLabels(ctx, mapIDs)
		if err != nil {
			slog.WarnContext(ctx, "ascension: libellés de carte illisibles", "err", err)
		}
		labels = resolved
	}
	for _, t := range []struct {
		pattern patterns.ContextType
		kind    string
	}{{patterns.ContextByMap, contextKindMap}, {patterns.ContextByMode, contextKindMode}} {
		var picked []patterns.ContextualPattern
		for _, p := range all {
			if p.Type == t.pattern && p.Signal != patterns.SignalNeutral {
				picked = append(picked, p)
			}
		}
		sort.SliceStable(picked, func(i, j int) bool { return math.Abs(picked[i].Delta) > math.Abs(picked[j].Delta) })
		if len(picked) > maxContextsPerKind {
			picked = picked[:maxContextsPerKind]
		}
		for _, p := range picked {
			label := p.Key
			if t.pattern == patterns.ContextByMap {
				label = labels[p.Key]
				if label == "" {
					label = i18n.Msg(loc, "ascension.context.unknown_map", nil)
				}
			}
			out = append(out, domain.AscensionContext{
				Kind: t.kind, Key: p.Key, Label: label, Matches: p.MatchCount, WinRateGap: p.Delta,
			})
		}
	}
	return out
}

// inSelection ne garde que les lignes des matchs de la sélection : la lecture porte sur les dates de la
// fenêtre, le périmètre se décide sur les identifiants.
func inSelection(rows []patterns.MatchRow, sel playerdims.Selection) []patterns.MatchRow {
	keep := make(map[string]bool, len(sel.Matches))
	for _, m := range sel.Matches {
		keep[m.MatchID] = true
	}
	out := make([]patterns.MatchRow, 0, len(rows))
	for _, r := range rows {
		if keep[r.MatchID] {
			out = append(out, r)
		}
	}
	return out
}
