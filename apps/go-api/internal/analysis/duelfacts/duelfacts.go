// Package duelfacts dérive, des vies d'un match lues dans le film, deux mesures de duel par joueur :
//
//   - le bouclier au début de ses duels perdus ([LostDuelShield]) ;
//   - la part de ses frags faits sans coéquipier visible à portée de radar ([IsolatedKillShare]).
//
// Le paquet est pur : il reçoit des vies déjà posées sur l'axe d'images du document et des frags convertis en
// images, ne lit ni base, ni document, ni horloge. Le passage d'un document à ces types est dans
// `internal/replayshield`.
//
// # Bouclier au début d'un duel perdu
//
// Un duel perdu est la mort d'un joueur de la main d'un joueur de l'autre équipe. Le film ne réplique le bouclier que
// lorsqu'il CHANGE, et l'échantillonnage est trop lâche pour lire une régénération : la valeur au début du duel se
// lit donc ainsi. Les mesures de la vie jusqu'à la mort, prises de la dernière vers la première tant qu'elles
// forment une chute (chaque mesure plus basse que la précédente, à moins de [ChainGapMS] d'elle), donnent le
// début de la chute : sa mesure la plus haute est le bouclier au début du duel. Si la chute commence à la première
// mesure de la vie, le bouclier n'a jamais bougé avant elle : il était plein. Si la mesure qui la précède est plus
// haute mais plus ancienne que [ChainGapMS], une recharge non répliquée est présumée : le bouclier était plein.
// Le bouclier se mesure en fraction (1 = plein, au-delà = surbouclier).
//
// # Frags isolés
//
// Un frag est examiné quand son auteur a une position fraîche (moins de [PositionFreshnessMS]) et qu'un
// coéquipier au moins est en vie à cet instant (sinon personne ne pouvait l'accompagner et le frag sort du
// dénominateur). Il est isolé quand aucun coéquipier en vie n'a une position fraîche à portée du radar. Même règle
// que l'isolement des morts (`analysis/coordination`) : un coéquipier vivant mais hors de vue ne sauve pas le frag
// et ne l'écarte pas.
package duelfacts

import (
	"math"
	"sort"
)

const (
	// ChainGapMS : écart maximal entre deux mesures de bouclier d'une même chute, et âge maximal de la mesure qui
	// précède la chute pour être crue encore valable. Même valeur que la fraîcheur d'un bouclier à zéro des frags
	// sans bouclier du décodeur.
	ChainGapMS = 5000
	// PositionFreshnessMS : âge maximal d'une position pour situer un joueur à un instant. Même valeur que la
	// fenêtre de visibilité du contexte des morts.
	PositionFreshnessMS = 1000
	// DeathSlackMS : tolérance entre l'instant d'un frag du fil des morts et la fin de la vie du tueur ou de la
	// victime, que l'image du document arrondit.
	DeathSlackMS = 1000
	// FullShield : bouclier plein.
	FullShield = 1.0
)

// Measure est une mesure de bouclier : l'image où elle est écrite et la fraction mesurée.
type Measure struct {
	Frame  int
	Shield float32
}

// Sample est une position, en unités du jeu, à une image.
type Sample struct {
	Frame int
	X, Y  float64
}

// Life est une vie nommée : de l'image Start à l'image End, avec ses mesures de bouclier et ses positions, dans
// l'ordre du film. Team est l'équipe du joueur.
type Life struct {
	XUID       string
	Team       int
	Start, End int
	Shield     []Measure
	Positions  []Sample
}

// Kill est un frag du fil des morts, posé sur l'axe d'images. Un auteur ou une victime vide est un bot ou une
// identité non résolue.
type Kill struct {
	Killer, Victim string
	Frame          int
}

// LostDuelShield rend, par joueur ayant perdu au moins un duel, la moyenne du bouclier au début de ses duels
// perdus. `stepMS` est la durée d'une image. Un duel est perdu quand l'auteur du frag est d'une autre équipe que la
// victime, toutes deux connues.
func LostDuelShield(lives []Life, kills []Kill, stepMS int) map[string]float64 {
	if stepMS <= 0 {
		return nil
	}
	byXUID, slack := livesByXUID(lives), DeathSlackMS/stepMS
	sum, n := map[string]float64{}, map[string]int{}
	for _, k := range kills {
		killerLife, victimLife := coveringLife(byXUID[k.Killer], k.Frame, slack), coveringLife(byXUID[k.Victim], k.Frame, slack)
		if k.Killer == "" || k.Victim == "" || killerLife == nil || victimLife == nil || killerLife.Team == victimLife.Team {
			continue
		}
		sum[k.Victim] += float64(shieldAtDuelStart(victimLife.Shield, k.Frame, stepMS))
		n[k.Victim]++
	}
	out := make(map[string]float64, len(n))
	for x, c := range n {
		out[x] = sum[x] / float64(c)
	}
	return out
}

// shieldAtDuelStart applique la règle du paquet aux mesures d'une vie, arrêtées à l'image de la mort.
func shieldAtDuelStart(ms []Measure, deathFrame, stepMS int) float32 {
	end := sort.Search(len(ms), func(i int) bool { return ms[i].Frame > deathFrame })
	if end == 0 {
		return FullShield
	}
	first := end - 1
	for first > 0 && ms[first-1].Shield > ms[first].Shield && (ms[first].Frame-ms[first-1].Frame)*stepMS <= ChainGapMS {
		first--
	}
	if first == 0 || ms[first-1].Shield > ms[first].Shield {
		return FullShield
	}
	return ms[first].Shield
}

// IsolatedKillShare rend, par joueur ayant au moins un frag examiné, la part de ses frags isolés (0..1). Un frag est
// examiné quand ses deux camps sont connus et différents.
// `radiusUnits` est la portée du radar en unités du jeu ; zéro ou négatif : aucune mesure.
func IsolatedKillShare(lives []Life, kills []Kill, radiusUnits float64, stepMS int) map[string]float64 {
	if stepMS <= 0 || radiusUnits <= 0 {
		return nil
	}
	byXUID, slack := livesByXUID(lives), DeathSlackMS/stepMS
	examined, isolated := map[string]int{}, map[string]int{}
	for _, k := range kills {
		killerLife := coveringLife(byXUID[k.Killer], k.Frame, slack)
		victimLife := coveringLife(byXUID[k.Victim], k.Frame, slack)
		if k.Killer == "" || k.Killer == k.Victim || killerLife == nil || victimLife == nil || killerLife.Team == victimLife.Team {
			continue
		}
		at, ok := positionAt(killerLife.Positions, k.Frame, stepMS)
		if !ok {
			continue
		}
		mates, near := 0, false
		for _, l := range lives {
			if l.XUID == k.Killer || l.Team != killerLife.Team || k.Frame < l.Start || k.Frame > l.End {
				continue
			}
			mates++
			if p, ok := positionAt(l.Positions, k.Frame, stepMS); ok && distance(at, p) <= radiusUnits {
				near = true
				break
			}
		}
		if mates == 0 {
			continue
		}
		examined[k.Killer]++
		if !near {
			isolated[k.Killer]++
		}
	}
	out := make(map[string]float64, len(examined))
	for x, c := range examined {
		out[x] = float64(isolated[x]) / float64(c)
	}
	return out
}

func livesByXUID(lives []Life) map[string][]*Life {
	out := make(map[string][]*Life, len(lives))
	for i := range lives {
		if lives[i].XUID != "" {
			out[lives[i].XUID] = append(out[lives[i].XUID], &lives[i])
		}
	}
	return out
}

// coveringLife rend la vie qui couvre l'image, à `slack` images près après sa fin, nil sinon.
func coveringLife(lives []*Life, frame, slack int) *Life {
	for _, l := range lives {
		if frame >= l.Start && frame <= l.End+slack {
			return l
		}
	}
	return nil
}

// positionAt rend la dernière position de la vie à l'image ou avant, si elle date de moins de
// [PositionFreshnessMS].
func positionAt(ps []Sample, frame, stepMS int) (Sample, bool) {
	i := sort.Search(len(ps), func(i int) bool { return ps[i].Frame > frame })
	if i == 0 {
		return Sample{}, false
	}
	p := ps[i-1]
	if (frame-p.Frame)*stepMS > PositionFreshnessMS {
		return Sample{}, false
	}
	return p, true
}

func distance(a, b Sample) float64 {
	dx, dy := a.X-b.X, a.Y-b.Y
	return math.Hypot(dx, dy)
}
