package weaponprecision

import (
	"math"
	"time"

	"levelup/go-api/internal/analysis/trends"
	"levelup/go-api/internal/domain"
)

// TrendsZLimit : borne du z servi à la carte de Tendances (couleur = écart à la moyenne des mois).
const TrendsZLimit = 2.5

// betterHigher : plus haut est mieux, pour la précision comme pour la part des têtes ; une zone se colore
// par son écart à la moyenne, le sens ne change que le signe de z.
const betterHigher = 1

// TrendsOptions paramètre BuildTrendsRows.
type TrendsOptions struct {
	// Now : instant de référence ; les matchs postérieurs sont ignorés.
	Now time.Time
	// Loc : fuseau du joueur ; nil = UTC.
	Loc *time.Location
	// MaxWeapons : armes au plus (TrendsMaxWeapons) ; 0 = sans limite.
	MaxWeapons int
}

// rowVal est la valeur d'un match pour une grille : num / den, avec les tirs du match et les touches
// montrées dans l'infobulle (touches pour la précision, touches aux zones connues pour les têtes et les
// zones). named : touches rangées dans une zone nommée, lues par la grille des têtes seulement.
type rowVal struct {
	shots                int64
	num, den, hit, named float64
}

// BuildTrendsRows calcule les lignes de la carte « Précision par arme » : « Toutes armes » puis les
// armes (au moins MinWeaponShots tirs sur 365 jours, par tirs décroissants, au plus MaxWeapons). Mois,
// horizons et z viennent du cadre de analysis/trends (mêmes seuils que la matrice) ; z est borné à
// TrendsZLimit. Une ligne sans aucune valeur de précision est omise. Une arme compte pour un match dès
// qu'elle y a tiré ; « Toutes armes » dès que le match a des tirs.
func BuildTrendsRows(in Input, opts TrendsOptions) []domain.TrendsWeaponRow {
	mds := prepare(in)
	g := gridBuilder{now: opts.Now, loc: opts.Loc}
	out := make([]domain.TrendsWeaponRow, 0, trendsRowsCap(opts))
	total := totalRow(mds, in, g)
	if total != nil {
		out = append(out, *total)
	}
	for _, a := range trendsWeapons(mds, g, opts.MaxWeapons) {
		if row := weaponRow(a, mds, in, g); row != nil {
			out = append(out, *row)
		}
	}
	return out
}

func trendsRowsCap(opts TrendsOptions) int {
	if opts.MaxWeapons > 0 {
		return opts.MaxWeapons + 1
	}
	return TrendsMaxWeapons + 1
}

// trendsWeapons retourne les armes de la carte : au moins MinWeaponShots tirs sur l'horizon le plus
// long du cadre, par tirs décroissants puis par identifiant.
func trendsWeapons(mds []*matchData, g gridBuilder, maxWeapons int) []*weaponAgg {
	scope := make([]trends.Match, 0, len(mds))
	byID := make(map[string]*matchData, len(mds))
	for _, md := range mds {
		scope = append(scope, trends.Match{ID: md.ref.ID, Start: md.ref.Start})
		byID[md.ref.ID] = md
	}
	_, window, _ := trends.NewFrame(scope, g.now, g.loc).HorizonMatches(0)
	inWindow := make([]*matchData, 0, len(window))
	for _, m := range window {
		inWindow = append(inWindow, byID[m.ID])
	}
	aggs := aggregateWeapons(inWindow)
	sortByShots(aggs)
	out := make([]*weaponAgg, 0, len(aggs))
	for _, a := range aggs {
		if a.shots < MinWeaponShots || (maxWeapons > 0 && len(out) >= maxWeapons) {
			continue
		}
		out = append(out, a)
	}
	return out
}

// totalRow retourne la ligne « Toutes armes » ; nil sans aucune valeur.
func totalRow(mds []*matchData, in Input, g gridBuilder) *domain.TrendsWeaponRow {
	acc := map[string]rowVal{}
	heads := map[string]rowVal{}
	for _, md := range mds {
		t := md.totals()
		if !t.ok || t.shots <= 0 {
			continue
		}
		acc[md.ref.ID] = rowVal{shots: t.shots, num: t.hits, den: float64(t.shots), hit: t.hits}
		if v := md.zoneSum(""); in.ZonesAvailable && v.sum() > 0 {
			heads[md.ref.ID] = rowVal{shots: t.shots, num: v[zHead], den: v.sum(), hit: v.sum(), named: v.named()}
		}
	}
	state := headOf(totalZones(mds, in)).State
	return g.row("", "", state, mds, acc, heads)
}

// weaponRow retourne la ligne d'une arme ; nil sans aucune valeur de précision.
func weaponRow(a *weaponAgg, mds []*matchData, in Input, g gridBuilder) *domain.TrendsWeaponRow {
	acc := map[string]rowVal{}
	heads := map[string]rowVal{}
	for _, md := range mds {
		c := md.weapons[a.id]
		if c == nil || c.shots <= 0 {
			continue
		}
		acc[md.ref.ID] = rowVal{shots: c.shots, num: c.hits, den: float64(c.shots), hit: c.hits}
		if v := md.zoneSum(a.id); in.ZonesAvailable && v.sum() > 0 {
			heads[md.ref.ID] = rowVal{shots: c.shots, num: v[zHead], den: v.sum(), hit: v.sum(), named: v.named()}
		}
	}
	return g.row(a.id, labelOf(a.id, in.Label), headOf(weaponZones(a, in)).State, mds, acc, heads)
}

// gridBuilder bâtit les grilles d'une ligne sur le cadre de Tendances.
type gridBuilder struct {
	now time.Time
	loc *time.Location
}

// row assemble une ligne ; nil si la précision n'a aucune valeur. La grille des têtes n'existe que pour
// les états known et unknown ; une case de têtes n'a de valeur que si une zone NOMMÉE y a des touches (D-13 :
// arme sans aucune zone = case vide, jamais 0).
func (g gridBuilder) row(
	id, label string, state domain.PrecisionHeadState, mds []*matchData, acc, heads map[string]rowVal,
) *domain.TrendsWeaponRow {
	accuracy := g.grid(mds, acc, false)
	if !hasValue(accuracy) {
		return nil
	}
	row := &domain.TrendsWeaponRow{WeaponID: id, Label: label, Accuracy: accuracy}
	if state == domain.PrecisionHeadKnown || state == domain.PrecisionHeadUnknown {
		h := g.grid(mds, heads, true)
		row.Heads = &h
	}
	return row
}

// grid évalue vals sur les 12 mois et les 4 horizons ; un match sans entrée dans vals n'est pas du
// périmètre de la grille. needNamed : une case sans touche en zone nommée n'a pas de valeur.
func (g gridBuilder) grid(mds []*matchData, vals map[string]rowVal, needNamed bool) domain.TrendsWeaponCells {
	scope := make([]trends.Match, 0, len(vals))
	for _, md := range mds {
		if _, ok := vals[md.ref.ID]; ok {
			scope = append(scope, trends.Match{ID: md.ref.ID, Start: md.ref.Start})
		}
	}
	fr := trends.NewFrame(scope, g.now, g.loc)
	months, horizons := fr.Cells(betterHigher, func(ms []trends.Match) (float64, bool) {
		s := sumVals(ms, vals)
		return s.num / s.den, s.den > 0 && (!needNamed || s.named > 0)
	})
	out := domain.TrendsWeaponCells{
		Months:   make([]domain.TrendsWeaponMonthCell, len(months)),
		Horizons: make([]domain.TrendsWeaponHorizonCell, len(horizons)),
	}
	for i, c := range months {
		s := sumVals(fr.MonthMatches(i), vals)
		out.Months[i] = domain.TrendsWeaponMonthCell{
			Value: c.Value, Z: clampZ(c.Z), Matches: c.Matches, Shots: s.shots, Hits: s.hit,
		}
	}
	for i, c := range horizons {
		_, cur, _ := fr.HorizonMatches(i)
		s := sumVals(cur, vals)
		out.Horizons[i] = domain.TrendsWeaponHorizonCell{
			Days: c.Days, Value: c.Value, Z: clampZ(c.Z), PrevValue: c.PrevValue,
			Matches: c.Matches, Shots: s.shots, Hits: s.hit,
		}
	}
	return out
}

// sumVals cumule les valeurs des matchs ms.
func sumVals(ms []trends.Match, vals map[string]rowVal) rowVal {
	var s rowVal
	for _, m := range ms {
		v := vals[m.ID]
		s.shots += v.shots
		s.num += v.num
		s.den += v.den
		s.hit += v.hit
		s.named += v.named
	}
	return s
}

// clampZ borne z à ±TrendsZLimit.
func clampZ(z *float64) *float64 {
	if z == nil {
		return nil
	}
	v := math.Max(-TrendsZLimit, math.Min(TrendsZLimit, *z))
	return &v
}

// hasValue indique si une grille porte au moins une valeur de mois ou d'horizon.
func hasValue(c domain.TrendsWeaponCells) bool {
	for _, m := range c.Months {
		if m.Value != nil {
			return true
		}
	}
	for _, h := range c.Horizons {
		if h.Value != nil {
			return true
		}
	}
	return false
}
