// SquadProfileProvider des objectifs d'escouade : les six dimensions du profil de chaque membre suivi.
//
// Chaque membre est lu par le service du profil (le même que la page Profil : fenêtre par défaut,
// périmètre « tout »), jamais recalculé ici. Un membre sans profil suivi (ami hors application), au profil
// en construction ou illisible n'est pas dans le résultat : il se sert « non mesuré » et ne compte pas dans
// la moyenne d'escouade. Le coût d'une lecture est une lecture de profil par membre suivi (une escouade
// compte quelques membres) ; chaque appel du fournisseur lit chaque membre une fois.

package wire

import (
	"context"
	"log/slog"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/prestige"
)

// squadDimensionsProvider lit les dimensions des membres par le service du profil.
type squadDimensionsProvider struct {
	players func() ([]domain.PlayerSummary, error) // annuaire (xuid -> slug)
	profile port.PlayerAscensionService
	now     func() time.Time
}

// NewSquadDimensionsProvider construit le fournisseur.
func NewSquadDimensionsProvider(players func() ([]domain.PlayerSummary, error), profile port.PlayerAscensionService) *squadDimensionsProvider {
	return &squadDimensionsProvider{players: players, profile: profile, now: time.Now}
}

var _ prestige.SquadProfileProvider = (*squadDimensionsProvider)(nil)

// MemberDimensions rend, par xuid de membre mesuré, la position de chacune de ses dimensions mesurées.
func (p *squadDimensionsProvider) MemberDimensions(ctx context.Context, rosterXUIDs []string, _ string) (map[string]prestige.SquadDimensionValues, error) {
	if len(rosterXUIDs) == 0 || p.players == nil || p.profile == nil {
		return nil, nil
	}
	players, err := p.players()
	if err != nil {
		return nil, err
	}
	slugByXUID := make(map[string]string, len(players))
	for _, pl := range players {
		if pl.XUID != "" {
			slugByXUID[pl.XUID] = pl.PlayerSlug
		}
	}
	now := p.now()
	out := make(map[string]prestige.SquadDimensionValues, len(rosterXUIDs))
	for _, xuid := range rosterXUIDs {
		slug := slugByXUID[xuid]
		if slug == "" {
			continue // membre hors application : pas de profil
		}
		prof, err := p.profile.Profile(ctx, slug, "", now)
		if err != nil {
			slog.WarnContext(ctx, "prestige: profil d'un membre d'escouade illisible, servi non mesuré", "slug", slug, "err", err)
			continue
		}
		if vals := measuredDimensions(prof); len(vals) > 0 {
			out[xuid] = vals
		}
	}
	slog.DebugContext(ctx, "prestige: squad member dimensions", "roster", len(rosterXUIDs), "measured", len(out))
	return out, nil
}

// measuredDimensions garde les dimensions positionnées d'un profil qui a assez de matchs.
func measuredDimensions(prof *domain.AscensionProfile) prestige.SquadDimensionValues {
	if prof == nil || !prof.EnoughData {
		return nil
	}
	vals := prestige.SquadDimensionValues{}
	for _, d := range prof.Dimensions {
		if d.Position != nil {
			vals[d.Key] = *d.Position
		}
	}
	return vals
}
