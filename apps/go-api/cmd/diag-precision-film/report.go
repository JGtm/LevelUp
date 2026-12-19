package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
)

// buildCible est la version du jeu des mesures de référence du plan.
const buildCible = "HI_1_13_0"

type report struct {
	p     *parc
	api   map[string]apiRow
	modes map[string]modeInfo
	effW  map[string]string // effet -> arme (vote)
}

func newReport(p *parc, api map[string]apiRow, modes map[string]modeInfo) *report {
	return &report{p: p, api: api, modes: modes, effW: voteEffectWeapons(p.votes)}
}

func (r *report) mode(match string) modeInfo {
	if m, ok := r.modes[match]; ok {
		return m
	}
	return modeInfo{famille: familleInconnue}
}

func (r *report) apiOf(pl *playerRec) (apiRow, bool) {
	a, ok := r.api[pl.matchID+"|"+normXuid(pl.xuid)]
	return a, ok
}

func fnum(v float64, ok bool) string {
	if !ok || math.IsNaN(v) {
		return ""
	}
	return fmt.Sprintf("%.4f", v)
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func create(path string) (*bufio.Writer, func() error, error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, nil, err
	}
	w := bufio.NewWriter(f)
	return w, func() error {
		if err := w.Flush(); err != nil {
			f.Close()
			return err
		}
		return f.Close()
	}, nil
}

func (r *report) writeJoueurs(path string) error {
	w, done, err := create(path)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, strings.Join([]string{"match_id", "xuid", "build", "jeu", "famille", "shots", "shot_events",
		"film_hits", "messages", "coverage", "duplicates", "sufficient", "api_shots_fired", "api_shots_hit",
		"precision_film", "precision_api", "tirs_apres_fin_manche",
		"tirs_bilan", "touches_bilan", "tirs_approx", "touches_approx", "approx"}, "\t"))
	for _, pl := range r.p.players {
		m := r.mode(pl.matchID)
		a, joined := r.apiOf(pl)
		pf, okF := precision(float64(pl.hits), float64(pl.shots))
		pa, okA := 0.0, false
		af, ah := "", ""
		if joined {
			pa, okA = precision(float64(a.hit), float64(a.fired))
			af, ah = fmt.Sprint(a.fired), fmt.Sprint(a.hit)
		}
		after := ""
		if pl.roundEndKnown {
			after = fmt.Sprint(pl.afterEnd)
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%d\t%d\t%d\t%d\t%.4f\t%.4f\t%d\t%s\t%s\t%s\t%s\t%s\t%d\t%.2f\t%d\t%.2f\t%d\n",
			pl.matchID, pl.xuid, pl.build, m.jeu, m.famille, pl.shots, pl.shotEvents, pl.hits, pl.messages,
			pl.coverage, pl.duplicates, b2i(pl.sufficient), af, ah, fnum(pf, okF), fnum(pa, okA), after,
			pl.filmShots, pl.filmHits, pl.shotsApprox, pl.hitsApprox, b2i(pl.approx()))
	}
	return done()
}

// effectHitsOf répartit les touches d'un joueur par arme déduite de l'effet.
func (r *report) effectHitsOf(pl *playerRec) map[string]int {
	out := map[string]int{}
	for eff, n := range pl.effectHits {
		if w := r.effW[eff]; w != "" {
			out[w] += n
		}
	}
	return out
}

func (r *report) writeArmes(path string) error {
	w, done, err := create(path)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "match_id\txuid\tbuild\tarme\tlibelle\ttirs_ecrits\ttouches_w\ttouches_par_effet")
	for _, pl := range r.p.players {
		byEff := r.effectHitsOf(pl)
		seen := map[string]bool{}
		var ws []string
		for _, set := range []map[string]int{pl.weaponShots, pl.weaponHits, byEff} {
			for k := range set {
				if !seen[k] {
					seen[k] = true
					ws = append(ws, k)
				}
			}
		}
		sort.Strings(ws)
		for _, k := range ws {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%d\t%d\t%d\n", pl.matchID, pl.xuid, pl.build, k,
				r.p.labels[k], pl.weaponShots[k], pl.weaponHits[k], byEff[k])
		}
	}
	return done()
}
