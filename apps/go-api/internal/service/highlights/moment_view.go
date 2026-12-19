package highlights

import (
	"log/slog"
	"sort"

	"levelup/go-api/internal/analysis"
	detector "levelup/go-api/internal/analysis/highlights"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
)

// moment_view.go — D'UN MOMENT DU FICHIER À UN MOMENT SERVI : bornes en temps de rejeu et au chrono du match,
// libellé de nature dans la langue de la requête. La durée d'un clip n'est pas servie : le web l'applique aux bornes
// du moment, par la règle du rendu (de 8 à 20 s).

// knownKinds : les natures de moment dont le catalogue porte un libellé (`highlights.kind.<nature>`). Une
// nature absente d'ici vient d'un détecteur plus récent que ce serveur : elle est servie sous sa clé brute.
var knownKinds = map[detector.Kind]struct{}{
	detector.KindClutch:      {},
	detector.KindSeries:      {},
	detector.KindGesture:     {},
	detector.KindLongShot:    {},
	detector.KindObjective:   {},
	detector.KindEndOfTime:   {},
	detector.KindTightFinish: {},
	detector.KindPrecision:   {},
}

// kindLabel rend le libellé de la nature d'un moment dans la langue `loc`.
func kindLabel(loc i18n.Locale, kind detector.Kind) string {
	if _, ok := knownKinds[kind]; !ok {
		slog.Warn("temps forts : nature de moment sans libellé", "kind", string(kind))
		return string(kind)
	}
	return i18n.Msg(loc, "highlights.kind."+string(kind), nil)
}

// momentOf convertit un moment du fichier de `file` en moment servi. `gamertag` peut être vide.
func momentOf(loc i18n.Locale, file port.MatchHighlights, xuid, gamertag string, m detector.Moment) domain.HighlightMoment {
	step := int64(detector.FrameStepMs(file.FrameIntervalMs))
	out := domain.HighlightMoment{
		ID:            m.ID,
		Rank:          m.Rank,
		Kind:          string(m.Kind),
		KindLabel:     kindLabel(loc, m.Kind),
		Score:         m.Score,
		XUID:          xuid,
		Gamertag:      gamertag,
		StartReplayMs: int64(m.StartFrame) * step,
		EndReplayMs:   int64(m.EndFrame) * step,
	}
	if m.AnchorFrame != nil {
		anchor := int64(*m.AnchorFrame) * step
		out.AnchorReplayMs = &anchor
	}
	out.StartMatchMs = matchClockOf(file, m)
	out.Instant = instantOf(m.Instant)
	return out
}

// matchClockOf rend le début du moment au chrono du match, ou nil quand le coup d'envoi n'est pas lu dans le film. Le
// moment servi et le moment retrouvé pour un clip le tiennent d'ici : une seule lecture de cet instant.
func matchClockOf(file port.MatchHighlights, m detector.Moment) *int64 {
	if !file.ClockKnown {
		return nil
	}
	start := m.StartMs
	return &start
}

// instantOf convertit l'état du moment du fichier en état servi. Le FDA se déduit des trois compteurs par le calcul
// canonique (analysis.AggregateKDA : net sur un match), jamais rangé dans le fichier.
func instantOf(in *detector.Instant) *domain.HighlightInstant {
	if in == nil {
		return nil
	}
	out := &domain.HighlightInstant{
		ScoreOwn: in.ScoreOwn, ScoreOpponent: in.ScoreOpponent, Dominance: string(in.Dominance),
		Kills: in.Kills, Deaths: in.Deaths, Assists: in.Assists, Streak: in.Streak, TimeLeftS: in.TimeLeftS,
		AliveOwn: in.AliveOwn, AliveOpponent: in.AliveOpponent,
	}
	if in.Kills != nil && in.Deaths != nil && in.Assists != nil {
		fda := analysis.AggregateKDA(*in.Kills, *in.Assists, *in.Deaths, 1)
		out.FDA = &fda
	}
	return out
}

// sortMoments range des moments dans l'ordre du rejeu : début, puis joueur, puis rang.
func sortMoments(moments []domain.HighlightMoment) {
	sort.SliceStable(moments, func(i, j int) bool {
		a, b := moments[i], moments[j]
		if a.StartReplayMs != b.StartReplayMs {
			return a.StartReplayMs < b.StartReplayMs
		}
		if a.XUID != b.XUID {
			return a.XUID < b.XUID
		}
		return a.Rank < b.Rank
	})
}
