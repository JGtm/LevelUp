package highlights

import (
	detector "levelup/go-api/internal/analysis/highlights"
	"levelup/go-api/internal/analysis/leadshare"
	"levelup/go-api/internal/games/canonical"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// convert.go — DU DOCUMENT DE REJEU À L'ENTRÉE DU DÉTECTEUR : les noms du jeu (médailles, actions de
// score, armes) y deviennent des classes ; rien d'autre n'est interprété ici.

// weaponRolePrecision : le rôle de combat (registre canonique des armes) des armes de précision.
const weaponRolePrecision = "sniper"

// medalPerfect : la médaille « Perfect », à la fois médaille d'adresse et de tir précis.
const medalPerfect = "Perfect"

// reactionMedals : les médailles de réaction ou de cumul que la règle « geste d'adresse » écarte, bien que
// le référentiel les range en style ou en adresse : elles tombent d'un geste de l'adversaire ou d'un
// ramassage, pas d'un tir.
var reactionMedals = map[string]bool{
	"Back Smack": true, "Reversal": true, "From the Grave": true, "Off the Rack": true,
}

// precisionMedals : les médailles de tir précis.
var precisionMedals = map[string]bool{
	"Snipe": true, "No Scope": true, "Counter-snipe": true, medalPerfect: true, "Sharpshooter": true,
}

// objectiveKinds : l'action de score du film -> la classe d'acte d'objectif.
var objectiveKinds = map[string]detector.ObjectiveKind{
	"flagCaptureScore":                       detector.ObjectiveFlagCapture,
	"flagReturnScore":                        detector.ObjectiveFlagReturn,
	"flagRunnerKillScore":                    detector.ObjectiveCarrierKill,
	"flagStealScore":                         detector.ObjectiveFlagSteal,
	"areaCapturedContributingPlayerResponse": detector.ObjectiveZoneTake,
	"areaSecuredPlayerResponse":              detector.ObjectiveZoneSecure,
	"ghostDestroyResponse":                   detector.ObjectiveVehicleDestroy,
	"ghostHijackResponse":                    detector.ObjectiveVehicleHijack,
	// Crâne (Oddball) : « Carrier Stopped » (reponsesdejeu, oddballevents.lua) est le porteur arrêté, comme au drapeau. Le
	// contrôle de la balle et son ramassage ne sont pas des actes : l'un tombe chaque seconde de portage, l'autre n'est pas un fait marquant.
	"carrierKilledPlayerResponse": detector.ObjectiveCarrierKill,
}

// medalFlags classe une médaille par son nom anglais ; une médaille inconnue ne classe rien.
func medalFlags(name string) detector.MedalFlags {
	var f detector.MedalFlags
	switch medalCategories[name] {
	case canonical.MedalCategoryStyle, canonical.MedalCategorySkill:
		if !reactionMedals[name] {
			f |= detector.MedalGesture
		}
	case canonical.MedalCategoryMode:
		f |= detector.MedalObjective
	case canonical.MedalCategoryMultikill:
		f |= detector.MedalSeries
	}
	if precisionMedals[name] {
		f |= detector.MedalPrecision
	}
	return f
}

// inputFromDocument traduit le document de rejeu pour le détecteur. `roles` rend le rôle de combat d'un
// identifiant d'arme du film ("" quand il est inconnu) ; nil = aucune arme de précision.
func inputFromDocument(doc *replay.ReplayDocument, roles func(weaponID string) string) detector.Input {
	in := detector.Input{
		FrameMs:     doc.FrameIntervalMS,
		KillsScore:  len(doc.ZoneStates) == 0,
		Roster:      rosterOf(doc.Roster),
		Tracks:      tracksOf(doc.Tracks),
		TeamScores:  teamScoresOf(doc.ScoreTimeline),
		TargetScore: targetOf(doc.ScoreTimeline),
		Counters:    countersOf(doc.ScoreTimeline),
		// Le calque de score est daté depuis l'horloge du film : sans origine résolue, ses paliers sont décalés
		// d'un écart inconnu (garde du web, lib/replay/scoreTimeline : filmClockTrusted).
		ScoreUntrusted: doc.Coverage != nil && !doc.Coverage.OriginResolved && doc.OriginMs == nil,
	}
	if doc.OriginMs != nil && doc.T0FilmMs != nil {
		in.ClockOffsetMs = *doc.OriginMs - *doc.T0FilmMs
	}
	botTeams := botTeamsOf(doc.Roster)
	for _, e := range doc.Eliminations {
		in.Eliminations = append(in.Eliminations, detector.Elimination{
			T: e.T, Killer: e.XUID, Victim: e.Victim, Headshot: e.Headshot != nil && *e.Headshot,
			BotTeam: botKillerTeam(e, botTeams),
		})
	}
	for _, m := range doc.Medals {
		if f := medalFlags(m.Name); f != 0 {
			in.Medals = append(in.Medals, detector.Medal{T: m.T, XUID: m.XUID, Name: m.Name, Flags: f})
		}
	}
	for _, s := range doc.ScoreActions {
		if k := objectiveKinds[s.Name]; k != detector.ObjectiveNone && s.XUID != "" {
			in.ScoreActions = append(in.ScoreActions, detector.ScoreAction{T: s.T, XUID: s.XUID, Kind: k})
		}
	}
	for _, v := range doc.Vitals {
		in.Vitals = append(in.Vitals, detector.Vital{T: v.T, Slot: v.Slot, Sh: v.Sh, Hp: v.Hp})
	}
	for _, c := range doc.RoundClock {
		in.Clock = append(in.Clock, detector.ClockSample{T: c.T, Left: c.Left, Limit: c.Limit})
	}
	readShots(&in, doc, roles)
	return in
}

// readShots range les tirs touchés et la table des armes de précision.
func readShots(in *detector.Input, doc *replay.ReplayDocument, roles func(string) string) {
	in.PrecisionWeapons = map[string]bool{}
	note := func(id string) {
		if id == "" {
			return
		}
		if _, seen := in.PrecisionWeapons[id]; !seen {
			in.PrecisionWeapons[id] = roles != nil && roles(id) == weaponRolePrecision
		}
	}
	for _, d := range doc.Damage {
		in.Damage = append(in.Damage, detector.Damage{T: d.T, By: d.By, Slot: d.Slot, Weapon: d.Weapon})
		note(d.Weapon)
	}
	for _, h := range doc.Hits {
		in.Hits = append(in.Hits, detector.Hit{T: h.T, Shooter: h.Shooter, Victim: h.Victim, Weapon: h.Weapon})
		note(h.Weapon)
	}
}

// rosterOf range les joueurs nommés du film ; un bot n'a pas de xuid et n'est pas rendu.
func rosterOf(roster []replay.RosterEntry) []detector.Participant {
	out := make([]detector.Participant, 0, len(roster))
	for _, r := range roster {
		if r.XUID == "" {
			continue
		}
		p := detector.Participant{XUID: r.XUID, Team: r.Team}
		for _, iv := range r.Presence {
			if iv.To >= iv.From {
				p.Presence = append(p.Presence, detector.Interval{From: iv.From, To: iv.To})
			}
		}
		out = append(out, p)
	}
	return out
}

// tracksOf range les vies : la borne d'une vie est son image de début et de fin, à défaut ses premier et
// dernier points.
func tracksOf(tracks []replay.Track) []detector.Track {
	out := make([]detector.Track, 0, len(tracks))
	for _, t := range tracks {
		tr := detector.Track{Slot: t.Slot, Team: t.Team, XUID: t.XUID, Start: t.StartFrame, End: t.EndFrame}
		tr.Points = make([]detector.Point, 0, len(t.Points))
		for _, p := range t.Points {
			tr.Points = append(tr.Points, detector.Point{T: p.T, X: p.X, Y: p.Y, Z: p.Z, Sh: p.Sh, Hp: p.Hp})
		}
		if n := len(tr.Points); n > 0 {
			if tr.Start == 0 {
				tr.Start = tr.Points[0].T
			}
			if tr.End == 0 {
				tr.End = tr.Points[n-1].T
			}
		}
		out = append(out, tr)
	}
	return out
}

// teamScoresOf range le score cumulé de chaque camp nommé ; une série sans camp ne se rattache à rien.
func teamScoresOf(tl *replay.ScoreTimeline) []detector.TeamScore {
	if tl == nil {
		return nil
	}
	out := make([]detector.TeamScore, 0, len(tl.Teams))
	for _, t := range tl.Teams {
		if t.TeamID == nil {
			continue
		}
		ts := detector.TeamScore{Team: *t.TeamID, Ticks: make([]leadshare.Tick, 0, len(t.Total))}
		for _, p := range t.Total {
			ts.Ticks = append(ts.Ticks, leadshare.Tick{Frame: p.T, Value: p.V})
		}
		out = append(out, ts)
	}
	return out
}

// botTeamsOf range le camp de chaque bot du roster, par son index de joueur dans le film.
func botTeamsOf(roster []replay.RosterEntry) map[int]int {
	out := map[int]int{}
	for _, r := range roster {
		if r.Bot && r.Team != nil {
			out[r.FilmIndex] = *r.Team
		}
	}
	return out
}

// botKillerTeam rend le camp du tueur d'une élimination quand c'est un bot ; nil pour un tueur humain ou un bot
// que le roster ne place pas.
func botKillerTeam(e replay.Elimination, botTeams map[int]int) *int {
	if e.XUID != "" || e.Place == nil {
		return nil
	}
	team, ok := botTeams[*e.Place]
	if !ok {
		return nil
	}
	return &team
}

// countersOf range les compteurs cumulés (éliminations, morts, assistances) des joueurs que le calque de score publie.
func countersOf(tl *replay.ScoreTimeline) []detector.PlayerCounters {
	if tl == nil {
		return nil
	}
	ticks := func(s replay.ScoreSeries) []leadshare.Tick {
		out := make([]leadshare.Tick, 0, len(s.Total))
		for _, p := range s.Total {
			out = append(out, leadshare.Tick{Frame: p.T, Value: p.V})
		}
		return out
	}
	out := make([]detector.PlayerCounters, 0, len(tl.Players))
	for _, p := range tl.Players {
		if p.XUID == "" {
			continue
		}
		out = append(out, detector.PlayerCounters{
			XUID: p.XUID, Kills: ticks(p.Kills), Deaths: ticks(p.Deaths), Assists: ticks(p.Assists),
		})
	}
	return out
}

func targetOf(tl *replay.ScoreTimeline) int {
	if tl == nil || tl.TargetScore == nil {
		return 0
	}
	return *tl.TargetScore
}
