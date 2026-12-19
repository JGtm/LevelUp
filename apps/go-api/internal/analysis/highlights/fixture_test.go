package highlights

import (
	"testing"

	"levelup/go-api/internal/analysis/gameunits"
	"levelup/go-api/internal/analysis/leadshare"
)

// fixture_test.go — des matchs construits à la main : un joueur "p" (camp 0), un coéquipier "mate" (camp
// 0), deux adversaires "e1" et "e2" (camp 1). Une image dure 100 ms (dix par seconde), l'horloge du match
// part de l'image 0.

const (
	framesPerSecond = 10
	pX              = "p"
	mateX           = "mate"
	e1X             = "e1"
	e2X             = "e2"
	matchEnd        = 6000 // 600 s
)

// sec convertit des secondes en images du fixture.
func sec(s float64) int { return int(s * framesPerSecond) }

// newMatch rend un match sans acte : quatre joueurs présents toute la partie, tous à 10 m du joueur
// "p", un score de 50 points à atteindre, des éliminations qui marquent.
func newMatch() Input {
	in := Input{FrameMs: 1000 / framesPerSecond, TargetScore: 50, KillsScore: true}
	team := func(t int) *int { return &t }
	for _, p := range []struct {
		x    string
		team int
		slot uint32
	}{{pX, 0, 1}, {mateX, 0, 2}, {e1X, 1, 3}, {e2X, 1, 4}} {
		in.Roster = append(in.Roster, Participant{XUID: p.x, Team: team(p.team), Presence: []Interval{{0, matchEnd}}})
		x := float32(0)
		if p.team == 1 {
			x = float32(gameunits.MetersToUnits(10))
		}
		tr := Track{Slot: p.slot, Team: p.team, XUID: p.x, Start: 0, End: matchEnd}
		for t := 0; t <= matchEnd; t += framesPerSecond {
			tr.Points = append(tr.Points, Point{T: t, X: x})
		}
		in.Tracks = append(in.Tracks, tr)
	}
	// un écart de 20 points dès le début : ni serré, et aucun palier ne tombe dans la fin de partie
	in.TeamScores = []TeamScore{
		{Team: 0, Ticks: []leadshare.Tick{{Frame: 0, Value: 30}}},
		{Team: 1, Ticks: []leadshare.Tick{{Frame: 0, Value: 10}}},
	}
	return in
}

// kill ajoute une élimination de "p" sur `victim` à la seconde `at`.
func kill(in *Input, killer, victim string, at float64) {
	in.Eliminations = append(in.Eliminations, Elimination{T: sec(at), Killer: killer, Victim: victim})
}

// death ajoute la mort de `xuid` à la seconde `at`.
func death(in *Input, xuid string, at float64) { kill(in, e1X, xuid, at) }

// medal ajoute une médaille de classe `f` à "p".
func medal(in *Input, f MedalFlags, at float64) {
	in.Medals = append(in.Medals, Medal{T: sec(at), XUID: pX, Flags: f})
}

// farVictims place les adversaires à `meters` du joueur "p".
func farVictims(in *Input, meters float64) {
	for i := range in.Tracks {
		if in.Tracks[i].Team == 1 {
			for j := range in.Tracks[i].Points {
				in.Tracks[i].Points[j].X = float32(gameunits.MetersToUnits(meters))
			}
		}
	}
}

// score pose les paliers de score de chaque camp : (seconde, valeur).
func score(in *Input, team int, ticks ...[2]float64) {
	for i := range in.TeamScores {
		if in.TeamScores[i].Team != team {
			continue
		}
		in.TeamScores[i].Ticks = nil
		for _, t := range ticks {
			in.TeamScores[i].Ticks = append(in.TeamScores[i].Ticks, leadshare.Tick{Frame: sec(t[0]), Value: int(t[1])})
		}
	}
}

// detect lance le détecteur par défaut et rend les moments de `xuid`.
func detect(t *testing.T, in Input, xuid string) []Moment {
	t.Helper()
	for _, pm := range Detect(in, DefaultParams()) {
		if pm.XUID == xuid {
			return pm.Moments
		}
	}
	t.Fatalf("joueur %q absent du résultat", xuid)
	return nil
}

// hasSignal dit si le moment porte le signal.
func hasSignal(m Moment, s Signal) bool {
	for _, got := range m.Signals {
		if got == s {
			return true
		}
	}
	return false
}
