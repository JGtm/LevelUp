package highlights

import (
	detector "levelup/go-api/internal/analysis/highlights"
	"levelup/go-api/internal/port"
)

// moment_lookup.go — RETROUVER UN MOMENT PAR SON IDENTITÉ dans le fichier de temps forts d'un match : la file des clips
// (service/clips) le demande pour savoir quel joueur filmer et entre quelles bornes du rejeu.

// MomentWindow cherche le moment d'identité momentID dans le fichier : le joueur qui le réalise (xuid) et ses bornes sur
// l'axe du rejeu, en millisecondes (images du document x pas du document, comme les moments servis). ok faux : le moment
// n'est pas dans le fichier (recalcul du détecteur qui a changé son acte d'ancrage, rejeu régénéré).
func MomentWindow(file port.MatchHighlights, momentID string) (xuid string, startMs, endMs int64, ok bool) {
	step := int64(detector.FrameStepMs(file.FrameIntervalMs))
	for _, p := range file.Players {
		for _, m := range p.Moments {
			if m.ID == momentID {
				return p.XUID, int64(m.StartFrame) * step, int64(m.EndFrame) * step, true
			}
		}
	}
	return "", 0, 0, false
}
