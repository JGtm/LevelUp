// Package wire — registry_weapon_precision.go : le rattrapage au démarrage de la précision par arme et des têtes
// (`match_weapon_accuracy`). Tâche de fond à part, lancée après la révision des notes : elle lit tout le parc des
// artefacts de rejeu (plusieurs minutes), ce qu'une étape de la révision des notes ne doit pas retenir. Lectures par
// le provider B-swap du titre, écritures en rafales courtes de l'écrivain partagé, une partie en cours la fait attendre.
package wire

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/platform/gameproc"
	syncpkg "levelup/go-api/internal/sync"
	"levelup/go-api/internal/sync/weaponprecision"
)

// RunWeaponPrecision rattrape, titre par titre, la précision par arme des titres qui la lisent du film
// (`film.weapon_accuracy`) quand la révision rangée dans leur `sync_meta` partagé diffère de celle du binaire. Un
// titre en échec se journalise et laisse sa révision : le démarrage suivant reprend, les matchs déjà à la révision
// courante étant sautés. Passage unique, sur le contexte des tâches de fond.
func (r *ServiceRegistry) RunWeaponPrecision(ctx context.Context) {
	for _, slug := range weaponPrecisionSlugs(r.activeSlugs(), func(slug string) (games.CapabilityMap, error) {
		return games.LoadCapabilityMap(r.cfg.Roots().Resources, slug)
	}) {
		if ctx.Err() != nil {
			return
		}
		r.applyWeaponPrecision(ctx, slug)
	}
}

// activeSlugs rend les slugs des titres actifs.
func (r *ServiceRegistry) activeSlugs() []string {
	var out []string
	for _, desc := range title.DefaultRegistry().Active() {
		if desc != nil {
			out = append(out, desc.Slug)
		}
	}
	return out
}

// weaponPrecisionSlugs garde les titres qui portent `film.weapon_accuracy`. Des capacités illisibles se journalisent
// et écartent le titre : rien à rattraper sans elles.
func weaponPrecisionSlugs(slugs []string, load func(slug string) (games.CapabilityMap, error)) []string {
	var out []string
	for _, slug := range slugs {
		caps, err := load(slug)
		if err != nil {
			slog.Warn("précision par arme : capacités du titre illisibles, titre écarté", "title_slug", slug, "err", err)
			continue
		}
		if caps.Has(games.CapFilmWeaponAccuracy) {
			out = append(out, slug)
		}
	}
	return out
}

// applyWeaponPrecision rattrape un titre.
func (r *ServiceRegistry) applyWeaponPrecision(ctx context.Context, slug string) {
	path := config.SharedDBPath(r.cfg, slug)
	if _, err := os.Stat(path); err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			slog.ErrorContext(ctx, "précision par arme : base partagée illisible", "title_slug", slug, "err", err)
		}
		return // pas de base partagée : rien à rattraper
	}
	provider := r.sharedProviderForTitle(slug)
	if provider == nil {
		slog.ErrorContext(ctx, "précision par arme : aucun provider de la base partagée", "title_slug", slug)
		return
	}
	paths := r.cfg.PathResolver()
	acc := weaponprecision.Access{
		Read:  provider.Get,
		Write: syncpkg.NewSharedWriterAcquirer(provider, path, "weapon_precision_revision", acquireWriterTimeout),
	}
	heads := false
	if caps, err := games.LoadCapabilityMap(r.cfg.Roots().Resources, slug); err != nil {
		slog.WarnContext(ctx, "précision par arme : capacités du titre illisibles, têtes non comptées", "title_slug", slug, "err", err)
	} else {
		heads = caps.Has(games.CapFilmWeaponHeadHits)
	}
	opts := weaponprecision.Options{
		TitleSlug:    slug,
		Heads:        heads,
		ArtifactPath: func(matchID string) string { return paths.ReplayArtifactPath(slug, matchID) },
		HeavyAllowed: gameproc.Default().HeavyWorkAllowed,
	}
	if _, _, err := weaponprecision.ApplyRevision(ctx, acc, opts); err != nil && ctx.Err() == nil {
		slog.ErrorContext(ctx, "précision par arme : rattrapage de révision en échec, la révision n'est pas rangée",
			"title_slug", slug, "err", err)
	}
}
