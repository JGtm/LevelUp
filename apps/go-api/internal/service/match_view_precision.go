// Package service — match_view_precision.go : bloc « Précision » du joueur de la page sur la Vue match
// (onglet Arsenal). Un seul match, un seul joueur ; le chargement et le calcul passent par le helper
// commun weaponprecisionload, comme les cinq autres pages.
package service

import (
	"context"

	"levelup/go-api/internal/analysis/weaponprecision"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service/weaponprecisionload"
)

// WithWeaponAccuracyRepo injecte le loader de la précision par match et par arme. Optionnel — nil, ou
// titre sans source de précision par arme : Precision best-effort nil.
func (s *MatchViewService) WithWeaponAccuracyRepo(repo port.WeaponAccuracyRepository) *MatchViewService {
	s.weaponAccuracyRepo = repo
	return s
}

// matchPrecision calcule le bloc « Précision » du joueur de la page sur le match. Nil sans dépôt, sans
// joueur ou sans source de précision par arme (voir weaponprecisionload.Load).
func (s *MatchViewService) matchPrecision(ctx context.Context, matchID string) *domain.PrecisionBlock {
	if s.weaponAccuracyRepo == nil || s.xuid == "" || matchID == "" {
		return nil
	}
	return weaponprecisionload.LoadBlock(ctx, s.weaponAccuracyRepo, weaponprecisionload.Scope{
		Slug:   s.titleSlug,
		Filter: port.WeaponAccuracyFilters{MatchIDs: []string{matchID}, XUIDs: []string{s.xuid}},
		Caller: "match view",
	}, []weaponprecision.ScopeMatch{{ID: matchID}}, weaponprecisionload.BlockOptions{})
}
