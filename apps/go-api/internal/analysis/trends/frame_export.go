package trends

import (
	"time"

	"levelup/go-api/internal/domain"
)

// Seuils du cadre, exposés aux paquets qui bâtissent d'autres grilles mois et horizons sur le même
// cadre (carte « Précision par arme ») : une seule définition, jamais de copie.
const (
	// MinMatchesMonth : matchs requis pour qu'un mois porte une valeur.
	MinMatchesMonth = minMatchesMonth
	// MinMatchesCompare : matchs requis de part et d'autre pour comparer un horizon à la période d'avant.
	MinMatchesCompare = minMatchesCompare
)

// Frame est le cadre de fenêtres de la page (12 mois locaux, horizons 365, 90, 30 et 7 jours avec leur
// période d'avant), exposé pour évaluer d'autres valeurs sur les mêmes fenêtres que la matrice.
type Frame struct{ f *frame }

// NewFrame découpe scope en mois et horizons dans le fuseau loc ; les matchs postérieurs à now sont
// ignorés. Seuls Match.ID et Match.Start comptent pour le découpage.
func NewFrame(scope []Match, now time.Time, loc *time.Location) *Frame {
	if loc == nil {
		loc = time.UTC
	}
	return &Frame{f: newFrame(upTo(scope, now), now, loc)}
}

// MonthMatches retourne les matchs du mois i (0 = le plus ancien, 11 = le mois courant).
func (fr *Frame) MonthMatches(i int) []Match { return fr.f.months[i].matches }

// HorizonMatches retourne l'horizon i (0 = le plus long) : sa durée en jours, ses matchs et ceux de la
// période d'avant.
func (fr *Frame) HorizonMatches(i int) (days int, cur, prev []Match) {
	w := fr.f.hor[i]
	return w.days, w.cur, w.prev
}

// Cells évalue eval sur chaque mois puis chaque horizon : valeur d'un mois dès MinMatchesMonth matchs,
// d'un horizon dès 1 match, comparaison dès MinMatchesCompare de part et d'autre. better donne le sens
// du z (1 : plus haut est mieux).
func (fr *Frame) Cells(better int, eval func([]Match) (float64, bool)) (
	[]domain.TrendsMonthCell, []domain.TrendsHorizonCell,
) {
	d := indicator{better: better, eval: eval}
	months, sd := monthCells(d, fr.f)
	return months, horizonCells(d, fr.f, sd)
}
