package profilerepo

// dims_weapons.go — les frags du joueur avec leur distance mesurée et leur arme : la lecture « frag mesuré »
// du projet (duckdb.WeaponRangeRepo), qui porte déjà les gardes de publication, d'unanimité d'arme et de frag
// unique, bornée aux matchs de la fenêtre.

import (
	"context"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/port"
)

// WithKillSourceClassifier injecte le traducteur « source de dégât -> clé d'arme » du titre. Sans lui, aucun
// frag n'est rendu par PlayerWeaponKills.
func (r *Repo) WithKillSourceClassifier(c port.KillSourceClassifier) *Repo {
	r.classifier = c
	return r
}

// PlayerWeaponKills rend les frags mesurés du joueur (côté tueur) des matchs de la lecture.
func (r *Repo) PlayerWeaponKills(ctx context.Context, read port.DimRead) ([]analysis.MeasuredKill, error) {
	if len(read.MatchIDs) == 0 || read.XUID == "" {
		return nil, nil
	}
	all, err := duckdb.NewWeaponRangeRepo(r.pdb, r.classifier).LoadWeaponRange(ctx, r.pdb.TitleSlug,
		port.WeaponRangeFilters{MatchIDs: read.MatchIDs, XUIDs: []string{read.XUID}})
	if err != nil {
		return nil, err
	}
	out := make([]analysis.MeasuredKill, 0, len(all))
	for _, k := range all {
		if k.Side == analysis.SideKiller {
			out = append(out, k)
		}
	}
	return out, nil
}

// WeaponLabels rend le nom des armes demandées (référentiel du titre, toutes les langues).
func (r *Repo) WeaponLabels(ctx context.Context, weaponKeys []string) (map[string]port.WeaponLabel, error) {
	return duckdb.NewWeaponRangeRepo(r.pdb, r.classifier).ResolveWeaponLabels(ctx, weaponKeys)
}
