package weaponprecision

import (
	"math"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/util/pointers"
)

// BuildSeries calcule la série « précision » des Séries temporelles : la liste des armes du périmètre
// (au moins MinWeaponShots tirs, par tirs décroissants) et les points de la seule ligne choisie. Une
// sélection vide donne « Toutes armes » (compteur du jeu, comme le bloc) ; une arme hors de la liste
// donne une série vide. Un match sans tir n'a pas de point.
func BuildSeries(in Input, selectedWeaponID string) domain.PrecisionSeries {
	mds := prepare(in)
	out := domain.PrecisionSeries{
		Weapons:          []domain.PrecisionSeriesWeapon{},
		SelectedWeaponID: selectedWeaponID,
		Points:           []domain.PrecisionSeriesPoint{},
	}
	inList := selectedWeaponID == ""
	for _, l := range weaponLines(mds, in, 0) {
		out.Weapons = append(out.Weapons, domain.PrecisionSeriesWeapon{
			WeaponID: l.WeaponID, Label: l.Label, HeadState: l.Head.State,
		})
		inList = inList || l.WeaponID == selectedWeaponID
	}
	if !inList {
		return out
	}
	for _, md := range mds {
		if p, ok := seriesPoint(md, in, selectedWeaponID); ok {
			out.Points = append(out.Points, p)
		}
	}
	return out
}

// seriesPoint retourne le point d'un match pour la ligne choisie ; false sans tir.
func seriesPoint(md *matchData, in Input, weaponID string) (domain.PrecisionSeriesPoint, bool) {
	p := domain.PrecisionSeriesPoint{MatchID: md.ref.ID, StartTime: md.ref.Start, MapLabel: md.ref.MapLabel}
	if weaponID == "" {
		t := md.totals()
		if !t.ok {
			return p, false
		}
		p.Shots, p.Hits = t.shots, t.hits
	} else {
		c := md.weapons[weaponID]
		if c == nil {
			return p, false
		}
		p.Shots, p.Hits = c.shots, c.hits
	}
	if p.Shots <= 0 {
		return p, false
	}
	if v := md.zoneSum(weaponID); in.ZonesAvailable && v.sum() > 0 {
		p.BaseHits = pointers.Ptr(v.sum())
		// D-13 : sans aucune zone nommée (le M41), la tête n'est pas mesurable : pas de valeur, jamais 0.
		if v.named() > 0 {
			p.HeadHits = pointers.Ptr(int64(math.Round(v[zHead])))
		}
	}
	return p, true
}
