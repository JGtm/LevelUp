package ascension

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/campaign"
)

// dimension_samples.go — la mesure d'un cap : les valeurs par match d'une dimension du profil. Le cap se
// choisit parmi les six dimensions du Profil et se mesure comme lui, par la position du joueur parmi les
// humains de chaque match (playerdims.DimensionMatchValues) ; aucune autre définition de l'axe n'existe.

// DimensionSamples implémente campaign.SampleProvider pour UN joueur.
type DimensionSamples struct{ sc Scope }

var _ campaign.SampleProvider = (*DimensionSamples)(nil)

// NewDimensionSamples lie la mesure au joueur et au titre de `sc`.
func NewDimensionSamples(sc Scope) *DimensionSamples { return &DimensionSamples{sc: sc} }

// LoadAxisSamples rend, du plus ancien au plus récent, la valeur de la dimension `axis` pour chaque match du
// joueur entre since et until qui en a une. `playlistGroup` est le périmètre du cap (« all », « ranked » ou
// « social », vide = « all ») ; un autre est refusé. Un axe qui n'est pas une dimension (cap d'une ancienne
// version) n'a aucun échantillon. Les mesures du film ne remontent pas au-delà de playerdims.MaxLookbackMonths :
// le début de la fenêtre est rogné d'autant.
func (d *DimensionSamples) LoadAxisSamples(
	ctx context.Context, _, _, axis, playlistGroup string, since, until time.Time,
) ([]float64, error) {
	if !playerdims.IsDimension(axis) {
		return nil, nil
	}
	scope, ok := playerdims.ParseScope(playlistGroup)
	if !ok {
		return nil, fmt.Errorf("ascension: périmètre de cap inconnu %q", playlistGroup)
	}
	if floor := playerdims.LookbackStart(until); since.Before(floor) {
		since = floor
	}
	all, err := d.sc.Dims.PlayerMatches(ctx, d.sc.XUID, since, until)
	if err != nil {
		return nil, fmt.Errorf("ascension: matchs du cap: %w", err)
	}
	matches := playerdims.FilterByScope(all, scope)
	if len(matches) == 0 {
		return nil, nil
	}
	obs, failures := readObservations(ctx, d.sc, matchIDs(matches, nil))
	if len(failures) > 0 {
		// Une série sur moins de mesures que la dimension n'en a ne se compare ni à son départ ni à elle-même
		// d'une lecture à l'autre : mieux vaut pas de série qu'une série fausse.
		errs := make([]error, 0, len(failures))
		for _, f := range failures {
			slog.WarnContext(ctx, "ascension: lecture de mesures illisible, mesure du cap refusée", "read", f.name, "err", f.err)
			errs = append(errs, fmt.Errorf("%s: %w", f.name, f.err))
		}
		return nil, fmt.Errorf("ascension: mesures du cap incomplètes: %w", errors.Join(errs...))
	}
	in := playerdims.Input{XUID: d.sc.XUID, Current: matches, Observations: obs, Defs: definitions(d.sc)}
	return playerdims.DimensionMatchValues(in, playerdims.DimensionKey(axis)), nil
}
