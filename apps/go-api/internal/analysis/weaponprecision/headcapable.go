package weaponprecision

// Seuils de la règle « arme à tête » (écart E-2 de l'étape 0 : mesurés sur le parc, le MA40 à 0,07 % de
// têtes doit rester « à tête », le Disrupteur à 7 têtes et le Pistolet à plasma à 1 tête non).
const (
	// HeadCapableMinShare : part minimale des têtes dans les touches d'une arme (0,05 %).
	HeadCapableMinShare = 0.0005
	// HeadCapableMinHeads : nombre minimal de touches à la tête sur la base.
	HeadCapableMinHeads = 50
)

// WeaponHeadTotal est le total d'une arme sur toute la base du titre.
type WeaponHeadTotal struct {
	WeaponID string
	// Key : clé de l'arme au registre ; les identifiants qui la partagent se somment avant le seuil
	// (une arme peut en porter plusieurs : Bandit, Fusil électrique). Vide = l'identifiant seul.
	Key string
	// Hits : touches du bilan, plafonnées aux tirs ligne par ligne.
	Hits     float64
	HeadHits int64
}

// HeadCapableWeapons retourne l'ensemble des armes à tête : au moins 0,05 % de têtes dans les touches et
// au moins 50 têtes, les identifiants d'une même arme étant réunis avant le seuil. Chaque identifiant
// d'un groupe reçoit le verdict du groupe. Les touches sont celles du bilan, jamais le nombre de touches
// du document de rejeu.
func HeadCapableWeapons(totals []WeaponHeadTotal) map[string]bool {
	type group struct {
		hits  float64
		heads int64
		ids   []string
	}
	groups := map[string]*group{}
	order := make([]string, 0, len(totals))
	for _, t := range totals {
		key := t.Key
		if key == "" {
			key = t.WeaponID
		}
		g := groups[key]
		if g == nil {
			g = &group{}
			groups[key] = g
			order = append(order, key)
		}
		g.hits += t.Hits
		g.heads += t.HeadHits
		g.ids = append(g.ids, t.WeaponID)
	}
	out := map[string]bool{}
	for _, key := range order {
		g := groups[key]
		if g.heads >= HeadCapableMinHeads && float64(g.heads) >= HeadCapableMinShare*g.hits {
			for _, id := range g.ids {
				out[id] = true
			}
		}
	}
	return out
}
