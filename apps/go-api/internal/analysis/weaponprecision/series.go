package weaponprecision

import (
	"math"
	"sort"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/util/pointers"
)

// SeriesChoice est la ligne demandée à BuildSeries : une arme, un rôle, ou « Toutes armes » (les deux
// vides). Une arme et un rôle ensemble : l'arme prime, le rôle est ignoré.
type SeriesChoice struct {
	WeaponID string
	Role     string
}

// Clés des rôles de tir du registre des armes.
const (
	roleAutomatic = "automatic"
	rolePrecision = "precision"
	roleSniper    = "sniper"
	roleShotgun   = "shotgun"
	roleSidearm   = "sidearm"
	rolePower     = "power"
	roleSpecial   = "special"
)

// roleOrder fixe l'ordre des premiers rôles de la liste ; les autres suivent par ordre alphabétique. Les
// rôles de tir du registre des armes (games/weapons) y figurent tous, ce que tient un test de ce paquet.
var roleOrder = []string{rolePrecision, roleAutomatic, roleSniper, roleShotgun, roleSidearm, rolePower, roleSpecial}

// BuildSeries calcule la série « précision » des Séries temporelles : la liste des armes du périmètre
// (au moins MinWeaponShots tirs, par tirs décroissants), la liste des rôles de ces armes et les points de
// la seule ligne choisie. Une sélection vide donne « Toutes armes » (compteur du jeu, comme le bloc) ; une
// arme hors de la liste, ou un rôle absent de la liste des rôles, donne une série vide. Un rôle donne,
// par match, la somme des tirs, des touches et des zones des armes de la liste qui ont ce rôle. Un match
// sans tir n'a pas de point.
func BuildSeries(in Input, choice SeriesChoice) domain.PrecisionSeries {
	mds := prepare(in)
	if choice.WeaponID != "" {
		choice.Role = ""
	}
	out := domain.PrecisionSeries{
		Weapons:          []domain.PrecisionSeriesWeapon{},
		Roles:            []string{},
		SelectedWeaponID: choice.WeaponID,
		SelectedRole:     choice.Role,
		Points:           []domain.PrecisionSeriesPoint{},
	}
	inList := choice.WeaponID == ""
	roleWeapons := map[string]bool{}
	roles := map[string]bool{}
	for _, l := range weaponLines(mds, in) {
		out.Weapons = append(out.Weapons, domain.PrecisionSeriesWeapon{
			WeaponID: l.WeaponID, Label: l.Label, HeadState: l.Head.State,
		})
		inList = inList || l.WeaponID == choice.WeaponID
		if l.WeaponRole != "" {
			roles[l.WeaponRole] = true
			if l.WeaponRole == choice.Role {
				roleWeapons[l.WeaponID] = true
			}
		}
	}
	out.Roles = orderedRoles(roles)
	if !inList || (choice.Role != "" && len(roleWeapons) == 0) {
		return out
	}
	for _, md := range mds {
		if p, ok := seriesPoint(md, in, choice.WeaponID, roleWeapons); ok {
			out.Points = append(out.Points, p)
		}
	}
	return out
}

// RoleOrder rend l'ordre fixe des rôles d'arme (une copie).
func RoleOrder() []string { return append([]string(nil), roleOrder...) }

// orderedRoles range les rôles : l'ordre fixe de roleOrder, puis les autres par ordre alphabétique.
func orderedRoles(present map[string]bool) []string {
	out := make([]string, 0, len(present))
	for _, r := range roleOrder {
		if present[r] {
			out = append(out, r)
		}
	}
	rest := make([]string, 0, len(present))
	for r := range present {
		if !containsRole(roleOrder, r) {
			rest = append(rest, r)
		}
	}
	sort.Strings(rest)
	return append(out, rest...)
}

func containsRole(list []string, role string) bool {
	for _, r := range list {
		if r == role {
			return true
		}
	}
	return false
}

// seriesPoint retourne le point d'un match pour la ligne choisie ; false sans tir. roleWeapons non vide :
// ligne d'un rôle, somme des armes de l'ensemble.
func seriesPoint(
	md *matchData, in Input, weaponID string, roleWeapons map[string]bool,
) (domain.PrecisionSeriesPoint, bool) {
	p := domain.PrecisionSeriesPoint{MatchID: md.ref.ID, StartTime: md.ref.Start, MapLabel: md.ref.MapLabel}
	var zones zoneVec
	switch {
	case len(roleWeapons) > 0:
		p.Shots, p.Hits = md.sumWeapons(roleWeapons)
		zones = md.zoneSumOf(roleWeapons)
	case weaponID == "":
		t := md.totals()
		if !t.ok {
			return p, false
		}
		p.Shots, p.Hits = t.shots, t.hits
		zones = md.zoneSum("")
	default:
		c := md.weapons[weaponID]
		if c == nil {
			return p, false
		}
		p.Shots, p.Hits = c.shots, c.hits
		zones = md.zoneSum(weaponID)
	}
	if p.Shots <= 0 {
		return p, false
	}
	if in.ZonesAvailable && zones.sum() > 0 {
		p.BaseHits = pointers.Ptr(zones.sum())
		// D-13 : sans aucune zone nommée (le M41), la tête n'est pas mesurable : pas de valeur, jamais 0.
		if zones.named() > 0 {
			p.HeadHits = pointers.Ptr(int64(math.Round(zones[zHead])))
		}
	}
	return p, true
}
