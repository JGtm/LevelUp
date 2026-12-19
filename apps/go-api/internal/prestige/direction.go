package prestige

import (
	"strings"
	"sync"

	"levelup/go-api/internal/analysis/playerdims"
)

// direction.go — le sens d'un objectif : une cible « au moins » (plus haut = mieux, le cas général) ou « au
// plus » (moins est mieux : la distance au coéquipier, la part de morts isolées, les dégâts par frag).
//
// Le sens est une propriété de la MÉTRIQUE, pas de l'objectif : il vient du catalogue des mesures du profil
// (playerdims), qui dit pour chaque mesure si plus haut est mieux. Une seule source, donc le profil et les
// objectifs ne peuvent pas se contredire, et aucune colonne n'est ajoutée aux objectifs déjà enregistrés. Une
// métrique qui n'est pas une mesure du profil est « au moins ».

// Direction est le sens d'une cible.
type Direction string

// Sens d'une cible.
const (
	// DirectionAtLeast : la cible est atteinte quand la valeur est au moins égale à la cible.
	DirectionAtLeast Direction = "at_least"
	// DirectionAtMost : la cible est atteinte quand la valeur est au plus égale à la cible.
	DirectionAtMost Direction = "at_most"
)

var (
	atMostOnce    sync.Once
	atMostMetrics map[string]bool
)

// MetricDirection rend le sens des cibles d'une métrique (alias FieldXxx et espaces ignorés).
func MetricDirection(metric string) Direction {
	atMostOnce.Do(func() {
		atMostMetrics = map[string]bool{}
		for _, m := range playerdims.Catalog() {
			if !m.HigherIsBetter {
				atMostMetrics[m.Key] = true
			}
		}
	})
	if atMostMetrics[strings.TrimSpace(metric)] {
		return DirectionAtMost
	}
	return DirectionAtLeast
}

// Valid dit si d est un sens connu.
func (d Direction) Valid() bool { return d == DirectionAtLeast || d == DirectionAtMost }

// AtMost dit si la cible se tient par le bas (moins est mieux).
func (d Direction) AtMost() bool { return d == DirectionAtMost }

// Reached dit si value atteint target dans ce sens.
func (d Direction) Reached(value, target float64) bool {
	if d == DirectionAtMost {
		return value <= target
	}
	return value >= target
}

// Progress rend l'avancement de value vers target, de 0 à 1. « Au moins » : value / target. « Au plus » :
// target / value, qui vaut 1 dès que la cible est tenue et décroît quand la valeur s'en éloigne par le haut.
// Une valeur nulle ou négative veut dire « pas encore mesuré » (le suivi d'un objectif part de zéro) : aucun
// avancement, dans les deux sens, sans quoi une cible « au plus » paraîtrait tenue avant la première mesure.
// Une cible nulle ou négative rend 0 (sans cible lisible).
func (d Direction) Progress(value, target float64) float64 {
	if target <= 0 || value <= 0 {
		return 0
	}
	if d.Reached(value, target) {
		return 1
	}
	if d == DirectionAtMost {
		return target / value
	}
	return value / target
}

// Harder dit si a est une cible strictement plus dure que b dans ce sens.
func (d Direction) Harder(a, b float64) bool {
	if d == DirectionAtMost {
		return a < b
	}
	return a > b
}

// MetricFloor rend le minimum de l'échelle d'une métrique « au plus » (0 = pas de minimum) : en dessous, une
// cible n'a plus de sens (une part de morts isolées de 0 %, une distance nulle). C'est le pendant du plafond
// (MetricCeiling) des cibles « au moins » : le coach y rabat les cibles qu'il fabrique. Le minimum suit l'unité
// de la mesure du profil.
func MetricFloor(metric string) float64 {
	for _, m := range playerdims.Catalog() {
		if m.Key != strings.TrimSpace(metric) || m.HigherIsBetter {
			continue
		}
		switch m.Unit {
		case playerdims.UnitFraction:
			return metricFloorFraction
		case playerdims.UnitMeters:
			return metricFloorMeters
		}
	}
	return 0
}

// Minimums d'échelle des mesures « au plus » : un point de pourcentage, un demi-mètre.
const (
	metricFloorFraction = 0.01
	metricFloorMeters   = 0.5
)
