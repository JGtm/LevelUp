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

// ToImproveSource rend ce que le profil d'un joueur donne au coach : ses leviers de la note (champ `levers`)
// et ses mesures « à travailler » (champ `to_improve`). Une lecture en échec rend rien : le coach garde ses
// autres signaux.
type ToImproveSource func(ctx context.Context, now time.Time) coachadvisor.ProfileInput

// newToImproveSource lit le profil du joueur `playerSlug` par le service de la page Ascension.
func newToImproveSource(svc port.PlayerAscensionService, playerSlug string) ToImproveSource {
	return func(ctx context.Context, now time.Time) coachadvisor.ProfileInput {
		prof, err := svc.Profile(ctx, playerSlug, coachProfileWindow, now)
		if err != nil {
			slog.WarnContext(ctx, "progression: profil par dimensions illisible, aucune mesure à travailler",
				"player", playerSlug, "err", err)
			return coachadvisor.ProfileInput{}
		}
		return coachadvisor.ProfileInput{Levers: leversOf(prof), Measures: measuresToImprove(prof)}
	}
}

// leversOf rend les leviers de la note du profil, du plus gros gain au plus petit, chacun avec ses sous-leviers
// dans l'ordre servi (même chemin que measuresToImprove : la mesure du profil qui porte la clé, avec sa
// dimension et son unité). Un sous-levier sans mesure retrouvée ne sert pas le coach. Un profil sans assez de
// données n'a pas de levier.
func leversOf(prof *domain.AscensionProfile) []coachadvisor.LeverRef {
	if prof == nil || !prof.EnoughData {
		return nil
	}
	byKey := measuresByKey(prof)
	out := make([]coachadvisor.LeverRef, 0, len(prof.Levers))
	for _, l := range prof.Levers {
		ref := coachadvisor.LeverRef{Component: l.Key, Gain: l.Gain}
		for _, s := range l.SubLevers {
			f, ok := byKey[s.Key]
			if !ok || f.measure.Position == nil {
				continue
			}
			ref.Subs = append(ref.Subs, coachadvisor.MeasureRef{
				Key: s.Key, Dimension: f.dimension, Unit: f.measure.Unit, Value: s.Value,
				Reference: s.Reference, Position: s.Position, Kind: coachadvisor.MeasureKindLevel,
			})
		}
		out = append(out, ref)
	}
	return out
}

// foundMeasure est une mesure du profil et la dimension qui la porte.
type foundMeasure struct {
	dimension string
	measure   domain.AscensionMeasure
}

// measuresByKey indexe les mesures du profil par clé.
func measuresByKey(prof *domain.AscensionProfile) map[string]foundMeasure {
	byKey := map[string]foundMeasure{}
	for _, d := range prof.Dimensions {
		for _, m := range d.Measures {
			byKey[m.Key] = foundMeasure{dimension: d.Key, measure: m}
		}
	}
	return byKey
}

// measuresToImprove joint chaque point « à travailler » à la mesure qui le porte (dimension, unité, position).
// Un point sans mesure retrouvée ou sans position n'est pas servi au coach.
func measuresToImprove(prof *domain.AscensionProfile) []coachadvisor.MeasureRef {
	if prof == nil || !prof.EnoughData {
		return nil
	}
	byKey := measuresByKey(prof)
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
