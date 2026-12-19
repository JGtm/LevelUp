package main

import (
	"math"
	"sort"
	"strings"
)

// weaponKeyLen est la longueur de la forme tronquée d'un identifiant d'arme
// ("0x" + 8 chiffres hex) : les 8 chiffres de tête désignent l'arme, la queue
// de 16 chiffres varie selon le tag de variante.
const weaponKeyLen = 10

// roundStateRunning est l'état de `roundClock[].state` pendant lequel la
// manche se joue.
const roundStateRunning = 6

// clockPoint est un échantillon du chrono de manche du document de rejeu.
type clockPoint struct {
	T     int `json:"t"`
	State int `json:"state"`
}

// weaponKey normalise un identifiant d'arme hex (0x..., casse libre) en forme
// tronquée minuscule ; "" si l'identifiant est absent.
func weaponKey(w string) string {
	w = strings.ToLower(strings.TrimSpace(w))
	if w == "" {
		return ""
	}
	if !strings.HasPrefix(w, "0x") {
		w = "0x" + w
	}
	if len(w) > weaponKeyLen {
		w = w[:weaponKeyLen]
	}
	return w
}

// precision renvoie touches/tirs ; ok=false quand il n'y a aucun tir.
func precision(hits, shots float64) (float64, bool) {
	if shots <= 0 {
		return 0, false
	}
	return hits / shots, true
}

// roundEnd renvoie le temps de la dernière transition de l'état « en jeu »
// vers un autre état ; ok=false s'il n'y en a pas.
func roundEnd(clock []clockPoint) (int, bool) {
	end, ok := 0, false
	for i := 1; i < len(clock); i++ {
		if clock[i-1].State == roundStateRunning && clock[i].State != roundStateRunning {
			end, ok = clock[i].T, true
		}
	}
	return end, ok
}

// countAfter compte les temps strictement postérieurs à end.
func countAfter(times []int, end int) int {
	n := 0
	for _, t := range times {
		if t > end {
			n++
		}
	}
	return n
}

// dominantWeapon renvoie l'arme qui a le plus de tirs écrits et sa part du
// total ; l'égalité se tranche par l'identifiant (ordre stable).
func dominantWeapon(byWeapon map[string]int, total int) (string, float64) {
	best, bestN := "", 0
	for w, n := range byWeapon {
		if w == "" {
			continue
		}
		if n > bestN || (n == bestN && w < best) {
			best, bestN = w, n
		}
	}
	if best == "" || total <= 0 {
		return "", 0
	}
	return best, float64(bestN) / float64(total)
}

// weaponPrecision rapporte les touches de l'arme à ses tirs écrits corrigés du
// rapport tirs numérotés / tirs écrits du joueur (les tirs non écrits sont
// supposés répartis comme les écrits).
func weaponPrecision(hitsW, shotsW, shots, shotEvents int) (float64, bool) {
	if shotEvents <= 0 || shotsW <= 0 || shots <= 0 {
		return 0, false
	}
	return precision(float64(hitsW), float64(shotsW)*float64(shots)/float64(shotEvents))
}

// voteEffectWeapons donne à chaque effet l'arme majoritaire de ses touches ;
// égalité tranchée par l'identifiant d'arme le plus petit.
func voteEffectWeapons(votes map[string]map[string]int) map[string]string {
	out := make(map[string]string, len(votes))
	for eff, byW := range votes {
		best, bestN := "", 0
		for w, n := range byW {
			if n > bestN || (n == bestN && w < best) {
				best, bestN = w, n
			}
		}
		if best != "" {
			out[eff] = best
		}
	}
	return out
}

// median renvoie la médiane (NaN pour une liste vide).
func median(v []float64) float64 {
	if len(v) == 0 {
		return math.NaN()
	}
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	n := len(s)
	if n%2 == 1 {
		return s[n/2]
	}
	return (s[n/2-1] + s[n/2]) / 2
}

// shareWithin renvoie la part des valeurs <= tol.
func shareWithin(v []float64, tol float64) float64 {
	if len(v) == 0 {
		return math.NaN()
	}
	n := 0
	for _, x := range v {
		if x <= tol {
			n++
		}
	}
	return float64(n) / float64(len(v))
}
