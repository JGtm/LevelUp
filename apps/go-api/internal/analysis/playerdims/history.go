package playerdims

import "time"

// Plafonds du nombre de tranches de l'évolution des dimensions : 6 pour les fenêtres de 30 et 90 jours, 12
// pour la saison et 12 mois.
const (
	HistorySlicesShort = 6
	HistorySlicesLong  = 12
	// HistoryMinSlices : en dessous de HistoryMinSlices tranches, il n'y a pas d'évolution à lire.
	HistoryMinSlices = 2
)

// HistorySliceCount rend le nombre de tranches de l'évolution : le plus grand N, au plus le plafond de la
// fenêtre, tel que N tranches comptent chacune au moins MinMatchesPerMeasure matchs en moyenne
// (N x MinMatchesPerMeasure <= matches). Minimum HistoryMinSlices tranches : sous
// HistoryMinSlices x MinMatchesPerMeasure matchs, rien (0) et l'évolution est vide.
func HistorySliceCount(kind WindowKind, matches int) int {
	ceiling := HistorySlicesShort
	if kind == WindowSeason || kind == Window12m {
		ceiling = HistorySlicesLong
	}
	n := min(ceiling, matches/MinMatchesPerMeasure)
	if n < HistoryMinSlices {
		return 0
	}
	return n
}

// HistoryPoint est la valeur d'une dimension sur une tranche : [From, To[ (To inclus pour la dernière
// tranche), `Matches` matchs du joueur dans la tranche.
type HistoryPoint struct {
	From, To time.Time
	// Value est la position de la dimension, calculée sur les matchs de la tranche comme sur la fenêtre.
	Value   float64
	Matches int
}

// SplitRange découpe `r` en `n` tranches contiguës de durée égale.
func SplitRange(r Range, n int) []Range {
	if n < 1 {
		return nil
	}
	step := r.To.Sub(r.From) / time.Duration(n)
	out := make([]Range, n)
	for i := range out {
		out[i] = Range{From: r.From.Add(time.Duration(i) * step), To: r.From.Add(time.Duration(i+1) * step)}
	}
	out[n-1].To = r.To
	return out
}

// History rend, par dimension, la valeur de chaque tranche de `rng`. Chaque tranche est calculée par Build,
// la fonction qui donne la position d'une dimension sur la fenêtre, appliquée aux matchs de la tranche
// (sans fenêtre précédente) : même règle, même minimum de matchs par mesure. Une tranche sans position pour
// la dimension, faute de matchs, est absente plutôt que bruitée. Les points sont du plus ancien au plus
// récent.
func History(in Input, rng Range, slices int) map[DimensionKey][]HistoryPoint {
	out := map[DimensionKey][]HistoryPoint{}
	for i, s := range SplitRange(rng, slices) {
		last := i == slices-1
		var inSlice []MatchRef
		for _, m := range in.Current {
			if !m.StartedAt.Before(s.From) && (m.StartedAt.Before(s.To) || last && !m.StartedAt.After(s.To)) {
				inSlice = append(inSlice, m)
			}
		}
		if len(inSlice) < MinMatchesPerMeasure {
			continue
		}
		prof := Build(Input{XUID: in.XUID, Current: inSlice, Observations: in.Observations, Defs: in.Defs})
		for _, d := range prof.Dimensions {
			if d.Position != nil {
				out[d.Key] = append(out[d.Key], HistoryPoint{From: s.From, To: s.To, Value: *d.Position, Matches: len(inSlice)})
			}
		}
	}
	return out
}
