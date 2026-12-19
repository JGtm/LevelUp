package highlights

import (
	"slices"
	"sort"
)

// acts.go — LES ACTES D'UN JOUEUR : ses éliminations (distance, arme, bouclier) et ses actes d'objectif,
// puis leur regroupement en enchaînements.

type actKind uint8

const (
	actKill actKind = iota
	actObjective
)

// act est un acte d'un joueur, avec ce que les règles en lisent.
type act struct {
	frame int
	kind  actKind
	// value : sa valeur pour le regroupement (Params.ActValues).
	value int
	// distanceM : la distance au moment du coup ; 0 quand elle n'est pas mesurable (victime non nommée,
	// position inconnue). Jamais lue comme un tir proche.
	distanceM float64
	precision bool // arme de précision
	// weapon : l'identifiant d'arme du film, "" quand il n'est pas lu ; victim : le xuid de la victime, "" quand
	// le film ne la nomme pas.
	weapon, victim string
	shieldZero     bool
	objective      ObjectiveKind
}

// actsOf rend les actes de `xuid`, du plus ancien au plus récent.
func (m *matchCtx) actsOf(xuid string) []act {
	var out []act
	for _, e := range m.in.Eliminations {
		if a, ok := m.killAct(xuid, e); ok {
			out = append(out, a)
		}
	}
	for _, s := range m.in.ScoreActions {
		if s.XUID == xuid && s.Kind != ObjectiveNone {
			out = append(out, act{frame: s.T, kind: actObjective, objective: s.Kind, value: m.objectiveValue(s.Kind)})
		}
	}
	slices.SortStableFunc(out, func(a, b act) int { return a.frame - b.frame })
	return out
}

// killAct rend l'acte d'une élimination de `xuid` ; faux quand elle n'est pas la sienne, que c'est un
// suicide, ou que la victime est de son camp.
func (m *matchCtx) killAct(xuid string, e Elimination) (act, bool) {
	if e.Killer != xuid || e.Victim == xuid {
		return act{}, false
	}
	if e.Victim != "" {
		tk, okK := m.teamOf[xuid]
		tv, okV := m.teamOf[e.Victim]
		if okK && okV && tk == tv {
			return act{}, false
		}
	}
	a := act{frame: e.T, kind: actKill, victim: e.Victim}
	killerTrack := m.trackAt(xuid, e.T, m.p.KillerTrackToleranceFrames)
	m.readShot(&a, xuid, e, killerTrack)
	m.readShield(&a, killerTrack, e.T)
	a.value = m.killValue(a, e)
	return a, true
}

// readShot lit la distance et l'arme d'une élimination. Victime non nommée : ni l'une ni l'autre.
func (m *matchCtx) readShot(a *act, xuid string, e Elimination, killerTrack *Track) {
	if e.Victim == "" {
		return
	}
	victimTrack := m.trackAt(e.Victim, e.T, m.p.VictimTrackToleranceFrames)
	if pa, pv := m.pointAt(killerTrack, e.T), m.pointAt(victimTrack, e.T); pa != nil && pv != nil {
		a.distanceM = distanceM(pa, pv)
	}
	if w := m.weaponOf(xuid, e.Victim, e.T); w != "" {
		a.weapon = w
		a.precision = m.in.PrecisionWeapons[w]
	}
}

// weaponOf rend l'arme du dernier tir de `killer` sur `victim` dans WeaponWindowS avant `t` : d'abord
// les dégâts (lus par slot), puis les coups (lus par xuid) ; "" quand aucun tir n'est lu.
func (m *matchCtx) weaponOf(killer, victim string, t int) string {
	window := m.frames(m.p.WeaponWindowS)
	ks, vs := m.slots[killer], m.slots[victim]
	i := sort.Search(len(m.damage), func(i int) bool { return m.damage[i].T > t }) - 1
	for ; i >= 0 && t-m.damage[i].T <= window; i-- {
		if d := m.damage[i]; ks[d.By] && vs[d.Slot] && d.Weapon != "" {
			return d.Weapon
		}
	}
	j := sort.Search(len(m.hits), func(i int) bool { return m.hits[i].T > t }) - 1
	for ; j >= 0 && t-m.hits[j].T <= window; j-- {
		if h := m.hits[j]; h.Shooter == killer && h.Victim == victim && h.Weapon != "" {
			return h.Weapon
		}
	}
	return ""
}

// readShield pose `shieldZero` : le bouclier du tueur à l'image de l'élimination est à zéro. Un
// surbouclier n'est jamais une vie basse. La valeur vient des relevés par slot, à défaut des points de
// la vie (la dernière lecture tenue).
func (m *matchCtx) readShield(a *act, tr *Track, t int) {
	if tr == nil {
		return
	}
	sh, _, ok := m.vitalsAt(tr, t)
	a.shieldZero = ok && sh <= float32(m.p.ShieldZero)
}

// vitalsAt rend le bouclier et la santé de la vie à l'image `t`.
func (m *matchCtx) vitalsAt(tr *Track, t int) (sh, hp float32, ok bool) {
	if v := m.vitals[tr.Slot]; len(v) > 0 {
		if i := sort.Search(len(v), func(i int) bool { return v[i].T > t }) - 1; i >= 0 {
			return v[i].Sh, v[i].Hp, true
		}
	}
	var gotSh, gotHp bool
	for k := lastBefore(tr.Points, t); k >= 0 && (!gotSh || !gotHp); k-- {
		p := tr.Points[k]
		if !gotSh && p.Sh != nil {
			sh, gotSh = *p.Sh, true
		}
		if !gotHp && p.Hp != nil {
			hp, gotHp = *p.Hp, true
		}
	}
	return sh, hp, gotSh
}

// killValue : la valeur d'une élimination pour le regroupement.
func (m *matchCtx) killValue(a act, e Elimination) int {
	v := m.p.ActValues
	n := v.Kill
	switch {
	case a.distanceM >= v.FarterM:
		n += v.LongShotFarter
	case a.distanceM >= m.p.LongShotFarM:
		n += v.LongShotFar
	case a.distanceM >= m.p.LongShotM:
		n += v.LongShot
	}
	if e.Headshot {
		n += v.Headshot
	}
	if a.shieldZero {
		n += m.lowShieldValue(a, e)
	}
	return n
}

// lowShieldValue : un bouclier à zéro vaut plus quand la santé est basse aussi.
func (m *matchCtx) lowShieldValue(a act, e Elimination) int {
	tr := m.trackAt(e.Killer, a.frame, m.p.KillerTrackToleranceFrames)
	if tr != nil {
		if _, hp, ok := m.vitalsAt(tr, a.frame); ok && float64(hp) < m.p.LowHealth {
			return m.p.ActValues.LowShieldHP
		}
	}
	return m.p.ActValues.LowShield
}

// objectiveValue : la valeur d'un acte d'objectif.
func (m *matchCtx) objectiveValue(k ObjectiveKind) int {
	v := m.p.ActValues
	switch k {
	case ObjectiveFlagCapture:
		return v.FlagCapture
	case ObjectiveFlagReturn:
		return v.FlagReturn
	case ObjectiveCarrierKill:
		return v.CarrierKill
	case ObjectiveFlagSteal:
		return v.FlagSteal
	case ObjectiveZoneTake:
		return v.ZoneTake
	case ObjectiveZoneSecure:
		return v.ZoneSecure
	case ObjectiveVehicleDestroy:
		return v.VehicleDestroy
	case ObjectiveVehicleHijack:
		return v.VehicleHijack
	}
	return 0
}

// chain est un enchaînement d'actes d'un joueur, du premier au dernier.
type chain []act

func (c chain) first() int { return c[0].frame }
func (c chain) last() int  { return c[len(c)-1].frame }

// chains regroupe les actes en enchaînements (des tranches de `acts`, qui n'est pas copié). Un enchaînement se
// coupe quand le joueur meurt entre deux actes, quand une manche s'ouvre entre eux, ou quand l'écart dépasse
// l'écart toléré, que la valeur de l'acte précédent rallonge.
func (m *matchCtx) chains(xuid string, acts []act) []chain {
	var out []chain
	start := 0
	for i := 1; i <= len(acts); i++ {
		if i == len(acts) || m.breaks(xuid, acts[i-1], acts[i]) {
			if i > start {
				out = append(out, chain(acts[start:i]))
			}
			start = i
		}
	}
	return out
}

func (m *matchCtx) breaks(xuid string, prev, next act) bool {
	if m.diedBetween(xuid, prev.frame, next.frame) || m.resetBetween(prev.frame, next.frame) {
		return true
	}
	return next.frame-prev.frame > m.frames(m.gapS(prev.value))
}

// gapS : l'écart toléré après un acte de cette valeur, en secondes.
func (m *matchCtx) gapS(value int) float64 {
	gap := m.p.GapBaseS
	switch {
	case value >= m.p.ActValueHigh:
		gap *= m.p.GapExtendHigh
	case value >= m.p.ActValueMid:
		gap *= m.p.GapExtendMid
	}
	return min(gap, m.p.GapMaxS)
}
