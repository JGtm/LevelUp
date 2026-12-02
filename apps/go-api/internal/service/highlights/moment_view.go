package highlights

import (
	"log/slog"
	"sort"

	detector "levelup/go-api/internal/analysis/highlights"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
)

// moment_view.go — D'UN MOMENT DU FICHIER À UN MOMENT SERVI : bornes en temps de rejeu et au chrono du match,
// libellé de nature dans la langue de la requête, durée de clip proposée.

// msPerSecond : millisecondes par seconde.
const msPerSecond = 1000

// minClipDurationS : la plus courte durée de clip proposée, en secondes.
const minClipDurationS = 1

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

// clipDurationS rend la durée proposée d'un clip : les bornes du moment, arrondies à la seconde supérieure,
// d'au moins [minClipDurationS].
func clipDurationS(startMs, endMs int64) int {
	span := endMs - startMs
	if span <= 0 {
		return minClipDurationS
	}
	return max(minClipDurationS, int((span+msPerSecond-1)/msPerSecond))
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
		ClipDurationS: clipDurationS(m.StartMs, m.EndMs),
	}
	if file.ClockKnown {
		start, end := m.StartMs, m.EndMs
		out.StartMatchMs, out.EndMatchMs = &start, &end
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
