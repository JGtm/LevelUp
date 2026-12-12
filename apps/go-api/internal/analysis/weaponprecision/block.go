package weaponprecision

import (
	"math"
	"sort"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/util/pointers"
)

// weaponAgg est le cumul d'une arme sur le périmètre.
type weaponAgg struct {
	id     string
	shots  int64
	hits   float64
	approx bool
	// knownMatches : matchs aux têtes connues où l'arme a tiré.
	knownMatches int
	// head et base : têtes et touches de l'arme sur ces matchs.
	head, base float64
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
			if md.headKnown {
				a.knownMatches++
				a.head += c.head
				a.base += c.hits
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
		HeadCapable: in.HeadsAvailable,
		Detail:      detail(mds),
		Weapons:     []domain.PrecisionLine{},
		Total:       totalLine(mds, in),
	}
	for _, md := range mds {
		if md.totals().ok {
			blk.MatchCount++
		}
		if in.HeadsAvailable && !md.sufficient {
			blk.IncompleteMatches = append(blk.IncompleteMatches,
				domain.PrecisionMatchRef{MatchID: md.ref.ID, MapLabel: md.ref.MapLabel})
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
	return domain.PrecisionLine{
		WeaponID:    a.id,
		Label:       labelOf(a.id, in.Label),
		Shots:       a.shots,
		Hits:        a.hits,
		Accuracy:    analysis.SafeRatio(a.hits, float64(a.shots)),
		Approximate: a.approx,
		Head:        weaponHead(a, in),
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

// weaponHead retourne l'état de tête d'une arme : indisponible sous un titre sans tête, « sans tête »
// hors de l'ensemble des armes à tête, inconnu sans match aux têtes connues.
func weaponHead(a *weaponAgg, in Input) domain.PrecisionHead {
	switch {
	case !in.HeadsAvailable:
		return domain.PrecisionHead{State: domain.PrecisionHeadUnavailable}
	case !in.HeadCapable[a.id]:
		return domain.PrecisionHead{State: domain.PrecisionHeadNone}
	case a.knownMatches == 0:
		return domain.PrecisionHead{State: domain.PrecisionHeadUnknown}
	}
	return knownHead(a.head, a.base, a.base)
}

// knownHead range une part de têtes connue : têtes sur touches des armes à tête (base) ; la part de la
// barre rapporte les têtes aux touches de toutes les armes (all).
func knownHead(head, base, all float64) domain.PrecisionHead {
	h := domain.PrecisionHead{State: domain.PrecisionHeadKnown, HeadHits: int64(math.Round(head)), BaseHits: base}
	h.Share = pointers.Ptr(analysis.SafeRatio(head, base))
	h.BarShare = pointers.Ptr(analysis.SafeRatio(head, all))
	return h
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
	line.Head = totalHead(mds, in)
	return line
}

// totalHead retourne la tête de « Toutes armes » sur les seuls matchs aux têtes connues.
func totalHead(mds []*matchData, in Input) domain.PrecisionHead {
	if !in.HeadsAvailable {
		return domain.PrecisionHead{State: domain.PrecisionHeadUnavailable}
	}
	var head, base, all float64
	known := false
	for _, md := range mds {
		if !md.headKnown {
			continue
		}
		known = true
		h, b, a := md.headBase(in.HeadCapable)
		head, base, all = head+h, base+b, all+a
	}
	switch {
	case !known:
		return domain.PrecisionHead{State: domain.PrecisionHeadUnknown}
	case base <= 0:
		return domain.PrecisionHead{State: domain.PrecisionHeadNone}
	}
	return knownHead(head, base, all)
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
