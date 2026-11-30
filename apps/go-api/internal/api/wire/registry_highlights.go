// Package wire — registry_highlights.go : les services de temps forts, un par titre qui les produit.
//
// Le serveur en tire deux usages (cmd/server) : brancher le calcul qui suit le rangement d'un artefact de
// rejeu, et lancer le rattrapage du dossier des rejeux. Aucune base n'est ouverte : un fichier par match, à
// côté de l'artefact.
package wire

import (
	"log/slog"

	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/platform/gameproc"
	"levelup/go-api/internal/service/highlights"
)

// NewHighlights construit l'ensemble des services de temps forts : les titres actifs qui déclarent la
// capacité de titre `highlights` ET dont les capabilities de donnée la servent (les deux sont la même
// question, `TestHighlightsCoarseFineMirror`). Une configuration de titre illisible se journalise et écarte
// le titre.
func (r *ServiceRegistry) NewHighlights() *highlights.Set {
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
