package highlights

import (
	"context"
	"fmt"
	"log/slog"

	detector "levelup/go-api/internal/analysis/highlights"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
)

// view.go — LES TEMPS FORTS D'UN MATCH POUR L'API (GET .../matches/{match_id}/highlights) : le fichier du
// match, ceux du joueur de la page et de ses amis, leurs noms résolus et les libellés dans la langue de la requête.

// View implémente port.MatchHighlightsService.
type View struct {
	reader   port.HighlightsReader
	names    port.GamertagResolver
	audience *Audience
}

var _ port.MatchHighlightsService = (*View)(nil)

// NewView construit le service. `reader` nil : le titre ne produit pas de temps forts, chaque appel rend
// games.ErrCapabilityNotSupported. `names` nil : les moments sont servis sans gamertag. `audience` dit de quels joueurs
// les moments sont servis (le joueur de la page et ses amis) ; nil, aucun.
func NewView(reader port.HighlightsReader, names port.GamertagResolver, audience *Audience) *View {
	return &View{reader: reader, names: names, audience: audience}
}

// GetMatchHighlights rend les temps forts du match, dans l'ordre du rejeu : ceux du joueur de la page et de ses amis ;
// le fichier du match garde les autres joueurs du film, la lecture ne les sert pas.
func (v *View) GetMatchHighlights(ctx context.Context, matchID string) (domain.MatchHighlightsPage, error) {
	if v.reader == nil {
		return domain.MatchHighlightsPage{}, fmt.Errorf("temps forts du match %s : %w", matchID, games.ErrCapabilityNotSupported)
	}
	file, err := v.reader.Get(ctx, matchID)
	if err != nil {
		return domain.MatchHighlightsPage{}, err
	}
	audience := v.audience.Players(ctx)
	var players []detector.PlayerMoments
	xuids := make([]string, 0, len(file.Players))
	for _, p := range file.Players {
		if _, ok := audience[p.XUID]; ok {
			players = append(players, p)
			xuids = append(xuids, p.XUID)
		}
	}
	tags := v.gamertags(ctx, matchID, xuids)
	loc := i18n.FromContext(ctx)
	moments := make([]domain.HighlightMoment, 0)
	for _, p := range players {
		for _, m := range p.Moments {
			moments = append(moments, momentOf(loc, file, p.XUID, tags[p.XUID], m))
		}
	}
	sortMoments(moments)
	return domain.MatchHighlightsPage{
		MatchID:    firstNonEmpty(file.MatchID, matchID),
		ClockKnown: file.ClockKnown,
		Moments:    moments,
	}, nil
}

// gamertags résout les xuids d'un match. Un échec laisse les moments sans gamertag (l'affichage masque le
// joueur) : il est journalisé, jamais rendu comme une panne de la page.
func (v *View) gamertags(ctx context.Context, matchID string, xuids []string) map[string]string {
	if v.names == nil || len(xuids) == 0 {
		return nil
	}
	tags, err := v.names.ResolveGamertags(ctx, matchID, xuids)
	if err != nil {
		slog.WarnContext(ctx, "temps forts : gamertags non résolus", "match_id", matchID, "err", err)
		return nil
	}
	return tags
}
