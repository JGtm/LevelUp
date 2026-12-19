package replayshield

import (
	"github.com/JGtm/halo-infinite-film-decoder/replay"

	"levelup/go-api/internal/analysis/duelfacts"
)

// DuelInput est ce que `analysis/duelfacts` lit d'un match : les vies nommées de camp connu, les frags posés sur
// l'axe d'images du document, et la durée d'une image.
type DuelInput struct {
	Lives  []duelfacts.Life
	Kills  []duelfacts.Kill
	StepMS int
	// AllLivesNamed : chaque piste du document a un xuid de camp connu. Sans cela, un coéquipier peut manquer à
	// l'appel (bot, vie non nommée) et l'isolement d'un frag se lirait trop souvent « isolé ».
	AllLivesNamed bool
}

// DuelInputOf pose les vies du document et les frags du fil des morts sur le même axe d'images. `teams` donne le
// camp de chaque xuid (la feuille de match, jamais le film) ; une vie dont le xuid n'a pas de camp est écartée.
// Rend false sans origine d'horloge ou sans durée d'image : les frags du fil des morts ne se posent pas sur le
// document.
func DuelInputOf(doc *replay.ReplayDocument, teams map[string]int, kills []replay.ShieldlessKillRef) (DuelInput, bool) {
	if doc == nil || doc.OriginMs == nil || doc.FrameIntervalMS <= 0 || len(teams) == 0 {
		return DuelInput{}, false
	}
	in := DuelInput{StepMS: doc.FrameIntervalMS, AllLivesNamed: len(doc.Tracks) > 0}
	for i := range doc.Tracks {
		tr := &doc.Tracks[i]
		team, known := teams[tr.XUID]
		if tr.XUID == "" || !known {
			in.AllLivesNamed = false
			continue
		}
		life := duelfacts.Life{XUID: tr.XUID, Team: team, Start: trackStart(tr), End: trackEnd(tr)}
		for j := range tr.Points {
			p := &tr.Points[j]
			life.Positions = append(life.Positions, duelfacts.Sample{Frame: p.T, X: float64(p.X), Y: float64(p.Y)})
			if p.Sh != nil {
				life.Shield = append(life.Shield, duelfacts.Measure{Frame: p.T, Shield: *p.Sh})
			}
		}
		in.Lives = append(in.Lives, life)
	}
	origin := int(*doc.OriginMs)
	for _, k := range kills {
		in.Kills = append(in.Kills, duelfacts.Kill{Killer: k.Killer, Victim: k.Victim, Frame: (k.TimeMS - origin) / doc.FrameIntervalMS})
	}
	return in, true
}

// HasShieldMeasures dit si au moins une piste du document porte une mesure de bouclier : un mode sans bouclier, ou
// un rejeu sans la mesure, n'a rien à dire sur le bouclier d'un duel.
func HasShieldMeasures(doc *replay.ReplayDocument) bool {
	if doc == nil {
		return false
	}
	for i := range doc.Tracks {
		for j := range doc.Tracks[i].Points {
			if doc.Tracks[i].Points[j].Sh != nil {
				return true
			}
		}
	}
	return false
}

// trackStart et trackEnd bornent la vie d'une piste sur l'axe d'images : ses images de début et de fin quand le
// document les porte, sinon ses premier et dernier points.
func trackStart(tr *replay.Track) int {
	if tr.StartFrame > 0 || len(tr.Points) == 0 {
		return tr.StartFrame
	}
	return tr.Points[0].T
}

func trackEnd(tr *replay.Track) int {
	if tr.EndFrame > 0 || len(tr.Points) == 0 {
		return tr.EndFrame
	}
	return tr.Points[len(tr.Points)-1].T
}
