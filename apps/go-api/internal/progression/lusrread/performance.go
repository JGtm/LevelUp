package lusrread

// performance.go — la performance d'un joueur par composante LUSR (les huit composantes de skill.CompositeWeights),
// lue par les campagnes (axe qui n'est plus un levier) et par l'orientation d'escouade (axe le plus faible).

import (
	"context"
	"fmt"
	"sort"
	"time"

	"levelup/go-api/internal/port"
	"levelup/go-api/internal/sync/skill"
)

const (
	// PerformanceWindowDays : fenêtre sur laquelle le nombre de matchs du joueur est compté.
	PerformanceWindowDays = 30
	// PerformanceMinMatches : nombre de matchs de la fenêtre sous lequel la performance n'est pas rendue.
	PerformanceMinMatches = 30
	// performanceReadTimeout borne chaque lecture.
	performanceReadTimeout = 10 * time.Second
)

// PerformanceSource lit ce que la performance par composante assemble.
type PerformanceSource interface {
	// CountWindowMatches compte les matchs distincts du joueur dans la fenêtre.
	CountWindowMatches(ctx context.Context, xuid string, since, until time.Time) (int, error)
	// LatestLUSR rend la dernière note LUSR et le nombre de matchs notés.
	LatestLUSR(ctx context.Context) (port.ProfileLUSR, error)
	// LUSRComponents rend l'agrégat de chaque composante LUSR du joueur.
	LUSRComponents(ctx context.Context) ([]port.ProfileComponentAggregate, error)
}

// Component est la performance moyenne d'un joueur sur une composante LUSR, entre 0 et 1.
type Component struct {
	Name       string
	Weight     float64
	CurrentAvg float64
}

// LoadPerformance rend les huit composantes du joueur, les plus pondérées d'abord ; une composante sans
// mesure vaut 0. Rend nil, sans erreur, quand la performance n'est pas lisible : moins de
// PerformanceMinMatches matchs dans la fenêtre, moins de skill.MinMatchesForRating matchs notés, ou note
// hors de l'échelle des paliers. Une lecture qui échoue est rendue en erreur.
func LoadPerformance(ctx context.Context, src PerformanceSource, xuid string, now time.Time) ([]Component, error) {
	readCtx, cancel := context.WithTimeout(ctx, performanceReadTimeout)
	defer cancel()
	count, err := src.CountWindowMatches(readCtx, xuid, now.AddDate(0, 0, -PerformanceWindowDays), now)
	if err != nil {
		return nil, fmt.Errorf("décompte des matchs de la fenêtre: %w", err)
	}
	if count < PerformanceMinMatches {
		return nil, nil
	}
	lusr, err := src.LatestLUSR(readCtx)
	if err != nil {
		return nil, fmt.Errorf("lecture de la note LUSR: %w", err)
	}
	if lusr.MatchesCount < skill.MinMatchesForRating {
		return nil, nil
	}
	if tier, _ := skill.GetTierForRating(lusr.Mu); tier == nil {
		return nil, nil
	}
	aggregates, err := src.LUSRComponents(readCtx)
	if err != nil {
		return nil, fmt.Errorf("lecture des composantes LUSR: %w", err)
	}
	avg := make(map[string]float64, len(aggregates))
	for _, a := range aggregates {
		if a.N > 0 && a.Avg != nil {
			avg[a.Name] = *a.Avg
		}
	}
	out := make([]Component, 0, len(skill.CompositeWeights))
	for name, weight := range skill.CompositeWeights {
		out = append(out, Component{Name: name, Weight: weight, CurrentAvg: avg[name]})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Weight != out[j].Weight {
			return out[i].Weight > out[j].Weight
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}
