package migrations

// La fenêtre du moment d'un clip : `media_files.clip_window_start_ms` et `clip_window_end_ms`, les bornes du moment sur l'axe
// du rejeu au moment du rendu. Supprimer le clip range un rejet du moment (ADR 0052 D-10) ; si une révision du détecteur a
// retiré l'identité du moment des temps forts, cette fenêtre, posée avec le clip, retrouve le moment sous sa nouvelle identité.
//
// Deux colonnes BIGINT NULLables, NON indexées : un ADD COLUMN n'est pas une mutation de ligne et aucune écriture postérieure
// ne touche un index (règle ART). NULL = clip d'avant ce rangement. `ensureMediaTables` (ops/media_store.go) les ajoute aussi,
// pour les bases que seul l'indexeur a créées.

import (
	"database/sql"
	"fmt"

	"levelup/go-api/internal/migration"
)

// mediaFilesClipWindowStep retourne le step, consommé par sharedSocialSteps(). Nommé dans migration.canonicalOrder.
func mediaFilesClipWindowStep() migration.Migration {
	return migration.Migration{
		Name:     "add_clip_window_to_media_files_v1",
		TargetDB: migration.TargetSharedSocial,
		Description: "Ajoute media_files.clip_window_start_ms et clip_window_end_ms (bornes du moment d'un clip sur l'axe du rejeu, " +
			"posées au rendu). Colonnes non indexées, NULL = clip d'avant ce rangement.",
		ApplySchema: applyMediaFilesClipWindow,
	}
}

func applyMediaFilesClipWindow(db *sql.DB) error {
	hasTable, err := migration.TableExists(db, "media_files")
	if err != nil {
		return fmt.Errorf("add_clip_window_to_media_files: check table: %w", err)
	}
	if !hasTable {
		return nil
	}
	return migration.ExecScript(db, `
		ALTER TABLE media_files ADD COLUMN IF NOT EXISTS clip_window_start_ms BIGINT;
		ALTER TABLE media_files ADD COLUMN IF NOT EXISTS clip_window_end_ms BIGINT;
	`)
}
