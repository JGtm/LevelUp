package highlights

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"slices"
	"sort"
	"strconv"
)

// moment_acts.go — CE QU'UN MOMENT MONTRE DE SES ACTES, ET CE QUI LE FAIT RECONNAÎTRE : la liste de ses
// actes, son identité, et le rapprochement d'une fenêtre (celle d'un clip rendu) avec un moment.

// momentIDBytes : le nombre d'octets de l'empreinte gardés dans l'identité d'un moment (16 caractères).
const momentIDBytes = 8

// MomentID rend l'identité d'un moment : une empreinte du match, du joueur et de la seconde de son acte
// d'ancrage, lue sur l'axe des images du document (donc insensible au coup d'envoi de l'horloge). Elle ne
// dépend ni du rang, ni de la note, ni des bornes : un recalcul qui garde le même acte d'ancrage garde
// l'identité, même si les marges, la note ou le classement changent.
func MomentID(matchID, xuid string, anchorSecond int) string {
	sum := sha256.Sum256([]byte(matchID + "|" + xuid + "|" + strconv.Itoa(anchorSecond)))
	return hex.EncodeToString(sum[:momentIDBytes])
}

// anchorFrame rend l'image de l'acte d'ancrage du moment : l'acte de plus grande valeur, le premier à égalité.
// `acts` est trié par image et n'est pas vide.
func anchorFrame(acts []act) int {
	anchor := acts[0]
	for _, a := range acts[1:] {
		if a.value > anchor.value {
			anchor = a
		}
	}
	return anchor.frame
}

// anchorSecond rend la seconde (sur l'axe des images du document, arrondie) de l'acte d'ancrage du moment.
func (m *matchCtx) anchorSecond(acts []act) int {
	return int(math.Round(float64(anchorFrame(acts)) * float64(m.frameMs) / 1000))
}

// mergeActs réunit les actes de deux moments fusionnés, par image croissante.
func mergeActs(a, b []act) []act {
	out := slices.Concat(a, b)
	slices.SortStableFunc(out, func(x, y act) int { return x.frame - y.frame })
	return out
}

// momentActs rend les actes d'un moment, avec les médailles de `xuid` qui tombent sur eux.
func (m *matchCtx) momentActs(xuid string, acts []act) []MomentAct {
	out := make([]MomentAct, len(acts))
	for i, a := range acts {
		out[i] = MomentAct{
			Frame:     a.frame,
			Ms:        m.clockMs(a.frame),
			Type:      actTypeOf(a),
			Weapon:    a.weapon,
			Victim:    a.victim,
			DistanceM: math.Round(a.distanceM*10) / 10,
		}
	}
	m.attachMedals(xuid, acts, out)
	return out
}

// attachMedals pose chaque médaille nommée de `xuid`, tombée dans la fenêtre de lecture des médailles du
// moment, sur le dernier acte qui la précède (sur le premier, quand elle tombe avant tous).
func (m *matchCtx) attachMedals(xuid string, acts []act, out []MomentAct) {
	from := acts[0].frame - m.frames(m.p.MedalBeforeS)
	to := acts[len(acts)-1].frame + m.frames(m.p.MedalAfterS)
	var medals []Medal
	for _, md := range m.in.Medals {
		if md.XUID == xuid && md.Name != "" && md.T >= from && md.T <= to {
			medals = append(medals, md)
		}
	}
	slices.SortStableFunc(medals, func(a, b Medal) int { return a.T - b.T })
	for _, md := range medals {
		i := max(sort.Search(len(acts), func(i int) bool { return acts[i].frame > md.T })-1, 0)
		out[i].Medals = append(out[i].Medals, md.Name)
	}
}

// actTypeOf rend la nature d'un acte.
func actTypeOf(a act) ActType {
	if a.kind == actKill {
		return ActTypeKill
	}
	switch a.objective {
	case ObjectiveFlagCapture:
		return ActTypeFlagCapture
	case ObjectiveFlagReturn:
		return ActTypeFlagReturn
	case ObjectiveCarrierKill:
		return ActTypeCarrierKill
	case ObjectiveFlagSteal:
		return ActTypeFlagSteal
	case ObjectiveZoneTake:
		return ActTypeZoneTake
	case ObjectiveZoneSecure:
		return ActTypeZoneSecure
	case ObjectiveVehicleDestroy:
		return ActTypeVehicleDestroy
	case ObjectiveVehicleHijack:
		return ActTypeVehicleHijack
	}
	return ActTypeKill
}

// MatchWindow rend le moment de `p` que la fenêtre [startMs, endMs] (sur l'horloge du match) recouvre le
// plus. Faux quand elle n'en recouvre aucun. Un clip garde ses propres bornes : un recalcul décale
// les moments sans invalider le clip, d'où un rapprochement par recouvrement et jamais par égalité. À
// recouvrement égal, le mieux classé gagne.
func (p PlayerMoments) MatchWindow(startMs, endMs int64) (Moment, bool) {
	best, bestOverlap, found := Moment{}, int64(0), false
	for _, mo := range p.Moments {
		overlap := min(endMs, mo.EndMs) - max(startMs, mo.StartMs)
		if overlap <= 0 {
			continue
		}
		if !found || overlap > bestOverlap || (overlap == bestOverlap && mo.Rank < best.Rank) {
			best, bestOverlap, found = mo, overlap, true
		}
	}
	return best, found
}
