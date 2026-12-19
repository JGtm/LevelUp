package weaponprecision

// store.go — les lectures du rattrapage (liste des matchs et révision de leur dernière passe, révision rangée
// dans `sync_meta`) et le rangement de la révision, chacun sous son segment.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"levelup/go-api/internal/analysis/weaponprecision"
	"levelup/go-api/internal/persist"
)

// listMatches rend les matchs du registre (dans l'ordre de leur identifiant ; le seul `only` quand il est posé)
// et la révision de la dernière passe de chacun (vue `_latest`, ADR 0026 ; absent ou vide = passe d'avant la révision).
func listMatches(ctx context.Context, acc Access, only string) ([]string, map[string]string, error) {
	db, release, err := acc.Read(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("weaponprecision: segment de lecture: %w", err)
	}
	defer release()
	ids, err := matchIDs(ctx, db, only)
	if err != nil {
		return nil, nil, err
	}
	revs, err := lastRevisions(ctx, db)
	if err != nil {
		return nil, nil, err
	}
	return ids, revs, nil
}

func matchIDs(ctx context.Context, db *sql.DB, only string) ([]string, error) {
	if only != "" {
		return []string{only}, nil
	}
	rows, err := db.QueryContext(ctx, `SELECT match_id FROM match_registry ORDER BY match_id`)
	if err != nil {
		return nil, fmt.Errorf("weaponprecision: liste des matchs: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("weaponprecision: liste des matchs (scan): %w", err)
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func lastRevisions(ctx context.Context, db *sql.DB) (map[string]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT DISTINCT match_id, projection_rev FROM match_weapon_accuracy_latest`)
	if err != nil {
		return nil, fmt.Errorf("weaponprecision: révisions des dernières passes: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]string{}
	for rows.Next() {
		var id string
		var rev sql.NullString
		if err := rows.Scan(&id, &rev); err != nil {
			return nil, fmt.Errorf("weaponprecision: révisions des dernières passes (scan): %w", err)
		}
		out[id] = rev.String
	}
	return out, rows.Err()
}

// ApplyRevision rattrape la base quand la révision rangée diffère de weaponprecision.ProjectionRev, puis range la
// nouvelle révision. Rend applied=false sans rien écrire quand elle est à jour. Échec partiel, passe interrompue
// ou artefact illisible ([ErrUnreadable]) : la révision n'est pas rangée, le rattrapage reprend au prochain démarrage (les matchs
// déjà à la révision courante sont sautés).
func ApplyRevision(ctx context.Context, acc Access, o Options) (bool, Report, error) {
	stored, err := storedRevision(ctx, acc)
	if err != nil {
		return false, Report{}, err
	}
	if stored == weaponprecision.ProjectionRev {
		return false, Report{}, nil
	}
	o.DryRun, o.Force, o.Match, o.Limit = false, false, "", 0
	rep, err := Backfill(ctx, acc, o)
	if err != nil {
		return false, rep, err
	}
	if rep.Unreadable > 0 {
		return false, rep, fmt.Errorf("%w : %d match(s), la révision n'est pas rangée", ErrUnreadable, rep.Unreadable)
	}
	if err := storeRevision(ctx, acc); err != nil {
		return false, rep, err
	}
	slog.InfoContext(ctx, "précision par arme : rattrapage de révision terminé", "title_slug", o.TitleSlug,
		"avant", stored, "revision", weaponprecision.ProjectionRev, "matchs", rep.Matches, "ecrits", rep.Written,
		"a_jour", rep.Current, "sans_artefact", rep.NoArtifact, "sans_bilan", rep.NoBreakdown, "schema_ancien", rep.OldSchema, "illisibles", rep.Unreadable)
	return true, rep, nil
}

func storedRevision(ctx context.Context, acc Access) (string, error) {
	db, release, err := acc.Read(ctx)
	if err != nil {
		return "", fmt.Errorf("weaponprecision: segment de lecture: %w", err)
	}
	defer release()
	var v sql.NullString
	err = db.QueryRowContext(ctx, `SELECT value FROM sync_meta WHERE key = ?`, weaponprecision.SyncMetaKey).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("weaponprecision: révision rangée: %w", err)
	}
	return v.String, nil
}

func storeRevision(ctx context.Context, acc Access) error {
	db, release, err := acc.Write(ctx)
	if err != nil {
		return fmt.Errorf("weaponprecision: segment d'écriture de la révision: %w", err)
	}
	defer release()
	return persist.NewKickoffPersister(db).StoreRevision(ctx, weaponprecision.SyncMetaKey, weaponprecision.ProjectionRev)
}
