package duckdb

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"levelup/go-api/internal/games/canonical"
	"levelup/go-api/internal/port"
)

// LoadSharedOnly charge les matchs d'un joueur qui n'a pas de base personnelle (coéquipier
// non suivi) depuis la seule base partagée, par son xuid : le PlayerDB du dépôt ne sert que de
// porteur du lecteur partagé (celui du joueur principal, jamais lu pour ses lignes).
//
// Mêmes lignes que Load, mêmes filtres partagés (dont le masquage des matchs Campagne), saison
// et mesures du classement lues dans match_csrs_latest ; les champs qui n'existent que dans la
// base personnelle (note de performance, session, dominance, engagement, rang du match) restent
// vides. Chaque ligne porte l'identité du joueur demandé, jamais celle du porteur.
//
// Les filtres qui exigent la base personnelle (HadBotTeammate, tri par note de performance)
// sont refusés (port.ErrPlayerMatchFiltersInvalid) : les ignorer rendrait une autre population
// que celle demandée. Un xuid inconnu rend une tranche vide.
func (r *PlayerMatchesRepo) LoadSharedOnly(
	ctx context.Context,
	xuid, gamertag string,
	filters port.PlayerMatchFilters,
) ([]canonical.PlayerMatchRow, error) {
	if strings.TrimSpace(xuid) == "" {
		return nil, errors.New("PlayerMatchesRepo.LoadSharedOnly: xuid vide")
	}
	if err := filters.Validate(); err != nil {
		return nil, fmt.Errorf("PlayerMatchesRepo.LoadSharedOnly: %w", err)
	}
	if err := refuserFiltresPersonnels(filters); err != nil {
		return nil, fmt.Errorf("PlayerMatchesRepo.LoadSharedOnly: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	cible := &PlayerMatchesRepo{pdb: r.pdb, xuid: xuid, gamertag: gamertag}
	shared, err := cible.loadSharedRows(ctx, filters)
	if err != nil {
		return nil, fmt.Errorf("PlayerMatchesRepo.LoadSharedOnly: %w", err)
	}
	if len(shared) == 0 {
		return nil, nil
	}
	matchIDs := make([]string, 0, len(shared))
	for i := range shared {
		matchIDs = append(matchIDs, shared[i].matchID)
	}
	csrMeta, err := cible.loadMatchCSRMetaForMatches(ctx, matchIDs)
	if err != nil {
		return nil, fmt.Errorf("PlayerMatchesRepo.LoadSharedOnly: %w", err)
	}
	return cible.mergePlayerMatchRows(shared, nil, nil, csrMeta, filters), nil
}

// refuserFiltresPersonnels rejette les filtres qui ne se jugent que dans la base personnelle.
func refuserFiltresPersonnels(f port.PlayerMatchFilters) error {
	if f.HadBotTeammate != nil {
		return fmt.Errorf("%w: HadBotTeammate exige la base personnelle", port.ErrPlayerMatchFiltersInvalid)
	}
	if hints, _, err := classifyOrderBy(f.OrderBy); err == nil && hints.postMergeSort != "" {
		return fmt.Errorf("%w: tri %q exige la base personnelle", port.ErrPlayerMatchFiltersInvalid, f.OrderBy)
	}
	return nil
}
