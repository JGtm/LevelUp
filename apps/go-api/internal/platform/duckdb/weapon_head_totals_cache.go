package duckdb

import (
	"context"
	"log/slog"
	"slices"

	"levelup/go-api/internal/analysis/weaponprecision"
)

// weapon_head_totals_cache.go : LES TOTAUX DE TÊTES PAR ARME, gardés par base partagée de titre.
//
// Les six pages qui servent le bloc « Précision » décident des armes « à tête » depuis les totaux de TOUTE la
// base du titre (analysis/weaponprecision.HeadCapableWeapons) : une relecture de la table entière à chaque
// requête violerait l'invariant I2 de l'ADR 0036. Le cache réutilise celui des lectures joueur
// (player_read_cache.go : TTL en filet, un vol par clé, génération, copie, chargement dégradé jamais gardé) avec
// une identité fixe, car ces totaux ne sont pas ceux d'un joueur. La clé porte le titre et le chemin du fichier
// partagé ; une base sans chemin connu (fixtures) n'est jamais mise en cache.
//
// Invalidation : [InvalidateWeaponHeadTotals], appelée par `persist.WeaponAccuracyPersister.PersistPass` une fois
// la passe validée. Les deux écrivains de passes (post-sync des artefacts de rejeu et rattrapage
// `sync/weaponprecision`) y passent ; un autre process (CLI) n'est vu qu'au TTL.

// weaponHeadTotalsIdentity : l'identité (non joueur) sous laquelle les totaux se rangent dans le cache.
const weaponHeadTotalsIdentity = "\x00weapon_head_totals"

// weaponHeadTotalsReadCache : une variante, les totaux ne dépendent d'aucun paramètre.
var weaponHeadTotalsReadCache = newPlayerReadCache("weapon_head_totals_cache", cloneHeadTotals)

// InvalidateWeaponHeadTotals retire les totaux de têtes de tous les titres : une passe de précision vient
// d'être écrite. Elle fait aussi monter la génération, si bien qu'une lecture commencée avant ne remplit pas
// le cache à son retour.
func InvalidateWeaponHeadTotals(ctx context.Context) {
	removed := weaponHeadTotalsReadCache.invalidate(weaponHeadTotalsIdentity, "")
	slog.DebugContext(ctx, "cache des totaux de têtes par arme invalidé", "entries", removed)
}

// cachedHeadTotals rend les totaux gardés pour (titre, base partagée de pdb), ou les charge par `load`.
func cachedHeadTotals(ctx context.Context, pdb *PlayerDB, slug string,
	load func(context.Context) ([]weaponprecision.WeaponHeadTotal, error),
) ([]weaponprecision.WeaponHeadTotal, error) {
	path := pdb.SharedDBPath()
	if path == "" {
		return load(ctx)
	}
	scope := playerCacheScope{
		playerIdentity: playerIdentity{xuid: weaponHeadTotalsIdentity, titleSlug: slug},
		dbPath:         path,
	}
	return weaponHeadTotalsReadCache.load(ctx, scope, "totals", load)
}

func cloneHeadTotals(in []weaponprecision.WeaponHeadTotal) []weaponprecision.WeaponHeadTotal {
	return slices.Clone(in)
}
