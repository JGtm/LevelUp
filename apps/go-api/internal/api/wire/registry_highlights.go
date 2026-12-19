// Package wire — registry_highlights.go : les services de temps forts, un par titre qui les produit.
//
// Le serveur en tire trois usages : brancher le calcul qui suit le rangement d'un artefact de rejeu et lancer
// le rattrapage du dossier des rejeux (cmd/server), servir les temps forts d'un match, et lister ceux d'un
// périmètre. Aucune base n'est ouverte pour les produire : un fichier par match, à côté de l'artefact.
package wire

import (
	"context"
	"log/slog"

	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/gameproc"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service/highlights"
	"levelup/go-api/internal/service/teammates"
)

// NewHighlights rend l'ensemble des services de temps forts : les titres actifs qui déclarent la capacité de
// titre `highlights` ET dont les capabilities de donnée la servent (les deux sont la même question,
// `TestHighlightsCoarseFineMirror`). Une configuration de titre illisible se journalise et écarte le titre.
// L'ensemble est construit une fois : la tâche de fond et les routes en partagent les services.
func (r *ServiceRegistry) NewHighlights() *highlights.Set {
	r.highlightsOnce.Do(func() { r.highlightsSet = r.buildHighlights() })
	return r.highlightsSet
}

func (r *ServiceRegistry) buildHighlights() *highlights.Set {
	repoRoot := r.cfg.Roots().Resources
	paths := r.cfg.PathResolver()
	labels := NewReplayLabelSource(repoRoot)
	byTitle := map[string]*highlights.Service{}
	for _, desc := range title.DefaultRegistry().Active() {
		if desc == nil || !desc.HasCapability(title.CapHighlights) {
			continue
		}
		caps, err := games.LoadCapabilityMap(repoRoot, desc.Slug)
		if err != nil {
			slog.Warn("temps forts : capacités du titre illisibles, titre écarté", "titleSlug", desc.Slug, "err", err)
			continue
		}
		byTitle[desc.Slug] = highlights.New(desc.Slug, paths, caps, labels).
			WithHeavyGate(gameproc.Default().HeavyWorkAllowed)
	}
	return highlights.NewSet(byTitle)
}

// MatchHighlights rend le service des temps forts d'un match pour le joueur du chemin : le lecteur du titre du
// joueur, et l'annuaire des noms du match.
func (r *ServiceRegistry) MatchHighlights(ctx context.Context, slug string) (port.MatchHighlightsService, error) {
	pdb, err := r.resolve(ctx, slug)
	if err != nil {
		return nil, err
	}
	return highlights.NewView(r.NewHighlights().Reader(pdb.TitleSlug), duckdb.NewGamertagRepo(pdb.SharedReadDB()), r.highlightsAudience(pdb)), nil
}

// HighlightsScope rend le service de la liste des temps forts d'un périmètre pour le joueur du chemin : la
// lecture de l'Explorer (même service que POST match-history/query), les fichiers de temps forts du titre,
// l'annuaire des noms et le cache de lecture du joueur.
func (r *ServiceRegistry) HighlightsScope(ctx context.Context, slug string) (port.HighlightsScopeService, error) {
	pdb, err := r.resolve(ctx, slug)
	if err != nil {
		return nil, err
	}
	history, _, _, err := r.MatchHistoryCtx(ctx, slug)
	if err != nil {
		return nil, err
	}
	return highlights.NewBrowser(highlights.BrowserDeps{
		History:        history,
		Reader:         r.NewHighlights().Reader(pdb.TitleSlug),
		Names:          duckdb.NewGamertagRepo(pdb.SharedReadDB()),
		Cache:          duckdb.NewHighlightsScopeCache(pdb),
		Rejections:     duckdb.NewMomentVoteRepo(pdb),
		ActiveXUID:     pdb.XUID,
		ActiveGamertag: pdb.Gamertag,
		Audience:       r.highlightsAudience(pdb),
	}), nil
}

// highlightsAudience rend de qui les temps forts se lisent pour le joueur du chemin : lui-même et ses amis, jamais un
// inconnu. C'est le point de câblage unique du filtre : la route d'un match, la liste d'un périmètre et la demande de
// clips y passent.
//
// Les amis sont ceux de la liste d'amis du joueur (gamertags, relue à chaque lecture), résolus en xuids comme ceux des
// rencontres de la Carrière : d'abord les profils suivis du titre (xuid connu, aucune lecture), puis une seule lecture de
// l'annuaire des noms et des participants de l'historique du joueur pour les autres. Sans store d'amis, aucun ami.
func (r *ServiceRegistry) highlightsAudience(pdb *duckdb.PlayerDB) *highlights.Audience {
	amis := r.friendGamertagsResolver(pdb.XUID)
	if amis == nil {
		return highlights.NewAudience(pdb.XUID, nil)
	}
	suivis := r.followedPlayersXUIDs(pdb.TitleSlug)
	lire := duckdb.NewCareerRepo(pdb).ResolveFriendXUIDs
	return highlights.NewAudience(pdb.XUID, func(ctx context.Context) map[string]struct{} {
		var registre map[string]string
		if suivis != nil {
			registre = suivis(ctx)
		}
		out := map[string]struct{}{}
		for xuid := range teammates.ResolveFriendXUIDs(ctx, "highlights", amis(ctx), registre, lire) {
			out[xuid] = struct{}{}
		}
		return out
	})
}
