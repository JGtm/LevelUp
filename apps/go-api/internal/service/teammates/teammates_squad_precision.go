// Package teammates - teammates_squad_precision.go : le bloc « Précision » multi-joueurs de la page
// Escouade. Même périmètre que les autres sections par arme (resolveSquadScope : matchs partagés, joueurs
// ordonnés), un seul chargement par le helper commun weaponprecisionload, un bloc par joueur.
package teammates

import (
	"context"

	"levelup/go-api/internal/analysis/weaponprecision"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability/timing"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service/weaponprecisionload"
)

// buildSquadPrecision construit le bloc « Précision » de chaque joueur de l'escouade sur les matchs
// partagés. Best-effort (jamais fatal) : nil si le dépôt manque, le périmètre est vide ou le titre n'a
// aucune source de précision par arme (voir weaponprecisionload.Load).
func (s *TeammatesService) buildSquadPrecision(
	ctx context.Context,
	allSquadRows []domain.SquadMatchRow,
	mainGamertag, mainXUID string,
	teammates []domain.TeammateRow,
) *domain.SquadPrecision {
	defer timing.FromContext(ctx).Section("weapon_accuracy")()
	if s.weaponAccuracyRepo == nil || len(allSquadRows) == 0 || len(teammates) == 0 {
		return nil
	}
	sc := resolveSquadScope(allSquadRows, mainGamertag, mainXUID, teammates)
	if len(sc.sharedMatches) == 0 || len(sc.playersOrdered) == 0 {
		return nil
	}
	scope := squadPrecisionScope(allSquadRows)
	d := weaponprecisionload.Load(ctx, s.weaponAccuracyRepo, weaponprecisionload.Scope{
		Slug:   s.titleSlug,
		Filter: port.WeaponAccuracyFilters{MatchIDs: weaponprecisionload.MatchIDs(scope), XUIDs: sc.xuids},
		Caller: "teammates",
	})
	if d == nil {
		return nil
	}
	out := &domain.SquadPrecision{Players: make([]domain.SquadPrecisionPlayer, 0, len(sc.playersOrdered))}
	for i, gt := range sc.playersOrdered {
		block := d.Block(ctx, sc.xuids[i], scope, weaponprecisionload.BlockOptions{})
		out.Players = append(out.Players, domain.SquadPrecisionPlayer{
			Gamertag: gt, MatchCount: block.MatchCount, Block: block,
		})
	}
	return out
}

// squadPrecisionScope retourne les matchs partagés, un par identifiant, dans l'ordre de première
// apparition, avec le nom de la carte.
func squadPrecisionScope(rows []domain.SquadMatchRow) []weaponprecision.ScopeMatch {
	seen := make(map[string]struct{}, len(rows))
	out := make([]weaponprecision.ScopeMatch, 0, len(rows))
	for _, r := range rows {
		if _, dup := seen[r.MatchID]; dup {
			continue
		}
		seen[r.MatchID] = struct{}{}
		label := r.MapUI
		if label == "" {
			label = r.MapName
		}
		out = append(out, weaponprecision.ScopeMatch{ID: r.MatchID, MapLabel: label, Start: r.StartTime})
	}
	return out
}
