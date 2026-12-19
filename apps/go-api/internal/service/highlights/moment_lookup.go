package highlights

import (
	"context"
	"errors"
	"log/slog"

	detector "levelup/go-api/internal/analysis/highlights"
	"levelup/go-api/internal/port"
)

// moment_lookup.go — RETROUVER UN MOMENT PAR SON IDENTITÉ dans le fichier de temps forts d'un match : la file des clips
// (service/clips) le demande pour savoir quel joueur filmer et entre quelles bornes du rejeu.

// MomentSpan : un moment retrouvé dans le fichier de temps forts d'un match.
type MomentSpan struct {
	// XUID : le joueur qui réalise le moment.
	XUID string
	// Kind : la nature du moment (clutch, objective, ...), qui décide de la marge d'avant de son clip.
	Kind string
	// StartMs et EndMs : les bornes du moment sur l'axe du rejeu, en millisecondes (images du document x pas du
	// document, comme les moments servis) ; ActsMs : l'instant de chacun de ses actes sur le même axe.
	StartMs, EndMs int64
	ActsMs         []int64
	// StartMatchMs : le début du moment au chrono du match, comme le moment servi ; absent quand le coup d'envoi n'est
	// pas lu dans le film.
	StartMatchMs *int64
}

// FindMoment cherche le moment d'identité momentID dans le fichier. ok faux : le moment n'est pas dans le fichier
// (recalcul du détecteur qui a changé son acte d'ancrage, rejeu régénéré).
func FindMoment(file port.MatchHighlights, momentID string) (MomentSpan, bool) {
	step := int64(detector.FrameStepMs(file.FrameIntervalMs))
	for _, p := range file.Players {
		for _, m := range p.Moments {
			if m.ID != momentID {
				continue
			}
			acts := make([]int64, len(m.Acts))
			for i, a := range m.Acts {
				acts[i] = int64(a.Frame) * step
			}
			return MomentSpan{
				XUID: p.XUID, Kind: string(m.Kind), StartMs: int64(m.StartFrame) * step, EndMs: int64(m.EndFrame) * step, ActsMs: acts,
				StartMatchMs: matchClockOf(file, m),
			}, true
		}
	}
	return MomentSpan{}, false
}

// MomentWindows lit la fenêtre d'un moment dans les temps forts de son match ([port.ClipMomentWindows]).
type MomentWindows struct {
	reader port.HighlightsReader
}

// NewMomentWindows branche la lecture sur le lecteur de temps forts du titre.
func NewMomentWindows(reader port.HighlightsReader) *MomentWindows {
	return &MomentWindows{reader: reader}
}

// MomentWindow rend les bornes du moment sur l'axe du rejeu. Un match sans fichier est une absence ordinaire ; toute autre
// panne se journalise : le rejet est alors rangé sans fenêtre.
func (w *MomentWindows) MomentWindow(ctx context.Context, matchID, momentID string) (int64, int64, bool) {
	if w == nil || w.reader == nil {
		return 0, 0, false
	}
	file, err := w.reader.Get(ctx, matchID)
	if err != nil {
		if !errors.Is(err, port.ErrHighlightsNotAvailable) {
			slog.WarnContext(ctx, "temps forts : fenêtre du moment écarté illisible, rejet rangé sans fenêtre",
				"err", err, "match_id", matchID, "moment_id", momentID)
		}
		return 0, 0, false
	}
	span, ok := FindMoment(file, momentID)
	return span.StartMs, span.EndMs, ok
}
