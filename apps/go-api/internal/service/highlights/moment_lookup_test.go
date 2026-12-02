package highlights

import (
	"testing"

	detector "levelup/go-api/internal/analysis/highlights"
	"levelup/go-api/internal/port"
)

// Un moment se retrouve par son identité : le joueur qui le réalise, ses bornes et ses actes en millisecondes, comme les moments servis.
func TestFindMoment(t *testing.T) {
	file := port.MatchHighlights{
		FrameIntervalMs: 100,
		Players: []detector.PlayerMoments{
			{XUID: "111", Moments: []detector.Moment{{ID: "aa01", StartFrame: 10, EndFrame: 50}}},
			{XUID: "222", Moments: []detector.Moment{
				{ID: "bb02", StartFrame: 300, EndFrame: 420},
				{ID: "bb03", StartFrame: 600, EndFrame: 700, Acts: []detector.MomentAct{{Frame: 610}, {Frame: 650}}},
			}},
		},
	}
	step := int64(detector.FrameStepMs(100))
	span, ok := FindMoment(file, "bb03")
	if !ok || span.XUID != "222" || span.StartMs != 600*step || span.EndMs != 700*step {
		t.Errorf("FindMoment(bb03) = %+v, %v", span, ok)
	}
	if len(span.ActsMs) != 2 || span.ActsMs[0] != 610*step || span.ActsMs[1] != 650*step {
		t.Errorf("instants des actes = %v", span.ActsMs)
	}
	if _, ok := FindMoment(file, "inconnu"); ok {
		t.Errorf("un moment inconnu ne se trouve pas")
	}
	// Les bornes sont celles que le service des temps forts sert pour ce moment.
	served := momentOf("fr", file, "222", "", file.Players[1].Moments[0])
	if s, _ := FindMoment(file, "bb02"); s.StartMs != served.StartReplayMs || s.EndMs != served.EndReplayMs {
		t.Errorf("bornes %d..%d, servies %d..%d", s.StartMs, s.EndMs, served.StartReplayMs, served.EndReplayMs)
	}
	// Un moment sans acte rend une liste vide, jamais nil.
	if s, _ := FindMoment(file, "bb02"); s.ActsMs == nil || len(s.ActsMs) != 0 {
		t.Errorf("acts = %v, attendu une liste vide", s.ActsMs)
	}
}
