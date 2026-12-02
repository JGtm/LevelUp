package migrations

// L'origine d'un média : `media_files.origin`, `clip_moment_id` et
// `clip_xuid`. Un média sans origine (NULL) est un fichier déposé par l'utilisateur ; un clip que l'application a
// rendu depuis le rejeu 3D porte `replay_3d_clip`, le moment des temps forts et le joueur dont il montre la vue. La
// galerie lit `origin` pour afficher le symbole de pellicule.
//
// Trois colonnes VARCHAR NULLables, NON indexées : un ADD COLUMN n'est pas une mutation de ligne et aucune écriture
// postérieure ne touche un index (règle ART). L'écriture se fait à l'insertion du média (ops/media_clip.go).
// `ensureMediaTables` (ops/media_store.go) les ajoute aussi, pour les bases que seul l'indexeur a créées.

import (
	"database/sql"
	"fmt"

	"levelup/go-api/internal/migration"
)

// mediaFilesOriginStep retourne le step, consommé par sharedSocialSteps(). Nommé dans migration.canonicalOrder.
func mediaFilesOriginStep() migration.Migration {
	return migration.Migration{
		Name:     "add_origin_to_media_files_v1",
		TargetDB: migration.TargetSharedSocial,
		Description: "Ajoute media_files.origin, clip_moment_id et clip_xuid (clip généré depuis le rejeu 3D : moment des " +
			"temps forts et joueur dont il montre la vue). Colonnes non indexées, NULL = fichier déposé par l'utilisateur.",
		ApplySchema: applyMediaFilesOrigin,
	}
}

func applyMediaFilesOrigin(db *sql.DB) error {
	hasTable, err := migration.TableExists(db, "media_files")
	if err != nil {
		return fmt.Errorf("add_origin_to_media_files: check table: %w", err)
	}
	if !hasTable {
		return nil
	}
	return migration.ExecScript(db, `
		ALTER TABLE media_files ADD COLUMN IF NOT EXISTS origin VARCHAR;
		ALTER TABLE media_files ADD COLUMN IF NOT EXISTS clip_moment_id VARCHAR;
		ALTER TABLE media_files ADD COLUMN IF NOT EXISTS clip_xuid VARCHAR;
	`)
}
