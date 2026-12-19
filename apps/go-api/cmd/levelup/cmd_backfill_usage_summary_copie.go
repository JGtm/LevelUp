package main

// cmd_backfill_usage_summary_copie.go — `backfill-usage-summary --base <copie> --artifacts-dir <dossier>` : la passe
// travaille sur une COPIE de la base partagée et lit les artefacts de rejeu dans un dossier désigné, sans passer par
// le résolveur de chemins. Sert à mesurer les mesures nouvelles (`levelup ascension-validity`) sans toucher la base
// du serveur. La copie est migrée par la passe comme la vraie base l'est.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"levelup/go-api/internal/config"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/platform/duckdb/sqlfrag"
)

// cheminsDeLaPasse rend la base à ouvrir et la fonction qui donne le chemin de l'artefact d'un match. Avec `--base`, la
// base est la copie (refusée si c'est la base partagée du serveur) et les artefacts viennent de `--artifacts-dir`.
func cheminsDeLaPasse(cfg *config.AppConfig, o usageSummaryOptions) (string, func(matchID string) string, error) {
	pr := cfg.PathResolver()
	if o.base == "" {
		if o.artifactsDir != "" || o.months > 0 {
			return "", nil, errors.New("--artifacts-dir et --months ne vont qu'avec --base (travail sur une copie)")
		}
		return pr.SharedDBPath(o.titleSlug), func(id string) string { return pr.ReplayArtifactPath(o.titleSlug, id) }, nil
	}
	if o.artifactsDir == "" {
		return "", nil, errors.New("--base demande --artifacts-dir : le dossier des artefacts de rejeu à lire")
	}
	copie, errA := os.Stat(o.base)
	if errA != nil {
		return "", nil, fmt.Errorf("copie introuvable (%s) : %w", o.base, errA)
	}
	if vivante, errB := os.Stat(pr.SharedDBPath(o.titleSlug)); errB == nil && os.SameFile(copie, vivante) {
		return "", nil, fmt.Errorf("%s est la base partagée du serveur : travailler sur une copie", o.base)
	}
	return o.base, func(id string) string {
		return filepath.Join(o.artifactsDir, titlePkg.ReplayArtifactFileName(id))
	}, nil
}

// matchsDeLaFenetre rend les matchs du registre commencés dans les `mois` derniers mois, dans l'ordre des identifiants.
func matchsDeLaFenetre(ctx context.Context, db *sql.DB, titleSlug string, mois int, now time.Time) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT match_id FROM match_registry mr WHERE `+
		sqlfrag.SQLStartTimeCanonical("mr")+` >= ?`+sqlfrag.SQLExcludeCampaignByMatchID(titleSlug, "mr.match_id")+` ORDER BY match_id`, now.AddDate(0, -mois, 0))
	if err != nil {
		return nil, fmt.Errorf("registre des matchs de la fenêtre: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("registre des matchs de la fenêtre (scan): %w", err)
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
