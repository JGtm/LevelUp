package migrations

// Les colonnes de `media_files` que seul l'indexeur de médias posait (`ensureMediaTables`, ops/media_store.go). Une base
// neuve dont aucun dossier de captures n'a été indexé ne les avait pas, alors que la vue d'un match lit `duration_seconds`
// dans tous les cas : chaque page de match affichait une lecture en échec. Le schéma complet vient donc des migrations.
//
// Colonnes NULLables (ou à défaut constant), NON indexées : aucune écriture postérieure ne touche un index (règle ART).
// La liste suit `mediaFilesAddedColumns` ; TestMigrationsPosentToutesLesColonnesDeLIndexeur (ops) tient l'égalité.

import (
	"database/sql"
	"fmt"

	"levelup/go-api/internal/migration"
)

// mediaFilesIndexColumnsStep retourne le step, consommé par sharedSocialSteps(). Nommé dans migration.canonicalOrder.
func mediaFilesIndexColumnsStep() migration.Migration {
	return migration.Migration{
		Name:     "add_index_columns_to_media_files_v1",
		TargetDB: migration.TargetSharedSocial,
		Description: "Ajoute à media_files les colonnes que seul l'indexeur de médias posait (durée, source de l'heure de capture, " +
			"HLS, original déposé). Colonnes non indexées, NULL = média pas encore indexé.",
		ApplySchema: applyMediaFilesIndexColumns,
	}
}

func applyMediaFilesIndexColumns(db *sql.DB) error {
	hasTable, err := migration.TableExists(db, "media_files")
	if err != nil {
		return fmt.Errorf("add_index_columns_to_media_files: check table: %w", err)
	}
	if !hasTable {
		return nil
	}
	return migration.ExecScript(db, `
		ALTER TABLE media_files ADD COLUMN IF NOT EXISTS duration_seconds DOUBLE;
		ALTER TABLE media_files ADD COLUMN IF NOT EXISTS capture_time_source VARCHAR;
		ALTER TABLE media_files ADD COLUMN IF NOT EXISTS discord_notified BOOLEAN DEFAULT FALSE;
		ALTER TABLE media_files ADD COLUMN IF NOT EXISTS hls_path VARCHAR;
		ALTER TABLE media_files ADD COLUMN IF NOT EXISTS transcode_status VARCHAR;
		ALTER TABLE media_files ADD COLUMN IF NOT EXISTS source_path VARCHAR;
		ALTER TABLE media_files ADD COLUMN IF NOT EXISTS source_size BIGINT;
		ALTER TABLE media_files ADD COLUMN IF NOT EXISTS source_mtime_ns BIGINT;
		ALTER TABLE media_files ADD COLUMN IF NOT EXISTS transcode_started_at TIMESTAMPTZ;
	`)
}
