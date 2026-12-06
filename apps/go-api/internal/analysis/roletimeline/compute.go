package roletimeline

import (
	"sort"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/analysis/leadshare"
	"levelup/go-api/internal/domain"
)

// Compute rend les rôles du match par tranche, ou la raison du refus. Un refus ne rend aucune
// tranche : jamais un « aucun rôle » qui se lirait comme une mesure.
func Compute(in Input) (Result, Reason) {
	humans := make([]Player, 0, len(in.Players))
	for _, p := range in.Players {
		if analysis.IsMVPCandidate(p.Final.XUID) {
			humans = append(humans, p)
		}
	}
	if len(humans) < 2 {
		return Result{}, ReasonTooFewPlayers
	}
	for _, p := range humans {
		if !p.Named {
			return Result{}, ReasonPlayersUnnamed
		}
	}
	window, r := leadshare.PlayedWindow(in.Clock)
	if r != leadshare.ReasonNone {
		return Result{}, Reason(r)
	}
	return measure(humans, window, int64(in.Clock.FrameIntervalMS)), ReasonNone
}

// measure découpe la partie jouée en tranches et calcule leurs rôles. step > 0 et fenêtre non vide
// (garantis par leadshare.PlayedWindow).
func measure(humans []Player, w leadshare.Window, step int64) Result {
	measured := w.EndMS - w.StartMS
	n := int((measured + SliceMS - 1) / SliceMS)
	endFrame := int(w.EndMS / step)
	refs := make([]lateRefs, len(humans))
	for i, p := range humans {
		refs[i] = lateEnds(p, endFrame)
	}
	times := make([]PlayerTime, len(humans))
	ranked := make([]bool, len(humans))
	for i, p := range humans {
		times[i].XUID = p.Final.XUID
	}
	res := Result{MeasuredMS: measured, Slices: make([]Slice, 0, n)}
	for k := range n {
		s := Slice{Index: k, StartMS: int64(k) * SliceMS, EndMS: min(int64(k+1)*SliceMS, measured)}
		rows := make([]domain.ScoreboardRaw, 0, len(humans))
		idx := make([]int, 0, len(humans))
		last := k == n-1
		frame := int((w.StartMS + s.EndMS) / step)
		for i, p := range humans {
			switch {
			case last:
				rows = append(rows, p.Final)
			case int64(p.JoinFrame)*step-w.StartMS < s.EndMS: // arrivé avant la fin de la tranche
				rows = append(rows, rowAt(p, frame, refs[i]))
			default:
				continue
			}
			idx = append(idx, i)
		}
		ext := analysis.ComputeMVPLVP(rows)
		s.MVPXUID, s.LVPXUID = ext.MVPXUID, ext.LVPXUID
		credit(times, ranked, humans, idx, s)
		res.Slices = append(res.Slices, s)
	}
	res.Players = times
	sort.Slice(res.Players, func(i, j int) bool { return res.Players[i].XUID < res.Players[j].XUID })
	res.Estimated = n > 1 && anyLate(humans)
	return res
}

// credit ajoute la durée de la tranche aux joueurs classés `idx` : temps classé, temps dans le rôle,
// et l'entrée au classement à leur première tranche.
func credit(times []PlayerTime, ranked []bool, humans []Player, idx []int, s Slice) {
	d := s.EndMS - s.StartMS
	for _, i := range idx {
		if !ranked[i] {
			ranked[i] = true
			times[i].JoinedMS = s.StartMS
		}
		times[i].RankedMS += d
		switch humans[i].Final.XUID {
		case s.MVPXUID:
			times[i].MVPMS += d
		case s.LVPXUID:
			times[i].LVPMS += d
		}
	}
}
