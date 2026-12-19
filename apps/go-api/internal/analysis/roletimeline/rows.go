package roletimeline

import (
	"sort"

	"levelup/go-api/internal/analysis/leadshare"
	"levelup/go-api/internal/domain"
)

// rowAt rend la ligne de tableau des scores d'un joueur à l'image `frame` : ses cumuls depuis le
// début du film, dans la forme que lit [analysis.ComputeMVPLVP]. Une colonne absente du tableau
// final (pointeur nul) reste absente : elle ne compte pas plus en cours de match qu'à la fin.
//
// La FDA se calcule par sa formule (frags + assistances / 3 - morts), seule lecture possible en
// cours de match ; à la fin, le badge lit la valeur du tableau.
//
// Les frags que le badge retire (assassinats, coups d'épaule, écrasements) ne sont pas datés par le
// film : avant la dernière tranche, ils comptent comme des frags. La dernière tranche lit le tableau.
//
// LE CUMUL D'UN COMPTEUR QUI NE FAIT QUE CROÎTRE NE DÉPASSE PAS SA VALEUR AU TABLEAU FINAL : frags,
// morts, assistances, tirs à la tête, plus longue série et éliminations parfaites sont bornés par
// elle. Sans cette borne, un compteur que le film porte et que le tableau n'a pas (une élimination
// parfaite absente des médailles en base) changerait le titulaire à la dernière tranche pour cette
// seule raison. Le score personnel n'est pas borné : au tableau, il peut reculer (pénalités).
func rowAt(p Player, frame int, refs lateRefs) domain.ScoreboardRaw {
	k := min(leadshare.ScoreAt(p.Kills, frame), p.Final.Kills)
	d := min(leadshare.ScoreAt(p.Deaths, frame), p.Final.Deaths)
	a := min(leadshare.ScoreAt(p.Assists, frame), p.Final.Assists)
	row := domain.ScoreboardRaw{
		XUID: p.Final.XUID, Kills: k, Deaths: d, Assists: a,
		PerfectKills: min(countUpTo(p.PerfectKills, frame), p.Final.PerfectKills),
	}
	if p.Final.KDA != nil {
		row.KDA = floatPtr(float64(k) + float64(a)/3 - float64(d))
	}
	if p.Final.PersonalScore != nil {
		row.PersonalScore = floatPtr(float64(leadshare.ScoreAt(p.Score, frame)))
	}
	if p.Final.HeadshotKills != nil && p.HeadshotsKnown {
		row.HeadshotKills = intPtr(min(leadshare.ScoreAt(p.Headshots, frame), *p.Final.HeadshotKills))
	}
	if p.Final.MaxKillingSpree != nil && p.SpreeKnown {
		row.MaxKillingSpree = intPtr(min(maxSpreeAt(p.MaxSpree, frame), *p.Final.MaxKillingSpree))
	}
	row.DamageDealt, row.DamageTaken, row.Accuracy = lateColumnsAt(p, frame, refs)
	return row
}

// maxSpreeAt rend le maximum des valeurs publiées jusqu'à l'image `frame`, toutes manches : la
// série d'une manche retombe à la suivante, la plus longue série du match non.
func maxSpreeAt(ticks []Tick, frame int) int {
	best := 0
	for _, t := range ticks {
		if t.Frame <= frame {
			best = max(best, t.Value)
		}
	}
	return best
}

// countUpTo compte les images de `frames` (dans n importe quel ordre) qui ne dépassent pas `frame`.
func countUpTo(frames []int, frame int) int {
	n := 0
	for _, f := range frames {
		if f <= frame {
			n++
		}
	}
	return n
}

// cumulative est une suite d'événements triés et leurs sommes cumulées.
type cumulative struct {
	frames []int
	sums   []float64
}

// newCumulative trie les événements par image et cumule leurs quantités.
func newCumulative(evs []Event) cumulative {
	sorted := append([]Event(nil), evs...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Frame < sorted[j].Frame })
	c := cumulative{frames: make([]int, len(sorted)), sums: make([]float64, len(sorted))}
	total := 0.0
	for i, e := range sorted {
		total += e.Amount
		c.frames[i], c.sums[i] = e.Frame, total
	}
	return c
}

// at rend la somme des quantités jusqu'à l'image `frame` incluse.
func (c cumulative) at(frame int) float64 {
	i := sort.Search(len(c.frames), func(i int) bool { return c.frames[i] > frame })
	if i == 0 {
		return 0
	}
	return c.sums[i-1]
}

func floatPtr(v float64) *float64 { return &v }
func intPtr(v int) *int           { return &v }
