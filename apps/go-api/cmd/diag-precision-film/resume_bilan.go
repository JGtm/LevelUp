package main

import (
	"fmt"
	"math"
	"strings"
)

// seuilEntreeBilan est le nombre minimal de tirs de l'API (api_shots_fired) pour qu'un joueur entre
// dans la mesure (E) ; ecartBilan, l'ecart de precision toleré (critère du plan : 3 points).
const (
	seuilEntreeBilan = 30
	ecartBilan       = 0.03
)

// approx dit que le bilan du joueur doit une part de ses tirs ou de ses touches à une approximation.
func (pl *playerRec) approx() bool { return pl.shotsApprox > 0 || pl.hitsApprox > 0 }

// precisionBilan est la précision film du bilan par arme : touches (coefficients compris) sur tirs.
func (pl *playerRec) precisionBilan() (float64, bool) {
	return precision(pl.filmHits, float64(pl.filmShots))
}

// caseBilan accumule les écarts d'une famille de mode, séparés par indicateur approx.
type caseBilan struct{ oui, non []float64 }

func (c *caseBilan) add(gap float64, approx bool) {
	if approx {
		c.oui = append(c.oui, gap)
	} else {
		c.non = append(c.non, gap)
	}
}

func (c *caseBilan) tous() []float64 { return append(append([]float64(nil), c.oui...), c.non...) }

func ligneCase(label string, gaps []float64) string {
	if len(gaps) == 0 {
		return fmt.Sprintf("      %-8s 0 joueur\n", label)
	}
	return fmt.Sprintf("      %-8s %5d joueurs, %.1f %% à 3 pts ou moins de l'API, écart médian %.2f pt\n",
		label, len(gaps), 100*shareWithin(gaps, ecartBilan), 100*median(gaps))
}

// mesureE : part des joueurs dont la précision film (bilan par arme) est à 3 points ou moins de
// celle de l'API, par famille de mode (celle de classifyMode : fiesta si le pair_name le dit) et
// par indicateur approx. Deux coupes affichées côte à côte : tous les joueurs du bilan, puis ceux
// que le décodeur déclare `sufficient`.
func (r *report) mesureE() string {
	coupes := []struct {
		titre string
		garde func(*playerRec) bool
	}{
		{"tous les joueurs", func(*playerRec) bool { return true }},
		{"sufficient seulement", func(pl *playerRec) bool { return pl.sufficient }},
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "(E) précision du bilan par arme, écart <= 3 pts à l'API ; entrée : api_shots_fired >= %d, tirs du bilan > 0, joints à l'API, toutes versions\n", seuilEntreeBilan)
	for _, c := range coupes {
		parFamille := map[string]*caseBilan{}
		for _, pl := range r.p.players {
			a, ok := r.apiOf(pl)
			pf, okF := pl.precisionBilan()
			if !ok || a.fired < seuilEntreeBilan || !okF || !c.garde(pl) {
				continue
			}
			pa, _ := precision(float64(a.hit), float64(a.fired))
			fam := r.mode(pl.matchID).famille
			if parFamille[fam] == nil {
				parFamille[fam] = &caseBilan{}
			}
			parFamille[fam].add(math.Abs(pf-pa), pl.approx())
		}
		fmt.Fprintf(&sb, "  %s\n", c.titre)
		for _, fam := range []string{familleFiesta, familleClassique, familleInconnue} {
			cb := parFamille[fam]
			if cb == nil {
				cb = &caseBilan{}
			}
			fmt.Fprintf(&sb, "    %s\n", fam)
			sb.WriteString(ligneCase("approx", cb.oui))
			sb.WriteString(ligneCase("exact", cb.non))
			sb.WriteString(ligneCase("tous", cb.tous()))
		}
	}
	return sb.String() + "\n"
}
