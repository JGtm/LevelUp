package weaponprecision

import (
	"levelup/go-api/internal/domain"
)

// BuildTrendsZones calcule la carte « Zones touchées » de Tendances pour une arme (weaponID vide =
// « Toutes armes ») : la liste « Arme » (les armes de la carte « Précision par arme »), la sélection et
// les huit lignes de zones. Un titre sans zones donne l'état unavailable sans ligne de valeur.
func BuildTrendsZones(in Input, weaponID string, opts TrendsOptions) domain.TrendsWeaponZones {
	mds := prepare(in)
	g := gridBuilder{now: opts.Now, loc: opts.Loc}
	out := domain.TrendsWeaponZones{
		Weapons:          []domain.TrendsZonesWeapon{},
		SelectedWeaponID: weaponID,
		State:            domain.PrecisionZonesUnknown,
		Rows:             zoneRows(mds, weaponID, g),
	}
	for _, a := range trendsWeapons(mds, g, opts.MaxWeapons) {
		out.Weapons = append(out.Weapons, domain.TrendsZonesWeapon{WeaponID: a.id, Label: labelOf(a.id, in.Label)})
	}
	switch {
	case !in.ZonesAvailable:
		out.State = domain.PrecisionZonesUnavailable
	case zoneRowsHaveValue(out.Rows):
		out.State = domain.PrecisionZonesKnown
	}
	return out
}

// BuildTrendsZoneRows retourne les huit lignes de zones (ordre de domain.PrecisionZoneKeys) d'une arme.
// Mois, horizons, z et seuils viennent du cadre de analysis/trends, comme pour BuildTrendsRows : un match
// compte pour une case dès qu'il a ses zones connues et que l'arme y a touché ; la case porte la part de
// la zone dans les touches de ces matchs.
func BuildTrendsZoneRows(in Input, weaponID string, opts TrendsOptions) []domain.TrendsZoneRow {
	return zoneRows(prepare(in), weaponID, gridBuilder{now: opts.Now, loc: opts.Loc})
}

// zoneRows évalue une grille par zone sur les matchs aux zones connues de l'arme choisie.
func zoneRows(mds []*matchData, weaponID string, g gridBuilder) []domain.TrendsZoneRow {
	vecs := make(map[string]zoneVec, len(mds))
	shots := make(map[string]int64, len(mds))
	for _, md := range mds {
		v := md.zoneSum(weaponID)
		if v.sum() <= 0 {
			continue
		}
		vecs[md.ref.ID] = v
		shots[md.ref.ID] = zoneShots(md, weaponID)
	}
	out := make([]domain.TrendsZoneRow, len(domain.PrecisionZoneKeys))
	for z, key := range domain.PrecisionZoneKeys {
		vals := make(map[string]rowVal, len(vecs))
		for id, v := range vecs {
			vals[id] = rowVal{shots: shots[id], num: v[z], den: v.sum(), hit: v[z]}
		}
		out[z] = domain.TrendsZoneRow{Zone: key, Cells: g.grid(mds, vals)}
	}
	return out
}

// zoneShots retourne les tirs du match pour la ligne choisie : ceux du compteur du jeu ou des armes pour
// « Toutes armes » (comme la ligne de précision), ceux de l'arme sinon.
func zoneShots(md *matchData, weaponID string) int64 {
	if weaponID == "" {
		return md.totals().shots
	}
	if c := md.weapons[weaponID]; c != nil {
		return c.shots
	}
	return 0
}

// zoneRowsHaveValue indique si au moins une case de zone porte une valeur.
func zoneRowsHaveValue(rows []domain.TrendsZoneRow) bool {
	for _, r := range rows {
		if hasValue(r.Cells) {
			return true
		}
	}
	return false
}
