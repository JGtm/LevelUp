package weaponprecision

import (
	"math"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/util/pointers"
)

// Indices des zones dans zoneVec ; l'ordre est celui des champs de domain.PrecisionZones.
const (
	zHead = iota
	zChest
	zPelvis
	zLeftArm
	zRightArm
	zLeftLeg
	zRightLeg
	zNone
	zoneCount
)

// zoneVec porte des touches par zone, dans l'ordre des champs de domain.PrecisionZones (la dernière case
// est « sans zone »).
type zoneVec [zoneCount]float64

// trendsZoneMembers donne, pour chaque ligne de domain.TrendsZoneKeys, les cases de zoneVec qu'elle
// réunit : les deux bras, les deux jambes.
var trendsZoneMembers = [len(domain.TrendsZoneKeys)][]int{
	{zHead}, {zChest}, {zPelvis}, {zLeftArm, zRightArm}, {zLeftLeg, zRightLeg}, {zNone},
}

// group retourne les touches d'une ligne de domain.TrendsZoneKeys.
func (v zoneVec) group(row int) float64 {
	s := 0.0
	for _, z := range trendsZoneMembers[row] {
		s += v[z]
	}
	return s
}

// vecOf convertit les zones d'une ligne ; un terme négatif compte pour 0.
func vecOf(z *domain.WeaponZoneHits) zoneVec {
	return zoneVec{
		max(z.Head, 0), max(z.Chest, 0), max(z.Pelvis, 0), max(z.LeftArm, 0),
		max(z.RightArm, 0), max(z.LeftLeg, 0), max(z.RightLeg, 0), max(z.Unknown, 0),
	}
}

// sum retourne la somme des huit termes.
func (v zoneVec) sum() float64 {
	s := 0.0
	for _, x := range v {
		s += x
	}
	return s
}

// named retourne les touches rangées dans une zone NOMMÉE (tout sauf « sans zone »).
func (v zoneVec) named() float64 {
	s := 0.0
	for i, x := range v {
		if i != zNone {
			s += x
		}
	}
	return s
}

// scaled retourne v multiplié par f.
func (v zoneVec) scaled(f float64) zoneVec {
	for i := range v {
		v[i] *= f
	}
	return v
}

// plus retourne la somme terme à terme de v et o.
func (v zoneVec) plus(o zoneVec) zoneVec {
	for i := range v {
		v[i] += o[i]
	}
	return v
}

// capFactor retourne le facteur « touches plafonnées / touches » qui réduit les zones d'une ligne dont
// les touches dépassent les tirs (D-5) ; 1 sans dépassement, 0 sans touche.
func capFactor(hits, capped float64) float64 {
	if hits <= 0 {
		return 0
	}
	if hits <= capped {
		return 1
	}
	return capped / hits
}

// zonesLine range un cumul de zones en PrecisionZones : known quand une touche porte une zone, unknown
// sinon (jamais 0).
func zonesLine(v zoneVec) domain.PrecisionZones {
	hits := v.sum()
	if hits <= 0 {
		return domain.PrecisionZones{State: domain.PrecisionZonesUnknown}
	}
	return domain.PrecisionZones{
		State: domain.PrecisionZonesKnown, Hits: hits,
		Head: v[zHead], Chest: v[zChest], Pelvis: v[zPelvis], LeftArm: v[zLeftArm],
		RightArm: v[zRightArm], LeftLeg: v[zLeftLeg], RightLeg: v[zRightLeg], None: v[zNone],
	}
}

// headOf range la part des têtes d'une ligne depuis ses zones : zone tête / touches aux zones connues.
// Le bloc, la barre et la silhouette lisent donc le même chiffre.
func headOf(z domain.PrecisionZones) domain.PrecisionHead {
	switch z.State {
	case domain.PrecisionZonesUnavailable:
		return domain.PrecisionHead{State: domain.PrecisionHeadUnavailable}
	case domain.PrecisionZonesKnown:
		share := analysis.SafeRatio(z.Head, z.Hits)
		return domain.PrecisionHead{
			State: domain.PrecisionHeadKnown, HeadHits: int64(math.Round(z.Head)),
			Share: pointers.Ptr(share),
		}
	}
	return domain.PrecisionHead{State: domain.PrecisionHeadUnknown}
}

// unavailableZones est la ligne d'un titre sans zones.
func unavailableZones() domain.PrecisionZones {
	return domain.PrecisionZones{State: domain.PrecisionZonesUnavailable}
}
