package weaponprecision

import (
	"math"
	"time"

	"levelup/go-api/internal/domain"
)

// ScopeMatch est un match du périmètre.
type ScopeMatch struct {
	ID       string
	MapLabel string
	// Start : début du match ; lu par les séries et par Tendances seulement.
	Start time.Time
}

// Input regroupe les entrées d'un joueur sur un périmètre. Rows et Counters peuvent porter d'autres
// joueurs et d'autres matchs : seuls XUID et Matches comptent.
type Input struct {
	XUID     string
	Matches  []ScopeMatch
	Rows     []domain.WeaponPrecisionRow
	Counters []domain.MatchShotCounter
	// ZonesAvailable : le titre fournit les zones touchées, donc la tête (faux pour Halo 5).
	ZonesAvailable bool
	// Label résout le libellé d'une arme dans la langue de la requête ; false écarte l'arme (sans
	// libellé, ou classe sans précision). nil = l'identifiant sert de libellé.
	Label func(weaponID string) (string, bool)
	// Kind résout la classe et le rôle d'une arme au registre (clés, vides si inconnus). nil = vides.
	Kind func(weaponID string) (class, role string)
}

// weaponCell est le cumul d'une arme sur un match, touches déjà plafonnées.
type weaponCell struct {
	shots int64
	hits  float64
	// zones : touches par zone, réduites du même facteur que les touches plafonnées (D-5) ; seules les
	// lignes à zones y comptent.
	zones zoneVec
	// zoned : au moins une ligne cumulée porte des zones.
	zoned  bool
	approx bool
}

// matchData est ce que le périmètre sait d'un match du joueur.
type matchData struct {
	ref ScopeMatch
	// hasRows : au moins une ligne d'arme, suffisante ou non.
	hasRows bool
	// sufficient : au moins une ligne d'arme suffisante.
	sufficient bool
	// zonesKnown : au moins une ligne suffisante porte des zones.
	zonesKnown bool
	counter    *domain.MatchShotCounter
	weapons    map[string]*weaponCell
	// ids : armes dans l ordre de première apparition (sommes à ordre fixe).
	ids []string
}

// matchTotals est le « Toutes armes » d'un match.
type matchTotals struct {
	shots  int64
	hits   float64
	approx bool
	// ok : le match apporte une valeur (compteur, ou lignes d'armes suffisantes).
	ok bool
}

// prepare range les lignes du joueur par match du périmètre, dans l'ordre du périmètre.
func prepare(in Input) []*matchData {
	idx := make(map[string]*matchData, len(in.Matches))
	out := make([]*matchData, 0, len(in.Matches))
	for _, m := range in.Matches {
		if _, dup := idx[m.ID]; dup {
			continue
		}
		md := &matchData{ref: m, weapons: map[string]*weaponCell{}}
		idx[m.ID] = md
		out = append(out, md)
	}
	for i := range in.Counters {
		c := &in.Counters[i]
		if md := idx[c.MatchID]; md != nil && c.XUID == in.XUID && c.ShotsFired != nil && c.ShotsHit != nil {
			md.counter = c
		}
	}
	for i := range in.Rows {
		r := &in.Rows[i]
		if md := idx[r.MatchID]; md != nil && r.XUID == in.XUID {
			md.addRow(r, in.Label)
		}
	}
	return out
}

// addRow cumule une ligne d'arme. Une ligne insuffisante est notée (le film existe) sans servir.
func (md *matchData) addRow(r *domain.WeaponPrecisionRow, label func(string) (string, bool)) {
	md.hasRows = true
	if !r.Sufficient {
		return
	}
	md.sufficient = true
	if r.Zones != nil {
		md.zonesKnown = true
	}
	if label != nil {
		if _, ok := label(r.WeaponID); !ok {
			return
		}
	}
	shots := max(r.Shots, 0)
	capped := math.Min(math.Max(r.Hits, 0), float64(shots))
	c := md.weapons[r.WeaponID]
	if c == nil {
		c = &weaponCell{}
		md.weapons[r.WeaponID] = c
		md.ids = append(md.ids, r.WeaponID)
	}
	c.shots += shots
	c.hits += capped
	c.approx = c.approx || r.Approx || r.Hits > float64(shots)
	if r.Zones != nil {
		c.zoned = true
		c.zones = c.zones.plus(vecOf(r.Zones).scaled(capFactor(r.Hits, capped)))
	}
}

// totals retourne le « Toutes armes » du match : le compteur du jeu, à défaut la somme des armes du match.
func (md *matchData) totals() matchTotals {
	if md.counter != nil {
		return matchTotals{shots: *md.counter.ShotsFired, hits: float64(*md.counter.ShotsHit), ok: true}
	}
	if !md.sufficient {
		return matchTotals{}
	}
	t := matchTotals{ok: true}
	for _, id := range md.ids {
		c := md.weapons[id]
		t.shots += c.shots
		t.hits += c.hits
		t.approx = t.approx || c.approx
	}
	return t
}

// zoneSum retourne les touches par zone du match pour une arme (weaponID vide = toutes les armes à
// libellé), sur les seules lignes à zones ; zéro si le match n'a pas ses zones connues.
func (md *matchData) zoneSum(weaponID string) zoneVec {
	var v zoneVec
	if !md.zonesKnown {
		return v
	}
	if weaponID != "" {
		if c := md.weapons[weaponID]; c != nil && c.zoned {
			v = c.zones
		}
		return v
	}
	for _, id := range md.ids {
		if c := md.weapons[id]; c.zoned {
			v = v.plus(c.zones)
		}
	}
	return v
}

// sumWeapons retourne les tirs et les touches du match pour les armes de l'ensemble.
func (md *matchData) sumWeapons(set map[string]bool) (shots int64, hits float64) {
	for _, id := range md.ids {
		if c := md.weapons[id]; set[id] {
			shots += c.shots
			hits += c.hits
		}
	}
	return shots, hits
}

// zoneSumOf retourne les touches par zone du match pour les armes de l'ensemble, sur les seules lignes à
// zones ; zéro si le match n'a pas ses zones connues.
func (md *matchData) zoneSumOf(set map[string]bool) zoneVec {
	var v zoneVec
	if !md.zonesKnown {
		return v
	}
	for _, id := range md.ids {
		if c := md.weapons[id]; set[id] && c.zoned {
			v = v.plus(c.zones)
		}
	}
	return v
}
