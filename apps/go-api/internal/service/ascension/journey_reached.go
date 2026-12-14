package ascension

import (
	"math"
	"strconv"
	"strings"

	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
)

// journeyDetailSeparator sépare les éléments d'un détail de ligne du journal.
const journeyDetailSeparator = " · "

// journeyReachedDetail écrit la cible atteinte d'un objectif terminé. Vide quand la cible est inconnue : une
// valeur inventée placerait un chiffre faux dans le journal. La valeur réellement atteinte n'est pas conservée
// et la métrique n'a pas d'unité fiable : la cible s'écrit dans l'échelle de sa métrique, sans unité.
func journeyReachedDetail(o port.JourneyObjective, loc i18n.Locale) string {
	if o.Target <= 0 {
		return ""
	}
	params := i18n.Params{"value": formatJourneyNumber(o.Target, loc)}
	if o.Direction.AtMost() {
		return i18n.Msg(loc, "ascension.journey.reached_at_most", params)
	}
	return i18n.Msg(loc, "ascension.journey.reached", params)
}

// formatJourneyNumber écrit un nombre avec deux décimales au plus et le séparateur décimal de la langue.
func formatJourneyNumber(v float64, loc i18n.Locale) string {
	s := strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
	return strings.Replace(s, ".", i18n.Msg(loc, "ascension.journey.decimal_separator", nil), 1)
}

// joinJourneyDetail assemble les éléments non vides d'un détail.
func joinJourneyDetail(parts ...string) string {
	kept := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, journeyDetailSeparator)
}
