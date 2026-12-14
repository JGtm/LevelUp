package replayartifacts

// usage_rayon.go — LA PORTÉE DU RADAR DE CHAQUE MATCH DU LOT, pour la part des frags isolés du résumé d'usage
// (`analysis/duelfacts`). La table `[radar_range_m]` du titre donne la portée par variante de jeu ; la variante de
// chaque match est dans `match_registry`. La résolution est celle de `mappings.PorteesDuRadarParMatch`, la seule
// autorisée : un match dont la variante n'a pas de portée n'a pas de rayon, et ses frags ne sont pas mesurés.

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"

	"levelup/go-api/internal/games/mappings"
)

// LireRayonsDesMatchs rend, par match du lot, la portée du radar en mètres. Un match sans variante connue, ou dont
// la variante n'a pas de portée, est absent. EXPORTÉE pour le rattrapage, qui doit lire les rayons comme le fil de l'eau.
func LireRayonsDesMatchs(ctx context.Context, db *sql.DB, mappingsDir, titleSlug string, ids []string) (map[string]float64, error) {
	if len(ids) == 0 {
		return map[string]float64{}, nil
	}
	set, err := mappings.LoadRegulationFromFile(filepath.Join(mappingsDir, "regulation.toml"))
	if err != nil {
		return nil, fmt.Errorf("résumé d'usage: règlement du titre %s: %w", titleSlug, err)
	}
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}
	rows, err := db.QueryContext(ctx, `SELECT match_id, COALESCE(game_variant_name, '') FROM match_registry
		WHERE match_id IN (?`+strings.Repeat(",?", len(ids)-1)+`)`, args...)
	if err != nil {
		return nil, fmt.Errorf("résumé d'usage: variantes des matchs: %w", err)
	}
	defer func() { _ = rows.Close() }()
	variants := make(map[string]string, len(ids))
	for rows.Next() {
		var id, variant string
		if err := rows.Scan(&id, &variant); err != nil {
			return nil, fmt.Errorf("résumé d'usage: scan des variantes: %w", err)
		}
		variants[id] = variant
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("résumé d'usage: lignes des variantes: %w", err)
	}
	radius, _ := mappings.PorteesDuRadarParMatch(set.RadarRangeMap(), variants)
	return radius, nil
}
