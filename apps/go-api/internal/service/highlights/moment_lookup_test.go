package highlights

import (
	"testing"

	detector "levelup/go-api/internal/analysis/highlights"
	"levelup/go-api/internal/port"
)

// Un moment se retrouve par son identité : le joueur qui le réalise et ses bornes en millisecondes, comme les moments servis.
func TestMomentWindow(t *testing.T) {
	file := port.MatchHighlights{
		FrameIntervalMs: 100,
		Players: []detector.PlayerMoments{
			{XUID: "111", Moments: []detector.Moment{{ID: "aa01", StartFrame: 10, EndFrame: 50}}},
			{XUID: "222", Moments: []detector.Moment{{ID: "bb02", StartFrame: 300, EndFrame: 420}, {ID: "bb03", StartFrame: 600, EndFrame: 700}}},
		},
	}
	step := int64(detector.FrameStepMs(100))
	xuid, start, end, ok := MomentWindow(file, "bb03")
	if !ok || xuid != "222" || start != 600*step || end != 700*step {
		t.Errorf("MomentWindow(bb03) = %q, %d, %d, %v", xuid, start, end, ok)
	}
	if _, _, _, ok := MomentWindow(file, "inconnu"); ok {
		t.Errorf("un moment inconnu ne se trouve pas")
	}
	// Les bornes sont celles que le service des temps forts sert pour ce moment.
	served := momentOf("fr", file, "222", "", file.Players[1].Moments[0])
	if _, s, e, _ := MomentWindow(file, "bb02"); s != served.StartReplayMs || e != served.EndReplayMs {
		t.Errorf("bornes %d..%d, servies %d..%d", s, e, served.StartReplayMs, served.EndReplayMs)
	}
}
