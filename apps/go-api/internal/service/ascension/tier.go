package ascension

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"sort"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/sync/skill"
)

// Nombre maximal de composantes proposées pour atteindre le palier suivant.
const maxTierComponents = 3

var romanSubTier = map[int]string{1: "I", 2: "II", 3: "III", 4: "IV", 5: "V", 6: "VI"}

func tierLabel(t *skill.SkillTier, sub int, loc i18n.Locale) string {
	name := t.Label.Pick(loc)
	if r, ok := romanSubTier[sub]; ok && sub > 0 {
		return fmt.Sprintf("%s %s", name, r)
	}
	return name
}

// nextTierOf rend le palier suivant celui de `mu` (règle : skill.NextSubTier) ; ok faux au sommet ou hors de
// l'échelle.
func nextTierOf(mu float64) (next domain.AscensionTierRef, ok bool, labels func(i18n.Locale) (string, string)) {
	c, n, ok := skill.NextSubTier(mu)
	if !ok {
		return next, false, nil
	}
	next.Value = n.Lower
	return next, true, func(l i18n.Locale) (string, string) { return tierLabel(c.Tier, c.Sub, l), tierLabel(n.Tier, n.Sub, l) }
}

// nextTier rend le prochain palier de la note LUSR et les composantes où le joueur gagnerait le plus en
// égalant le haut de ses propres résultats de la fenêtre (les maxTierComponents premières, dans le palier),
// puis les leviers : toutes les composantes à gain, du plus gros au plus petit, dont les deux premières sont
// le levier principal et le deuxième. Sans note fiable ou au sommet : nil. La note LUSR seule est servie : la
// route n'a pas de filtre de liste de parties, le rang CSR n'est donc pas proposé.
func (s *Service) nextTier(ctx context.Context, sc Scope, windowIDs []string, loc i18n.Locale) (*domain.AscensionNextTier, []domain.AscensionComponentGain) {
	lusr, err := sc.Dims.LatestLUSR(ctx)
	if err != nil {
		slog.WarnContext(ctx, "ascension: note LUSR illisible", "err", err)
		return nil, nil
	}
	if lusr.MatchesCount < skill.MinMatchesForRating {
		return nil, nil
	}
	next, ok, labels := nextTierOf(lusr.Mu)
	if !ok {
		return nil, nil
	}
	var cur domain.AscensionTierRef
	cur.Label, next.Label = labels(loc)
	cur.Value = lusr.Mu
	out := &domain.AscensionNextTier{
		Scale: "lusr", Current: cur, Next: next, Gap: next.Value - lusr.Mu,
		Components: []domain.AscensionComponentGain{},
	}
	aggs, err := sc.Dims.LUSRComponentsForMatches(ctx, windowIDs)
	if err != nil {
		slog.WarnContext(ctx, "ascension: composantes LUSR illisibles", "err", err)
		return out, nil
	}
	var gains []domain.AscensionComponentGain
	for _, a := range aggs {
		w, known := skill.CompositeWeights[a.Name]
		if !known || a.Avg == nil || a.Top20 == nil || *a.Top20 <= *a.Avg {
			continue
		}
		g := ratingGain(w, *a.Top20-*a.Avg)
		gains = append(gains, domain.AscensionComponentGain{
			Key: a.Name, Label: i18n.Msg(loc, "ascension.component."+a.Name, nil), Gain: g, Matches: matchesToGap(out.Gap, g),
		})
	}
	sort.SliceStable(gains, func(i, j int) bool {
		if gains[i].Gain != gains[j].Gain {
			return gains[i].Gain > gains[j].Gain
		}
		return gains[i].Key < gains[j].Key
	})
	out.Components = gains[:min(len(gains), maxTierComponents)]
	return out, gains
}

// matchesToGap rend le nombre de matchs qu'il faut, au gain par match donné, pour combler l'écart au palier
// suivant (arrondi au supérieur). Nil sans gain positif ou sans écart : le nombre ne se calcule pas honnêtement.
func matchesToGap(gap, gain float64) *int {
	if gain <= 0 || gap <= 0 {
		return nil
	}
	n := int(math.Ceil(gap / gain))
	return &n
}

// ratingGain convertit un écart de composante (échelle [0,1]) en points de note par match : le composite est
// la moyenne des composantes pondérée par CompositeWeights (renormalisée par leur somme), et la note bouge de
// KElo fois l'écart du composite. Sans cette conversion le gain restait dans l'unité du composite, des
// centièmes affichés « +0,0 pts » à côté d'un écart de palier en points de note.
func ratingGain(weight, spread float64) float64 {
	total := 0.0
	for _, w := range skill.CompositeWeights {
		total += w
	}
	return skill.KElo * weight / total * spread
}
