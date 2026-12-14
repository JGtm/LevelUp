package ascension

import (
	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
)

// renderProfile pose sur la réponse les dimensions, les points forts et à travailler et le profil type,
// libellés résolus dans la langue demandée.
func renderProfile(out *domain.AscensionProfile, prof playerdims.Profile, loc i18n.Locale) {
	for _, d := range prof.Dimensions {
		dim := domain.AscensionDimension{
			Key: string(d.Key), Label: i18n.Msg(loc, "ascension.dim."+string(d.Key), nil),
			Position: d.Position, PreviousPosition: d.PreviousPosition,
			Measures: make([]domain.AscensionMeasure, 0, len(d.Measures)),
		}
		for _, m := range d.Measures {
			dim.Measures = append(dim.Measures, renderMeasure(m, loc))
		}
		out.Dimensions = append(out.Dimensions, dim)
	}
	for _, h := range prof.Strengths {
		out.Strengths = append(out.Strengths, renderHighlight(h, loc))
	}
	for _, h := range prof.ToImprove {
		out.ToImprove = append(out.ToImprove, renderHighlight(h, loc))
	}
	if prof.HasType {
		out.Type = &domain.AscensionLabeled{
			Key: string(prof.Type), Label: i18n.Msg(loc, "ascension.type."+string(prof.Type), nil),
		}
	}
}

func renderMeasure(m playerdims.Measure, loc i18n.Locale) domain.AscensionMeasure {
	return domain.AscensionMeasure{
		Key: m.Def.Key, Label: i18n.Msg(loc, "ascension.measure."+m.Def.Key, nil),
		Value: m.Value, Reference: reference(m), Unit: string(m.Def.Unit),
		HigherIsBetter: m.Def.HigherIsBetter, Position: m.Position, Matches: m.Matches,
		Source: string(m.Def.Source),
	}
}

func renderHighlight(h playerdims.Highlight, loc i18n.Locale) domain.AscensionHighlight {
	return domain.AscensionHighlight{
		MeasureKey: h.Measure.Def.Key, Label: i18n.Msg(loc, "ascension.measure."+h.Measure.Def.Key, nil),
		Value: h.Measure.Value, Reference: reference(h.Measure), Kind: string(h.Kind),
	}
}

func reference(m playerdims.Measure) *float64 {
	if !m.HasReference {
		return nil
	}
	v := m.Reference
	return &v
}

// renderHistory pose l'évolution de chaque dimension du profil : une entrée par dimension, ses points du
// plus ancien au plus récent (liste vide quand aucune tranche n'a assez de matchs).
func renderHistory(out *domain.AscensionProfile, prof playerdims.Profile, hist map[playerdims.DimensionKey][]playerdims.HistoryPoint, loc i18n.Locale) {
	for _, d := range prof.Dimensions {
		h := domain.AscensionDimensionHistory{
			Dimension: domain.AscensionLabeled{Key: string(d.Key), Label: i18n.Msg(loc, "ascension.dim."+string(d.Key), nil)},
			Points:    make([]domain.AscensionHistoryPoint, 0, len(hist[d.Key])),
		}
		for _, p := range hist[d.Key] {
			h.Points = append(h.Points, domain.AscensionHistoryPoint{From: p.From, To: p.To, Value: p.Value, Matches: p.Matches})
		}
		out.DimensionHistory = append(out.DimensionHistory, h)
	}
}
