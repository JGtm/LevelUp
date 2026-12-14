// Package lusrread porte les lectures de la note LUSR d'un joueur que le coach, les campagnes et
// l'orientation d'escouade consomment après une synchronisation : la note et son prochain sous-palier, sa
// tendance, et la performance par composante.
package lusrread

// coach_input.go — ce que le coach lit de la note LUSR d'un joueur après une synchronisation : la note,
// le prochain sous-palier et la tendance lissée de la note sur la fenêtre d'observation.

import (
	"context"
	"fmt"
	"math"
	"time"

	"levelup/go-api/internal/analysis/temporal"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/progression/coach"
	"levelup/go-api/internal/sync/skill"
)

const (
	// lusrTrendMetric nomme la tendance de la note LUSR dans LOWESSTrend.Component.
	lusrTrendMetric = "mu"
	// lusrTrendAlpha : lissage LOWESS (fenêtre d'environ 30 % de la série).
	lusrTrendAlpha = 0.3
	// lusrTrendMinPoints : en dessous, le lissage n'est pas fiable et aucune tendance n'est rendue.
	lusrTrendMinPoints = 3
	// lusrReadTimeout borne chaque lecture de la note.
	lusrReadTimeout = 10 * time.Second
)

// LUSRSource lit la note LUSR d'un joueur : la dernière note avec le nombre de matchs notés, et la série
// des notes d'une fenêtre en ordre chronologique.
type LUSRSource interface {
	LatestLUSR(ctx context.Context) (port.ProfileLUSR, error)
	LUSRSeries(ctx context.Context, since, until time.Time) ([]float64, error)
}

// LoadCoachInput rend la note du joueur, son prochain sous-palier et la tendance de sa note sur les
// `windowDays` jours qui précèdent `now`. Sous skill.MinMatchesForRating matchs notés, seule la note est
// rendue : ni palier ni tendance. La tendance n'est rendue qu'avec au moins trois points.
func LoadCoachInput(ctx context.Context, src LUSRSource, windowDays int, now time.Time) (coach.LUSRSnapshot, []coach.LOWESSTrend, error) {
	readCtx, cancel := context.WithTimeout(ctx, lusrReadTimeout)
	defer cancel()
	lusr, err := src.LatestLUSR(readCtx)
	if err != nil {
		return coach.LUSRSnapshot{}, nil, fmt.Errorf("lecture de la note LUSR: %w", err)
	}
	snap := coach.LUSRSnapshot{Mu: lusr.Mu}
	if lusr.MatchesCount < skill.MinMatchesForRating {
		return snap, nil, nil
	}
	snap.NextTierName, snap.NextTierMu = nextSubTier(lusr.Mu)

	seriesCtx, cancelSeries := context.WithTimeout(ctx, lusrReadTimeout)
	defer cancelSeries()
	series, err := src.LUSRSeries(seriesCtx, now.AddDate(0, 0, -windowDays), now)
	if err != nil {
		return coach.LUSRSnapshot{}, nil, fmt.Errorf("lecture de la série LUSR: %w", err)
	}
	trend, ok := lusrTrend(series)
	if !ok {
		return snap, nil, nil
	}
	return snap, []coach.LOWESSTrend{trend}, nil
}

// lusrTrend rend la tendance de la série (ancien vers récent) : la différence entre le dernier et le
// premier point lissé, en points de rating, et le nombre de points lus. ok est faux sous trois points ou
// quand le lissage ne rend aucune valeur.
func lusrTrend(series []float64) (coach.LOWESSTrend, bool) {
	if len(series) < lusrTrendMinPoints {
		return coach.LOWESSTrend{}, false
	}
	smoothed := temporal.LowessSmooth(series, lusrTrendAlpha)
	first, last := math.NaN(), math.NaN()
	for _, v := range smoothed {
		if !math.IsNaN(v) {
			first = v
			break
		}
	}
	for i := len(smoothed) - 1; i >= 0; i-- {
		if !math.IsNaN(smoothed[i]) {
			last = smoothed[i]
			break
		}
	}
	if math.IsNaN(first) || math.IsNaN(last) {
		return coach.LOWESSTrend{}, false
	}
	return coach.LOWESSTrend{Component: lusrTrendMetric, Slope: last - first, Window: len(series)}, true
}

// nextSubTier rend le libellé et l'entrée du sous-palier qui suit celui de `mu` (règle : skill.NextSubTier).
// Une note hors de l'échelle vise le premier sous-palier ; au sommet de l'échelle, le libellé est vide.
func nextSubTier(mu float64) (label string, lower float64) {
	if tier, _ := skill.GetTierForRating(mu); tier == nil {
		first := &skill.SkillTiers[0]
		return subTierLabel(first.Name, 1), first.MinRating
	}
	_, next, ok := skill.NextSubTier(mu)
	if !ok {
		return "", 0
	}
	return subTierLabel(next.Tier.Name, next.Sub), next.Lower
}

// subTierLabel rend « Gold II » : le nom canonique du palier et le chiffre romain du sous-palier.
func subTierLabel(name string, sub int) string {
	roman := [...]string{"", "I", "II", "III", "IV", "V", "VI"}
	if sub <= 0 || sub >= len(roman) {
		return name
	}
	return name + " " + roman[sub]
}
