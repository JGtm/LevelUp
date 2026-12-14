package wire

import (
	"context"
	"log/slog"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/progression/coachadvisor"
)

// coachProfileWindow : fenêtre du profil lue pour choisir les propositions du coach (la fenêtre par défaut
// de la page).
const coachProfileWindow = "90d"

// ToImproveSource rend les mesures « à travailler » du profil d'un joueur (champ `to_improve` du profil par
// dimensions). Une lecture en échec rend rien : le coach garde ses autres signaux.
type ToImproveSource func(ctx context.Context, now time.Time) []coachadvisor.MeasureRef

// newToImproveSource lit le profil du joueur `playerSlug` par le service de la page Ascension.
func newToImproveSource(svc port.PlayerAscensionService, playerSlug string) ToImproveSource {
	return func(ctx context.Context, now time.Time) []coachadvisor.MeasureRef {
		prof, err := svc.Profile(ctx, playerSlug, coachProfileWindow, now)
		if err != nil {
			slog.WarnContext(ctx, "progression: profil par dimensions illisible, aucune mesure à travailler",
				"player", playerSlug, "err", err)
			return nil
		}
		return measuresToImprove(prof)
	}
}

// measuresToImprove joint chaque point « à travailler » à la mesure qui le porte (dimension, unité, position).
// Un point sans mesure retrouvée ou sans position n'est pas servi au coach.
func measuresToImprove(prof *domain.AscensionProfile) []coachadvisor.MeasureRef {
	if prof == nil || !prof.EnoughData {
		return nil
	}
	type found struct {
		dimension string
		measure   domain.AscensionMeasure
	}
	byKey := map[string]found{}
	for _, d := range prof.Dimensions {
		for _, m := range d.Measures {
			byKey[m.Key] = found{dimension: d.Key, measure: m}
		}
	}
	out := make([]coachadvisor.MeasureRef, 0, len(prof.ToImprove))
	for _, h := range prof.ToImprove {
		f, ok := byKey[h.MeasureKey]
		if !ok || f.measure.Position == nil {
			continue
		}
		out = append(out, coachadvisor.MeasureRef{
			Key: h.MeasureKey, Dimension: f.dimension, Unit: f.measure.Unit, Value: h.Value,
			Reference: h.Reference, Position: *f.measure.Position, Kind: h.Kind,
		})
	}
	return out
}
