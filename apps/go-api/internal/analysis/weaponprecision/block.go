package weaponprecision

import (
	"sort"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/domain"
)

// weaponAgg est le cumul d'une arme sur le périmètre.
type weaponAgg struct {
	id     string
	shots  int64
	hits   float64
	approx bool
	// zoneMatches : matchs aux zones connues où l'arme a tiré.
	zoneMatches int
	// zones : touches par zone de l'arme sur ces matchs.
	zones zoneVec
}

// aggregateWeapons cumule les armes des matchs, dans l'ordre de première apparition.
func aggregateWeapons(mds []*matchData) []*weaponAgg {
	idx := map[string]*weaponAgg{}
	out := make([]*weaponAgg, 0)
	for _, md := range mds {
		for _, id := range md.ids {
			c := md.weapons[id]
			a := idx[id]
			if a == nil {
				a = &weaponAgg{id: id}
				idx[id] = a
				out = append(out, a)
			}
			a.shots += c.shots
			a.hits += c.hits
			a.approx = a.approx || c.approx
			if c.zoned {
				a.zoneMatches++
				a.zones = a.zones.plus(c.zones)
			}
		}
	}
	return out
}

// BuildBlock calcule le bloc « Précision » d'un périmètre. maxWeapons borne le nombre de lignes d'armes
// (0 = sans limite) ; une arme a sa ligne dès MinWeaponShots tirs, les lignes se rangent par tirs
// décroissants puis par identifiant.
func BuildBlock(in Input, maxWeapons int) domain.PrecisionBlock {
	mds := prepare(in)
	blk := domain.PrecisionBlock{
		ZonesCapable: in.ZonesAvailable,
		Detail:       detail(mds),
		Weapons:      []domain.PrecisionLine{},
		Total:        totalLine(mds, in),
	}
	for _, md := range mds {
		if md.totals().ok {
			blk.MatchCount++
		}
		if in.ZonesAvailable && !md.sufficient {
			blk.IncompleteMatches = append(blk.IncompleteMatches,
				domain.PrecisionMatchRef{MapLabel: md.ref.MapLabel})
		}
	}
	blk.Weapons = weaponLines(mds, in, maxWeapons)
	return blk
}

// detail dit si le détail par arme est servi : au moins un match lu entièrement, sinon des lignes
// insuffisantes, sinon aucune ligne.
func detail(mds []*matchData) domain.PrecisionDetail {
	rows := false
	for _, md := range mds {
		if md.sufficient {
			return domain.PrecisionDetailAvailable
		}
		rows = rows || md.hasRows
	}
	if rows {
		return domain.PrecisionDetailIncomplete
	}
	return domain.PrecisionDetailUnread
}

// weaponLines retourne les lignes d'armes du périmètre.
func weaponLines(mds []*matchData, in Input, maxWeapons int) []domain.PrecisionLine {
	aggs := aggregateWeapons(mds)
	sortByShots(aggs)
	out := make([]domain.PrecisionLine, 0, len(aggs))
	for _, a := range aggs {
		if a.shots < MinWeaponShots {
			continue
		}
		if maxWeapons > 0 && len(out) >= maxWeapons {
			break
		}
		out = append(out, weaponLine(a, in))
	}
	return out
}

// weaponLine retourne la ligne d'une arme.
func weaponLine(a *weaponAgg, in Input) domain.PrecisionLine {
	zones := weaponZones(a, in)
	var class, role string
	if in.Kind != nil {
		class, role = in.Kind(a.id)
	}
	return domain.PrecisionLine{
		WeaponID:    a.id,
		Label:       labelOf(a.id, in.Label),
		WeaponClass: class,
		WeaponRole:  role,
		Shots:       a.shots,
		Hits:        a.hits,
		Accuracy:    analysis.SafeRatio(a.hits, float64(a.shots)),
		Approximate: a.approx,
		Head:        headOf(zones),
		Zones:       zones,
	}
}

// labelOf résout le libellé d'une arme ; à défaut de résolveur, l'identifiant.
func labelOf(id string, label func(string) (string, bool)) string {
	if label == nil {
		return id
	}
	if l, ok := label(id); ok {
		return l
	}
	return id
}

// weaponZones retourne les zones d'une arme : indisponibles sous un titre sans zones, inconnues sans match
// aux zones connues.
func weaponZones(a *weaponAgg, in Input) domain.PrecisionZones {
	if !in.ZonesAvailable {
		return unavailableZones()
	}
	if a.zoneMatches == 0 {
		return domain.PrecisionZones{State: domain.PrecisionZonesUnknown}
	}
	return zonesLine(a.zones)
}

// totalLine retourne la ligne « Toutes armes » : compteur du jeu match par match, somme des armes du
// match à défaut ; approximative seulement si une somme d'armes l'est.
func totalLine(mds []*matchData, in Input) domain.PrecisionLine {
	line := domain.PrecisionLine{}
	for _, md := range mds {
		t := md.totals()
		line.Shots += t.shots
		line.Hits += t.hits
		line.Approximate = line.Approximate || t.approx
	}
	line.Accuracy = analysis.SafeRatio(line.Hits, float64(line.Shots))
	line.Zones = totalZones(mds, in)
	line.Head = headOf(line.Zones)
	return line
}

// totalZones retourne les zones de « Toutes armes » (D-7, D-8) : toutes les armes à libellé, sur les seuls
// matchs aux zones connues.
func totalZones(mds []*matchData, in Input) domain.PrecisionZones {
	if !in.ZonesAvailable {
		return unavailableZones()
	}
	var v zoneVec
	known := false
	for _, md := range mds {
		if md.zonesKnown {
			known = true
			v = v.plus(md.zoneSum(""))
		}
	}
	if !known {
		return domain.PrecisionZones{State: domain.PrecisionZonesUnknown}
	}
	return zonesLine(v)
}

// sortByShots range les armes par tirs décroissants, puis par identifiant.
func sortByShots(aggs []*weaponAgg) {
	sort.SliceStable(aggs, func(i, j int) bool {
		if aggs[i].shots != aggs[j].shots {
			return aggs[i].shots > aggs[j].shots
		}
		return aggs[i].id < aggs[j].id
	})
}
