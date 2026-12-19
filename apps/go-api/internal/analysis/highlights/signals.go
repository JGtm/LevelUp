package highlights

// signals.go — CE QU'UN ENCHAÎNEMENT PORTE, et la note qui en sort.

// signalInfo associe un signal à la nature qu'il désigne ; l'ordre de [signalOrder] est celui de la force
// décroissante : le premier signal porté donne sa nature au moment.
type signalInfo struct {
	signal Signal
	kind   Kind
}

// signalOrder range les signaux de moment par force décroissante : clutch ; série, geste d'adresse, tir à
// 50 m ; médaille d'objectif, fin de temps, fin serrée ; précision, tir à 30 m.
var signalOrder = []signalInfo{
	{SignalClutch, KindClutch},
	{SignalSeries, KindSeries},
	{SignalGesture, KindGesture},
	{SignalLongShotFar, KindLongShot},
	{SignalObjectiveMedal, KindObjective},
	{SignalEndOfTime, KindEndOfTime},
	{SignalTightFinish, KindTightFinish},
	{SignalPrecision, KindPrecision},
	{SignalLongShot, KindLongShot},
}

// chainFacts : ce que l'enchaînement porte, avant toute note.
type chainFacts struct {
	kills      int
	maxDist    float64
	precision  bool
	shieldZero bool
	securing   bool
	medals     MedalFlags
	clutch     bool
	tight      bool
	endOfTime  bool
	veryTight  bool
}

// evaluation est un enchaînement noté.
type evaluation struct {
	signals []Signal
	kind    Kind
	score   float64
	kills   int
}

// evaluate lit un enchaînement et le note. Faux : il ne porte aucun signal de moment.
func (m *matchCtx) evaluate(xuid string, team int, c chain) (evaluation, bool) {
	f := m.factsOf(xuid, team, c)
	have := map[Signal]bool{
		SignalClutch:         f.clutch,
		SignalSeries:         f.kills >= 2,
		SignalGesture:        f.medals&MedalGesture != 0,
		SignalLongShotFar:    f.maxDist >= m.p.LongShotFarM,
		SignalObjectiveMedal: f.medals&MedalObjective != 0,
		SignalEndOfTime:      f.endOfTime,
		SignalTightFinish:    f.tight && !f.clutch, // un clutch est déjà une fin serrée
		SignalPrecision:      f.precision || f.medals&MedalPrecision != 0,
		SignalLongShot:       f.maxDist >= m.p.LongShotM && f.maxDist < m.p.LongShotFarM,
	}
	ev := evaluation{kills: f.kills}
	for _, info := range signalOrder {
		if !have[info.signal] {
			continue
		}
		if ev.kind == "" {
			ev.kind = info.kind
		}
		ev.signals = append(ev.signals, info.signal)
		ev.score += m.weightOf(info.signal, f.kills)
	}
	if ev.kind == "" {
		return evaluation{}, false
	}
	if f.shieldZero && (f.kills >= 2 || f.securing) {
		ev.signals = append(ev.signals, SignalShieldZeroCombo)
		ev.score += m.p.Weights.ShieldZeroCombo
	}
	if f.veryTight {
		ev.signals = append(ev.signals, SignalTightGap)
		ev.score += m.p.Weights.TightGap
	}
	return ev, true
}

// weightOf rend ce qu'un signal de moment ajoute à la note.
func (m *matchCtx) weightOf(s Signal, kills int) float64 {
	w := m.p.Weights
	switch s {
	case SignalClutch:
		return w.Clutch
	case SignalSeries:
		return w.SeriesBase + w.SeriesPerExtraKill*float64(min(max(kills-2, 0), w.SeriesMaxExtraKills))
	case SignalGesture:
		return w.Gesture
	case SignalLongShotFar:
		return w.LongShot50
	case SignalObjectiveMedal:
		return w.ObjectiveGesture
	case SignalEndOfTime:
		return w.EndOfTime
	case SignalTightFinish:
		return w.TightFinish
	case SignalPrecision:
		return w.Precision
	case SignalLongShot:
		return w.LongShot30
	}
	return 0
}

// factsOf lit les faits d'un enchaînement.
func (m *matchCtx) factsOf(xuid string, team int, c chain) chainFacts {
	var f chainFacts
	for _, a := range c {
		m.addActFacts(&f, team, a)
	}
	f.medals = m.medalsOf(xuid, c)
	f.veryTight = m.gapWithin(team, c.first()-1, m.p.TightGapRatio)
	return f
}

// addActFacts ajoute à `f` ce que porte UN acte.
func (m *matchCtx) addActFacts(f *chainFacts, team int, a act) {
	if a.kind == actKill {
		f.kills++
		f.maxDist = max(f.maxDist, a.distanceM)
		f.precision = f.precision || a.precision
		f.shieldZero = f.shieldZero || a.shieldZero
	} else if securing(a.objective) {
		f.securing = true
	}
	step, scored := m.scoreStep(team, a)
	inEnd := m.inEnd(a)
	if scored && inEnd && m.gapWithin(team, a.frame-1, m.p.TightFinishGapRatio) {
		f.tight = true
		f.clutch = f.clutch || m.decisive(team, step)
	}
	if m.endOfTimeAct(a, scored) {
		f.endOfTime = true
	}
}

// securing dit si l'acte d'objectif sécurise ou marque : une zone prise ou sécurisée, un drapeau capturé.
func securing(k ObjectiveKind) bool {
	return k == ObjectiveZoneTake || k == ObjectiveZoneSecure || k == ObjectiveFlagCapture
}

// notable dit si l'acte d'objectif vaut à lui seul en fin de temps.
func notable(k ObjectiveKind) bool {
	switch k {
	case ObjectiveFlagCapture, ObjectiveFlagReturn, ObjectiveCarrierKill, ObjectiveVehicleDestroy:
		return true
	}
	return false
}

// medalsOf réunit les classes des médailles de `xuid` qui tombent de MedalBeforeS avant le premier acte à
// MedalAfterS après le dernier.
func (m *matchCtx) medalsOf(xuid string, c chain) MedalFlags {
	from := c.first() - m.frames(m.p.MedalBeforeS)
	to := c.last() + m.frames(m.p.MedalAfterS)
	var out MedalFlags
	for _, md := range m.in.Medals {
		if md.XUID == xuid && md.T >= from && md.T <= to {
			out |= md.Flags
		}
	}
	return out
}

// step : le score d'un camp juste avant et juste après un acte.
type step struct {
	beforeMine, beforeTheirs int
	afterMine, afterTheirs   int
}

// scoreStep rend l'effet d'un acte sur le score de `team` ; faux quand l'acte ne marque pas. Une
// élimination ne marque que dans un mode où elle compte ([Input.KillsScore]) ; un acte d'objectif, que si
// c'est une capture de drapeau.
func (m *matchCtx) scoreStep(team int, a act) (step, bool) {
	if !m.hasTeam(team) {
		return step{}, false
	}
	scoring := (a.kind == actKill && m.in.KillsScore) || (a.kind == actObjective && a.objective == ObjectiveFlagCapture)
	if !scoring {
		return step{}, false
	}
	var s step
	s.beforeMine, s.beforeTheirs = m.score(team, a.frame-1)
	s.afterMine, s.afterTheirs = m.score(team, a.frame+m.frames(m.p.ScoreAfterS))
	return s, s.afterMine > s.beforeMine
}

// inEnd dit si l'acte tombe dans la fin de partie : à EndWindowS ou moins de la dernière image du match,
// mesurée depuis l'acte plus sa marge d'après. Sans fin connue, jamais.
func (m *matchCtx) inEnd(a act) bool {
	if m.endFrame <= 0 {
		return false
	}
	return m.endFrame-(a.frame+m.frames(m.p.PostMarginS)) <= m.frames(m.p.EndWindowS)
}

// gapWithin dit si l'écart de score de `team` à l'image `frame` est d'au plus `ratio` de l'objectif.
func (m *matchCtx) gapWithin(team, frame int, ratio float64) bool {
	if m.target <= 0 || len(m.in.TeamScores) < 2 || !m.hasTeam(team) {
		return false
	}
	mine, theirs := m.score(team, frame)
	return float64(abs(mine-theirs)) <= ratio*float64(m.target)
}

// decisive dit si l'acte qui marque égalise, prend l'avantage, ou marque le dernier point d'une victoire.
func (m *matchCtx) decisive(team int, s step) bool {
	takesLead := s.beforeMine <= s.beforeTheirs && s.afterMine > s.afterTheirs
	equalises := s.beforeMine < s.beforeTheirs && s.afterMine == s.afterTheirs
	final, other := m.finalOf(team)
	winningPoint := final > other && s.afterMine > s.afterTheirs && s.afterMine == final
	return takesLead || equalises || winningPoint
}

// endOfTimeAct dit si l'acte tombe dans la dernière minute du temps réglementaire, ou après (prolongation),
// et qu'il est un acte d'objectif notable ou un acte qui marque.
func (m *matchCtx) endOfTimeAct(a act, scored bool) bool {
	if m.regEnd < 0 || a.frame < m.regEnd-m.frames(m.p.EndOfTimeWindowS) {
		return false
	}
	return scored || (a.kind == actObjective && notable(a.objective))
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
