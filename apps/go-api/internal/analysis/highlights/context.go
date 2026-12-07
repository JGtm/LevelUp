package highlights

import (
	"math"
	"slices"
	"sort"

	"levelup/go-api/internal/analysis/gameunits"
	"levelup/go-api/internal/analysis/leadshare"
)

// context.go — LE MATCH INDEXÉ : ce que les règles interrogent sans reparcourir l'entrée.

// defaultFrameMs : le pas du document quand il ne le dit pas.
const defaultFrameMs = 33

// FrameStepMs rend le pas, en millisecondes, que le détecteur applique à un document dont `frameMs` est le pas
// déclaré (0 ou moins : le pas par défaut). Les bornes en images d'un moment se convertissent avec lui.
func FrameStepMs(frameMs int) int {
	if frameMs <= 0 {
		return defaultFrameMs
	}
	return frameMs
}

// matchCtx est l'entrée indexée d'un match, pour une exécution.
type matchCtx struct {
	in      Input
	p       Params
	frameMs int

	teamOf  map[string]int      // camp connu de chaque xuid (roster, puis vies)
	tracks  map[string][]*Track // vies par xuid, dans l'ordre du document
	slots   map[string]map[uint32]bool
	deaths  map[string][]int   // images des morts de chaque xuid, croissantes
	vitals  map[uint32][]Vital // par slot, croissant
	damage  []Damage           // croissant
	hits    []Hit              // croissant
	present map[string][]Interval

	resets     []int // images où une manche (ou la prolongation) s'ouvre
	regEnd     int   // image où l'horloge atteint zéro ; -1 = pas de fin chronométrée
	endFrame   int   // dernière image du match (horloge ou score)
	target     int
	finalScore map[int]int // score final de chaque camp

	counters map[string]PlayerCounters // compteurs du calque de score, par xuid (vide si l'horloge n'est pas recalée)
	fragLead []leadshare.State         // course aux frags des camps : un état par changement de meneur
	clock    []ClockSample             // lectures de l'horloge de manche, croissantes
}

func newMatchCtx(in Input, p Params) *matchCtx {
	m := &matchCtx{in: in, p: p, frameMs: FrameStepMs(in.FrameMs), regEnd: -1}
	m.indexPlayers()
	m.indexShots()
	m.indexScore()
	m.indexClock()
	m.indexInstant()
	return m
}

// frames convertit des secondes en images, comme le détecteur de mesure (arrondi au plus proche).
func (m *matchCtx) frames(seconds float64) int {
	return int(math.Round(seconds * 1000 / float64(m.frameMs)))
}

// clockMs : l'horloge du match, en millisecondes, d'une image.
func (m *matchCtx) clockMs(frame int) int64 {
	return int64(frame)*int64(m.frameMs) + m.in.ClockOffsetMs
}

func (m *matchCtx) indexPlayers() {
	m.teamOf = map[string]int{}
	m.tracks = map[string][]*Track{}
	m.slots = map[string]map[uint32]bool{}
	m.deaths = map[string][]int{}
	m.present = map[string][]Interval{}
	for _, r := range m.in.Roster {
		if r.XUID == "" {
			continue
		}
		if r.Team != nil && *r.Team >= 0 {
			m.teamOf[r.XUID] = *r.Team
		}
		m.present[r.XUID] = append(m.present[r.XUID], r.Presence...)
	}
	m.in.Tracks = slices.Clone(m.in.Tracks) // l'entrée de l'appelant n'est jamais modifiée
	for i := range m.in.Tracks {
		t := &m.in.Tracks[i]
		if !slices.IsSortedFunc(t.Points, func(a, b Point) int { return a.T - b.T }) {
			t.Points = slices.SortedFunc(slices.Values(t.Points), func(a, b Point) int { return a.T - b.T })
		}
		if t.XUID == "" {
			continue
		}
		m.tracks[t.XUID] = append(m.tracks[t.XUID], t)
		if m.slots[t.XUID] == nil {
			m.slots[t.XUID] = map[uint32]bool{}
		}
		m.slots[t.XUID][t.Slot] = true
		if _, ok := m.teamOf[t.XUID]; !ok {
			m.teamOf[t.XUID] = t.Team
		}
	}
	for _, e := range m.in.Eliminations {
		if e.Victim != "" {
			m.deaths[e.Victim] = append(m.deaths[e.Victim], e.T)
		}
	}
	for _, d := range m.deaths {
		sort.Ints(d)
	}
}

func (m *matchCtx) indexShots() {
	m.vitals = map[uint32][]Vital{}
	for _, v := range m.in.Vitals {
		m.vitals[v.Slot] = append(m.vitals[v.Slot], v)
	}
	for _, s := range m.vitals {
		slices.SortFunc(s, func(a, b Vital) int { return a.T - b.T })
	}
	m.damage = slices.Clone(m.in.Damage)
	slices.SortFunc(m.damage, func(a, b Damage) int { return a.T - b.T })
	m.hits = slices.Clone(m.in.Hits)
	slices.SortFunc(m.hits, func(a, b Hit) int { return a.T - b.T })
}

// indexScore range le score final de chaque camp, l'objectif et la dernière image du score.
func (m *matchCtx) indexScore() {
	m.finalScore = map[int]int{}
	m.target = m.in.TargetScore
	for _, ts := range m.in.TeamScores {
		if n := len(ts.Ticks); n > 0 {
			m.finalScore[ts.Team] = ts.Ticks[n-1].Value
			if !m.in.ScoreUntrusted {
				m.endFrame = max(m.endFrame, ts.Ticks[n-1].Frame)
			}
		}
	}
	if m.target <= 0 {
		for _, v := range m.finalScore {
			m.target = max(m.target, v)
		}
	}
}

// countsDown dit si l'échantillon est celui d'une horloge à limite, dont le temps restant décroît. Sans limite
// (modes à zones), `Left` compte le temps ÉCOULÉ : il monte en permanence et n'ouvre aucune manche.
func countsDown(s ClockSample) bool { return s.Limit > 0 }

// indexClock lit l'horloge : la fin du temps réglementaire (première image où le temps restant tombe à
// zéro sur une horloge à limite), les ouvertures de manche (saut vers le haut du temps restant) et la
// dernière image de l'horloge.
func (m *matchCtx) indexClock() {
	clock := slices.Clone(m.in.Clock)
	slices.SortFunc(clock, func(a, b ClockSample) int { return a.T - b.T })
	m.clock = clock
	for i, s := range clock {
		m.endFrame = max(m.endFrame, s.T)
		if m.regEnd < 0 && s.Limit > 0 && s.Left <= m.p.RegulationEndLeftS {
			m.regEnd = s.T
		}
		if i > 0 && countsDown(s) && countsDown(clock[i-1]) && s.Left > clock[i-1].Left+m.p.RoundResetJumpS {
			m.resets = append(m.resets, s.T)
		}
	}
}

// score rend le score de `team` et le meilleur score des autres camps à l'image `frame`
// (analysis/leadshare : le palier tenu).
func (m *matchCtx) score(team, frame int) (mine, theirs int) {
	for _, ts := range m.in.TeamScores {
		v := leadshare.ScoreAt(ts.Ticks, frame)
		if ts.Team == team {
			mine = v
		} else {
			theirs = max(theirs, v)
		}
	}
	return mine, theirs
}

// finalOf rend le score final de `team` et le meilleur score final des autres.
func (m *matchCtx) finalOf(team int) (mine, theirs int) {
	for t, v := range m.finalScore {
		if t == team {
			mine = v
		} else {
			theirs = max(theirs, v)
		}
	}
	return mine, theirs
}

// trackAt rend la première vie de `xuid` qui contient l'image `t`, à `tol` images près.
func (m *matchCtx) trackAt(xuid string, t, tol int) *Track {
	for _, tr := range m.tracks[xuid] {
		if t >= tr.Start-tol && t <= tr.End+tol {
			return tr
		}
	}
	return nil
}

// lastBefore rend l'indice du dernier point d'une vie à l'image `t` ou avant ; -1 s'il n'y en a pas.
func lastBefore(points []Point, t int) int {
	return sort.Search(len(points), func(i int) bool { return points[i].T > t }) - 1
}

// pointAt rend la dernière position connue de la vie à l'image `t`, tant qu'elle n'a pas plus de
// KillerPointMaxAgeFrames.
func (m *matchCtx) pointAt(tr *Track, t int) *Point {
	if tr == nil {
		return nil
	}
	i := lastBefore(tr.Points, t)
	if i < 0 || t-tr.Points[i].T > m.p.KillerPointMaxAgeFrames {
		return nil
	}
	return &tr.Points[i]
}

// distanceM rend la distance en mètres entre deux positions du monde (unités du jeu).
func distanceM(a, b *Point) float64 {
	dx, dy, dz := float64(a.X-b.X), float64(a.Y-b.Y), float64(a.Z-b.Z)
	return gameunits.UnitsToMeters(math.Sqrt(dx*dx + dy*dy + dz*dz))
}

// diedBetween dit si `xuid` est mort strictement entre les images a et b.
func (m *matchCtx) diedBetween(xuid string, a, b int) bool {
	d := m.deaths[xuid]
	i := sort.SearchInts(d, a+1)
	return i < len(d) && d[i] < b
}

// resetBetween dit si une manche s'ouvre dans ]a, b].
func (m *matchCtx) resetBetween(a, b int) bool {
	for _, r := range m.resets {
		if r > a && r <= b {
			return true
		}
	}
	return false
}

// presenceEnd rend la dernière image de présence de `xuid` ; faux quand le roster ne la dit pas.
func (m *matchCtx) presenceEnd(xuid string) (int, bool) {
	iv := m.present[xuid]
	if len(iv) == 0 {
		return 0, false
	}
	end := iv[0].To
	for _, i := range iv[1:] {
		end = max(end, i.To)
	}
	return end, true
}

// hasTeam dit si le score de `team` est publié et se lit : sans lui, ou sur un calque de score non fiable
// ([Input.ScoreUntrusted]), aucune lecture de score ne le concerne. C'est la garde commune du clutch, de la
// fin serrée, de la fin de temps marquée et de l'écart très serré.
func (m *matchCtx) hasTeam(team int) bool {
	if m.in.ScoreUntrusted {
		return false
	}
	return slices.ContainsFunc(m.in.TeamScores, func(ts TeamScore) bool { return ts.Team == team })
}
