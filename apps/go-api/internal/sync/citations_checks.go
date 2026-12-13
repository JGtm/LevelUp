// Package sync — citations_checks.go : invariants post-compute pour match_citations.
//
// Invariants vérifiés (V1-V4) :
//
//	V1 : aucune valeur ≤ 0 dans match_citations (delta zéro ne doit pas être écrit).
//	V2 : cumul feuille ≤ max(tier_targets) pour les citations avec tier_targets.
//	V3 : cumul composite ≤ effectiveMax(tier_targets, len(children)).
//	V4 : valeur per-match d'un composite ≤ len(children).
package sync

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/domain"
	duckdbpkg "levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/duckdb/sharedprovider"
	"levelup/go-api/internal/sync/playerhold"
)

// CitationCheckViolation décrit une violation d'invariant post-compute.
type CitationCheckViolation struct {
	Rule    string
	Details string
}

// RunCitationPostComputeChecks vérifie les invariants V1-V4 après un recompute.
// Retourne la liste des violations (vide = tout est correct).
func (e *SyncEngine) RunCitationPostComputeChecks(ctx context.Context) ([]CitationCheckViolation, error) {
	playerHandle, err := OpenPlayerDB(e.playerDBPath)
	if err != nil {
		return nil, fmt.Errorf("RunCitationPostComputeChecks open player: %w", err)
	}
	defer playerHandle.Close()

	// Phase 2 : cache duckdbpkg (DSN aligne).
	// OpenReadForQuery reutilise le handle deja tenu par le process (le serveur tient metadata
	// en rw: depuis le boot ; l orchestrateur de backfill de l admin passe ici) et n ouvre en
	// lecture seule qu a defaut. Un OpenReadOnly direct echouait sous handle rw (« different
	// configuration ») : le backfill citations lance depuis l admin echouait (2026-09-17).
	metaDB, releaseMeta, err := duckdbpkg.OpenReadForQuery(e.metadataDBPath)
	if err != nil {
		return nil, fmt.Errorf("RunCitationPostComputeChecks open metadata: %w", err)
	}
	defer releaseMeta()

	mappings, err := loadFullCitationMappings(ctx, metaDB)
	if err != nil {
		return nil, fmt.Errorf("RunCitationPostComputeChecks mappings: %w", err)
	}

	var violations []CitationCheckViolation

	// V1 : aucune valeur ≤ 0.
	if v := checkV1NoZeroValues(ctx, playerHandle.SQLDb()); v != nil {
		violations = append(violations, *v)
	}

	// V2 + V3 + V4 nécessitent les mappings.
	childCountByNorm := buildCompositeChildCount(mappings)
	tierMax := make(map[string]int, len(mappings))
	for _, m := range mappings {
		tierMax[m.NameNorm] = analysis.ParseTierMax(m.TierTargets)
	}

	cumuls, err := loadAllCumulTotals(ctx, playerHandle.SQLDb())
	if err != nil {
		return nil, fmt.Errorf("RunCitationPostComputeChecks load cumuls: %w", err)
	}
	perMatch, err := loadAllPerMatchValues(ctx, playerHandle.SQLDb())
	if err != nil {
		return nil, fmt.Errorf("RunCitationPostComputeChecks load per-match: %w", err)
	}

	violations = append(violations, checkV2LeafCumul(mappings, tierMax, cumuls)...)
	violations = append(violations, checkV3CompositeCumul(mappings, tierMax, childCountByNorm, cumuls)...)
	violations = append(violations, checkV4CompositePerMatch(mappings, childCountByNorm, perMatch)...)

	if len(violations) == 0 {
		slog.InfoContext(ctx, "citations: invariants V1-V4 OK", "player", e.gamertag)
	} else {
		slog.WarnContext(ctx, "citations: invariants violés",
			"player", e.gamertag, "count", len(violations))
	}
	return violations, nil
}

// checkV1NoZeroValues : aucune valeur ≤ 0 dans match_citations.
// Exclut le sentinel "_processed" (value=0) écrit par writeCitations pour marquer
// les matchs sans citation active (empêche le retraitement à chaque sync).
func checkV1NoZeroValues(ctx context.Context, db *sql.DB) *CitationCheckViolation {
	var count int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM match_citations_latest WHERE value <= 0 AND citation_name_norm != '_processed'`,
	).Scan(&count); err != nil || count == 0 {
		return nil
	}
	return &CitationCheckViolation{
		Rule:    "V1",
		Details: fmt.Sprintf("%d lignes avec value ≤ 0 dans match_citations", count),
	}
}

// checkV2LeafCumul : cumul feuille ≤ max(tier_targets).
func checkV2LeafCumul(
	mappings []domain.CitationFullMapping,
	tierMax map[string]int,
	cumuls map[string]int,
) []CitationCheckViolation {
	var out []CitationCheckViolation
	for _, m := range mappings {
		if m.MappingType == domain.CitationMappingTypeComposite {
			continue
		}
		max := tierMax[m.NameNorm]
		if max <= 0 {
			continue // pas de cap → pas de vérification
		}
		if total := cumuls[m.NameNorm]; total > max {
			out = append(out, CitationCheckViolation{
				Rule: "V2",
				Details: fmt.Sprintf("leaf %s: cumul=%d > max_tier=%d",
					m.NameNorm, total, max),
			})
		}
	}
	return out
}

// checkV3CompositeCumul : cumul composite ≤ effectiveMax. tierMax maintenu pour
// cohérence avec sibling checkers (checkV1*/V2*/V4* prennent tous le même tuple).
// Le composite calcule son propre effectiveMax via ParseTierMax + childCount,
// mais la signature reste stable pour permettre un dispatcher uniforme.
//
//nolint:unparam // signature uniforme dispatcher cross-checkers, tierMax lu par V2/V4.
func checkV3CompositeCumul(
	mappings []domain.CitationFullMapping,
	tierMax, childCountByNorm map[string]int,
	cumuls map[string]int,
) []CitationCheckViolation {
	var out []CitationCheckViolation
	for _, m := range mappings {
		if m.MappingType != domain.CitationMappingTypeComposite {
			continue
		}
		childCount := childCountByNorm[m.NameNorm]
		effectiveMax := analysis.ParseTierMax(m.TierTargets)
		if effectiveMax <= 0 {
			effectiveMax = childCount
		}
		if effectiveMax <= 0 {
			continue
		}
		if total := cumuls[m.NameNorm]; total > effectiveMax {
			out = append(out, CitationCheckViolation{
				Rule: "V3",
				Details: fmt.Sprintf("composite %s: cumul=%d > effectiveMax=%d",
					m.NameNorm, total, effectiveMax),
			})
		}
	}
	return out
}

// checkV4CompositePerMatch : valeur per-match composite ≤ len(children).
func checkV4CompositePerMatch(
	mappings []domain.CitationFullMapping,
	childCountByNorm map[string]int,
	perMatch map[string]map[string]int,
) []CitationCheckViolation {
	compositeSet := make(map[string]struct{}, len(mappings))
	for _, m := range mappings {
		if m.MappingType == domain.CitationMappingTypeComposite {
			compositeSet[m.NameNorm] = struct{}{}
		}
	}
	var out []CitationCheckViolation
	for matchID, byNorm := range perMatch {
		for norm, val := range byNorm {
			if _, isComp := compositeSet[norm]; !isComp {
				continue
			}
			max := childCountByNorm[norm]
			if max > 0 && val > max {
				out = append(out, CitationCheckViolation{
					Rule: "V4",
					Details: fmt.Sprintf("composite %s match %s: value=%d > len(children)=%d",
						norm, matchID, val, max),
				})
			}
		}
	}
	return out
}

// loadAllCumulTotals charge SUM(value) par citation_name_norm depuis match_citations.
func loadAllCumulTotals(ctx context.Context, db *sql.DB) (map[string]int, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT citation_name_norm, SUM(value) FROM match_citations_latest GROUP BY citation_name_norm`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[string]int)
	for rows.Next() {
		var name string
		var total int
		if err := rows.Scan(&name, &total); err != nil {
			return nil, err
		}
		result[name] = total
	}
	return result, rows.Err()
}

// loadAllPerMatchValues charge toutes les (match_id, citation_name_norm, value) depuis match_citations.
func loadAllPerMatchValues(ctx context.Context, db *sql.DB) (map[string]map[string]int, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT match_id, citation_name_norm, value FROM match_citations_latest`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[string]map[string]int)
	for rows.Next() {
		var matchID, name string
		var val int
		if err := rows.Scan(&matchID, &name, &val); err != nil {
			return nil, err
		}
		if result[matchID] == nil {
			result[matchID] = make(map[string]int)
		}
		result[matchID][name] = val
	}
	return result, rows.Err()
}

// buildCompositeChildCount retourne name_norm → nb d'enfants pour les composites.
func buildCompositeChildCount(mappings []domain.CitationFullMapping) map[string]int {
	idx := make(map[string]int)
	for _, m := range mappings {
		if m.MappingType != domain.CitationMappingTypeComposite || m.CompositeChildren == nil {
			continue
		}
		s := strings.TrimSpace(*m.CompositeChildren)
		if s == "" {
			continue
		}
		var children []string
		if err := json.Unmarshal([]byte(s), &children); err == nil {
			idx[m.NameNorm] = len(children)
		}
	}
	return idx
}

// ── Citations par rafales d'écriture ───────────────────────────────────────────────────────

// ecrireEnRafale écrit les citations d'un match sous le verrou du joueur repris pour la seule écriture, puis le
// rend : un autre écrivain passe entre deux matchs. abandon : la reprise a été refusée, rien n'est écrit et le
// lot s'arrête (chaque match suivant buterait sur le même refus). Sans tenue (hold nil), aucune cession.
func (l lotCitations) ecrireEnRafale(ctx context.Context, matchID string, m matchCitations, cumulPre map[string]int) (abandon bool, err error) {
	if err := l.hold.Resume(ctx, "citations_rafale"); err != nil {
		return true, err
	}
	defer l.hold.Yield(ctx, "citations_entre_rafales")
	return false, l.ecrireMatch(ctx, matchID, m, cumulPre)
}

// CitationsEntreRafales : les entrées du calcul des citations d'un lot de matchs d'un joueur dont le verrou
// d'écriture est tenu par Hold.
type CitationsEntreRafales struct {
	MetadataDB, PlayerDB *sql.DB
	Provider             sharedprovider.Provider // nil : lecture du fichier partagé par OpenReadForQuery
	SharedPath           string
	PVE                  *duckdbpkg.RecoveringReader
	Xuid                 string
	MatchIDs             []string
	KillSource           []CitationWeaponSource
	Hold                 *playerhold.Hold // prise par l'appelant, qui la rend à la fin
	// ApresRegles est appelé une fois les règles lues dans la metadata : l'appelant y rend le verrou de la
	// metadata, qu'il a pris sous le verrou du joueur (Hold, tenu à l'entrée). Le lot rend ensuite Hold, qu'il
	// ne reprend que pour écrire un match : la metadata n'est jamais prise sans le verrou du joueur.
	ApresRegles func()
}

// BackfillMatchCitationsEntreRafales calcule et persiste les citations du lot (contrat : BackfillMatchCitations)
// en ne tenant le verrou du joueur que le temps d'écrire un match : l'appelant tient le verrou à l'entrée
// (la metadata se prend sous lui) et le lot le rend après la lecture des règles, la base partagée se lit par segments courts, et le verrou est repris derrière ceux qui attendaient pour chaque
// écriture. Une reprise refusée interrompt le lot ; les matchs restants reviennent au cycle suivant.
func BackfillMatchCitationsEntreRafales(ctx context.Context, in CitationsEntreRafales) error {
	return backfillCitationsLot(ctx, lotCitations{
		metadataDB: in.MetadataDB, playerDB: in.PlayerDB, shared: lireSharedParFournisseur(ctx, in.Provider, in.SharedPath),
		pve: in.PVE, xuid: in.Xuid, matchIDs: in.MatchIDs, killSource: in.KillSource, hold: in.Hold,
		apresRegles: in.ApresRegles,
	})
}
