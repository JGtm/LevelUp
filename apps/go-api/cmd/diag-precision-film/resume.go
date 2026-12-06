package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// gapStats : part des écarts <= 3 points et écart médian (en points).
func gapLine(label string, gaps []float64) string {
	return fmt.Sprintf("%s : %d joueurs, %.1f %% a un écart <= 3 pts, écart médian %.2f pt\n",
		label, len(gaps), 100*shareWithin(gaps, 0.03), 100*median(gaps))
}

// resume calcule les mesures (a) à (d) de l'item 0.1 du plan.
func (r *report) resume() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "Documents : %d matchs, %d lignes joueur\n\n", len(r.p.buildOf), len(r.p.players))
	sb.WriteString(r.mesureA())
	sb.WriteString(r.mesureB())
	sb.WriteString(r.mesureC())
	sb.WriteString(r.mesureD())
	sb.WriteString(r.mesureE())
	return sb.String()
}

func (r *report) mesureA() string {
	var fiesta, slayer, classique []float64
	for _, pl := range r.p.players {
		a, ok := r.apiOf(pl)
		if !ok || pl.build != buildCible || a.fired < 20 || pl.shots <= 0 {
			continue
		}
		pf, _ := precision(float64(pl.hits), float64(pl.shots))
		pa, _ := precision(float64(a.hit), float64(a.fired))
		gap := math.Abs(pf - pa)
		m := r.mode(pl.matchID)
		// La Fiesta prime : « Fiesta:Slayer on … » donne le jeu « Slayer » une fois
		// le préfixe retiré, mais reste un match Fiesta.
		switch {
		case m.famille == familleFiesta:
			fiesta = append(fiesta, gap)
		case isSlayerClassique(m.jeu):
			slayer = append(slayer, gap)
			classique = append(classique, gap)
		case m.famille == familleClassique:
			classique = append(classique, gap)
		}
	}
	return "(a) " + buildCible + ", api_shots_fired >= 20, shots > 0, joints à l'API\n" +
		gapLine("  fiesta", fiesta) + gapLine("  slayer classique", slayer) + gapLine("  classique (non-fiesta)", classique) + "\n"
}

type wStat struct{ api, film, gap []float64 }

func (r *report) mesureB() string {
	groups := map[string]*wStat{}
	for _, pl := range r.p.players {
		a, ok := r.apiOf(pl)
		if !ok || !pl.sufficient || a.fired < 30 {
			continue
		}
		w, share := dominantWeapon(pl.weaponShots, pl.totalShots)
		if w == "" || share < 0.8 {
			continue
		}
		pf, okF := weaponPrecision(pl.weaponHits[w], pl.weaponShots[w], pl.shots, pl.shotEvents)
		pa, okA := precision(float64(a.hit), float64(a.fired))
		if !okF || !okA {
			continue
		}
		g := groups[w]
		if g == nil {
			g = &wStat{}
			groups[w] = g
		}
		g.api, g.film, g.gap = append(g.api, pa), append(g.film, pf), append(g.gap, math.Abs(pf-pa))
	}
	var keys []string
	for k, g := range groups {
		if len(g.gap) >= 10 {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool { return len(groups[keys[i]].gap) > len(groups[keys[j]].gap) })
	var sb strings.Builder
	sb.WriteString("(b) toutes versions, sufficient, arme dominante >= 80 % des tirs écrits, api_shots_fired >= 30, groupes >= 10 joueurs\n")
	for _, k := range keys {
		g := groups[k]
		fmt.Fprintf(&sb, "  %s %-22s %5d joueurs, API médiane %.1f %% (moyenne %.1f %%), film médiane %.1f %% (moyenne %.1f %%), écart médian %.2f pt\n",
			k, r.p.labels[k], len(g.gap), 100*median(g.api), 100*mean(g.api), 100*median(g.film), 100*mean(g.film), 100*median(g.gap))
	}
	return sb.String() + "\n"
}

func mean(v []float64) float64 {
	if len(v) == 0 {
		return math.NaN()
	}
	s := 0.0
	for _, x := range v {
		s += x
	}
	return s / float64(len(v))
}

func (r *report) mesureC() string {
	total, withW, withEff := 0, 0, 0
	for match, effs := range r.p.docEffects {
		if r.p.buildOf[match] != buildCible || r.mode(match).famille != familleFiesta {
			continue
		}
		for k, n := range effs {
			eff, w := splitEffectKey(k)
			total += n
			if w != "" {
				withW += n
			}
			if r.effW[eff] != "" {
				withEff += n
			}
		}
	}
	pct := func(n int) float64 {
		if total == 0 {
			return math.NaN()
		}
		return 100 * float64(n) / float64(total)
	}
	return fmt.Sprintf("(c) touches des matchs Fiesta %s : %d ; avec champ w %d (%.2f %%) ; avec arme par l'effet (vote) %d (%.2f %%)\n\n",
		buildCible, total, withW, pct(withW), withEff, pct(withEff))
}

func (r *report) mesureD() string {
	var all, known []float64
	nPlayers, nAfter, nShots := 0, 0, 0
	for _, pl := range r.p.players {
		if !pl.roundEndKnown {
			continue
		}
		nPlayers++
		nShots += pl.totalShots
		nAfter += pl.afterEnd
		if pl.afterEnd > 0 {
			known = append(known, float64(pl.afterEnd))
		}
		all = append(all, float64(pl.afterEnd))
	}
	return fmt.Sprintf("(d) tirs écrits après la fin de manche : %d joueurs avec fin connue, %d tirs écrits dont %d après la fin ; %d joueurs en ont au moins un, médiane parmi eux %.1f ; moyenne par joueur %.3f\n",
		nPlayers, nShots, nAfter, len(known), median(known), mean(all))
}
