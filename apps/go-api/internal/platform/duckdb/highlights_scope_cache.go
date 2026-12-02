package duckdb

import (
	"context"
	"slices"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// highlights_scope_cache.go — LES LIGNES DE LA LISTE DES TEMPS FORTS D'UN PÉRIMÈTRE, gardées par joueur suivi.
//
// La construction d'une liste relit un fichier par match du périmètre (service/highlights) ; elle ne se refait
// pas à chaque page ni à chaque tri. Le cache suit les règles des autres lectures du joueur : TTL court en
// filet, retrait de toutes les entrées du joueur par [InvalidatePlayerReadCaches] (fin de synchronisation,
// exclusion d'un match), jamais de valeur incomplète gardée. Ce paquet ne lit aucun fichier de temps forts : la
// construction lui est passée.

// highlightsScopeReadCache : une variante par langue, périmètre et choix de joueurs.
var highlightsScopeReadCache = newPlayerReadCache("highlights_scope_cache", cloneHighlightsScope)

// highlightsScopeStep : l'étape best-effort consignée quand une construction est incomplète.
const highlightsScopeStep = "highlights_scope"

// HighlightsScopeCache implémente [port.HighlightsScopeCache] pour un joueur résolu.
type HighlightsScopeCache struct{ scope playerCacheScope }

var _ port.HighlightsScopeCache = (*HighlightsScopeCache)(nil)

// NewHighlightsScopeCache lie le cache au joueur `pdb`.
func NewHighlightsScopeCache(pdb *PlayerDB) *HighlightsScopeCache {
	return &HighlightsScopeCache{scope: scopeOf(pdb)}
}

// Load rend une copie des lignes gardées pour `variant`, ou les construit par `build`.
func (c *HighlightsScopeCache) Load(ctx context.Context, variant string,
	build func(context.Context) (domain.HighlightsScopeSet, bool, error)) (domain.HighlightsScopeSet, error) {
	return highlightsScopeReadCache.load(ctx, c.scope, variant, func(ctx context.Context) (domain.HighlightsScopeSet, error) {
		set, degraded, err := build(ctx)
		if err == nil && degraded {
			noteDegraded(ctx, highlightsScopeStep)
		}
		return set, err
	})
}

// cloneHighlightsScope copie la tranche de lignes : un appelant la trie sans toucher au cache. Les pointeurs
// des lignes restent partagés, personne n'écrit à travers eux.
func cloneHighlightsScope(set domain.HighlightsScopeSet) domain.HighlightsScopeSet {
	set.Records = slices.Clone(set.Records)
	return set
}
