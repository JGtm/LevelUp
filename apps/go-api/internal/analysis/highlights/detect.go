package highlights

import (
	"slices"
	"sort"
)

// detect.go — LE POINT D'ENTRÉE : un classement de moments par joueur nommé du film.

// Detect rend, pour chaque joueur nommé du film (roster et vies), ses moments : de 0 à p.MaxMoments, du
// mieux noté au moins bien noté, sans remplissage. Les joueurs sont triés par xuid ; un joueur sans moment
// est rendu avec une liste vide (il a été lu, et n'a rien de notable). Les bots, sans xuid, n'ont pas de
// moments.
func Detect(in Input, p Params) []PlayerMoments {
	m := newMatchCtx(in, p)
	xuids := m.players()
	out := make([]PlayerMoments, 0, len(xuids))
	for _, x := range xuids {
		out = append(out, PlayerMoments{XUID: x, Moments: m.momentsOf(x)})
	}
	return out
}

// players rend les xuid nommés du film, triés et sans doublon.
func (m *matchCtx) players() []string {
	seen := map[string]bool{}
	for x := range m.present {
		seen[x] = true
	}
	for x := range m.tracks {
		seen[x] = true
	}
	out := make([]string, 0, len(seen))
	for x := range seen {
		out = append(out, x)
	}
	sort.Strings(out)
	return out
}

// candidate est un enchaînement noté et borné, ou la fusion de plusieurs.
type candidate struct {
	// first : l'image du premier acte ; ev : ce que le moment porte ; start, end : sa fenêtre.
	first      int
	ev         evaluation
	start, end int
	// acts : les actes du moment, par image croissante.
	acts []act
}

// momentsOf rend les moments d'un joueur.
func (m *matchCtx) momentsOf(xuid string) []Moment {
	team, known := m.teamOf[xuid]
	if !known {
		team = -1
	}
	var cands []candidate
	for _, c := range m.chains(xuid, m.actsOf(xuid)) {
		ev, ok := m.evaluate(xuid, team, c)
		if !ok {
			continue
		}
		start, end := m.bounds(xuid, c)
		cands = append(cands, candidate{first: c.first(), ev: ev, start: start, end: end, acts: c})
	}
	kept := m.pick(m.merge(cands))
	out := make([]Moment, 0, len(kept))
	for i, cd := range kept {
		out = append(out, m.moment(xuid, i+1, cd))
	}
	return out
}

// merge fusionne les candidats voisins, pris dans l'ordre du temps : deux moments dont les débuts sont à moins
// de MinSpacingS, ou dont les fenêtres se chevauchent, n'en font qu'un, tant que la fenêtre fusionnée dure au
// plus MaxMergedS. Au-delà, la coupure est gardée : les deux restent. La fusion se poursuit de proche en proche.
func (m *matchCtx) merge(cands []candidate) []candidate {
	slices.SortStableFunc(cands, func(a, b candidate) int { return a.first - b.first })
	spacing, longest := m.frames(m.p.MinSpacingS), m.frames(m.p.MaxMergedS)
	var out []candidate
	for _, cd := range cands {
		if n := len(out); n > 0 && touching(out[n-1], cd, spacing) && max(out[n-1].end, cd.end)-out[n-1].start <= longest {
			out[n-1] = m.fuse(out[n-1], cd)
			continue
		}
		out = append(out, cd)
	}
	return out
}

// touching dit si deux candidats se touchent : débuts proches, ou fenêtres qui se chevauchent.
func touching(a, b candidate, spacing int) bool {
	return abs(a.first-b.first) < spacing || (a.start <= b.end && b.start <= a.end)
}

// fuse réunit deux candidats : début du premier, fin du dernier, signaux réunis dans l'ordre de force, nature
// du plus fort, note la plus haute plus le bonus de fusion. `a` précède `b`.
func (m *matchCtx) fuse(a, b candidate) candidate {
	signals := slices.Clone(a.ev.signals)
	for _, s := range b.ev.signals {
		if !slices.Contains(signals, s) {
			signals = append(signals, s)
		}
	}
	rank := func(s Signal) int {
		for i, info := range signalOrder {
			if info.signal == s {
				return i
			}
		}
		return len(signalOrder) // combinaisons et départage : après les signaux de moment
	}
	slices.SortStableFunc(signals, func(x, y Signal) int { return rank(x) - rank(y) })
	kind := a.ev.kind
	if len(signals) > 0 && rank(signals[0]) < len(signalOrder) {
		kind = signalOrder[rank(signals[0])].kind
	}
	return candidate{
		first: min(a.first, b.first),
		start: min(a.start, b.start),
		end:   max(a.end, b.end),
		acts:  mergeActs(a.acts, b.acts),
		ev: evaluation{
			signals: signals, kind: kind, kills: a.ev.kills + b.ev.kills,
			score: max(a.ev.score, b.ev.score) + m.p.Weights.MergeBonus,
		},
	}
}

// pick garde les meilleurs candidats : par note décroissante (à égalité, le plus ancien), au plus MaxMoments.
func (m *matchCtx) pick(cands []candidate) []candidate {
	slices.SortStableFunc(cands, func(a, b candidate) int {
		switch {
		case a.ev.score != b.ev.score:
			if a.ev.score > b.ev.score {
				return -1
			}
			return 1
		default:
			return a.first - b.first
		}
	})
	return cands[:min(len(cands), m.p.MaxMoments)]
}

// bounds rend la fenêtre d'un enchaînement, en images : la marge avant le premier acte, sans remonter
// avant le début de la vie, et la marge après le dernier, coupée à la mort du joueur et à son départ.
func (m *matchCtx) bounds(xuid string, c chain) (start, end int) {
	start = max(c.first()-m.frames(m.p.PreMarginS), 0)
	end = c.last() + m.frames(m.p.PostMarginS)
	if tr := m.trackAt(xuid, c.first(), m.p.KillerTrackToleranceFrames); tr != nil {
		start = max(start, tr.Start)
	}
	if d := m.nextDeath(xuid, c.last()); d >= 0 {
		end = min(end, d)
	}
	if left, ok := m.presenceEnd(xuid); ok && left >= c.last() {
		end = min(end, left)
	}
	return start, max(end, c.last())
}

// nextDeath rend l'image de la première mort de `xuid` après `frame` ; -1 s'il n'en a plus.
func (m *matchCtx) nextDeath(xuid string, frame int) int {
	d := m.deaths[xuid]
	if i := sort.SearchInts(d, frame+1); i < len(d) {
		return d[i]
	}
	return -1
}

// moment construit le moment rangé : sa fenêtre, ses signaux, son identité et ses actes.
func (m *matchCtx) moment(xuid string, rank int, cd candidate) Moment {
	team, known := m.teamOf[xuid]
	if !known {
		team = -1
	}
	anchor := anchorFrame(cd.acts)
	return Moment{
		ID:          MomentID(m.in.MatchID, xuid, m.anchorSecond(cd.acts)),
		AnchorFrame: &anchor,
		Rank:        rank,
		Kind:        cd.ev.kind,
		Signals:     cd.ev.signals,
		Score:       cd.ev.score,
		StartMs:     m.clockMs(cd.start),
		EndMs:       m.clockMs(cd.end),
		StartFrame:  cd.start,
		EndFrame:    cd.end,
		FocusFrame:  cd.first,
		Kills:       cd.ev.kills,
		Acts:        m.momentActs(xuid, cd.acts),
		Instant:     m.instantAt(xuid, team, cd.start),
	}
}
