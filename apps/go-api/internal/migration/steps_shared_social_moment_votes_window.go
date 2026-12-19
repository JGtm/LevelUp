package migration

// steps_shared_social_moment_votes_window.go — la FENÊTRE d'un moment écarté, rangée avec son rejet.
//
// Un rejet retrouve un moment par son identité, qui tient à la seconde de son acte d'ancrage : une révision du détecteur qui
// déplace cet acte changerait l'identité et rendrait le moment à la liste. Le rejet range donc les bornes du moment écarté
// (window_start_ms et window_end_ms, sur l'axe du rejeu) ; un moment dont l'acte d'ancrage tombe dans cette fenêtre reste
// écarté.
//
// APPEND-ONLY préservé : deux colonnes nulles ajoutées à l'historique, puis la vue `_latest` recréée avec elles (même clé de
// partition qu'à la création) ; aucun UPDATE ni DELETE. Un rejet rangé avant cette migration garde ses colonnes nulles et la
// règle d'avant (identité exacte). Idempotent : no-op si les colonnes existent ; no-op si l'historique n'existe pas encore
// (l'ordre canonique place cette étape après sa création).

import (
	"database/sql"
	"fmt"
)

func init() {
	Register(Migration{
		Name:        "shared_social_highlight_moment_votes_window_v1",
		TargetDB:    TargetSharedSocial,
		Description: "highlight_moment_votes_history : colonnes window_start_ms et window_end_ms (fenêtre du moment écarté) + vue _latest",
		ApplySchema: applyHighlightMomentVotesWindow,
	})
}

func applyHighlightMomentVotesWindow(db *sql.DB) error {
	ctx := bootCtx()
	has, err := tableExists(db, "highlight_moment_votes_history")
	if err != nil {
		return fmt.Errorf("highlight moment votes window: check history: %w", err)
	}
	if !has {
		return nil
	}
	// Les deux colonnes doivent exister : un arrêt entre les deux ALTER n'en laisse qu'une, et la vue serait à refaire.
	complete := true
	for _, col := range []string{"window_start_ms", "window_end_ms"} {
		hasCol, err := columnExists(db, "highlight_moment_votes_history", col)
		if err != nil {
			return fmt.Errorf("highlight moment votes window: check column %s: %w", col, err)
		}
		complete = complete && hasCol
	}
	if complete {
		return nil
	}
	stmts := []string{
		`ALTER TABLE highlight_moment_votes_history ADD COLUMN IF NOT EXISTS window_start_ms BIGINT`,
		`ALTER TABLE highlight_moment_votes_history ADD COLUMN IF NOT EXISTS window_end_ms BIGINT`,
		`CREATE OR REPLACE VIEW highlight_moment_votes_latest AS
			SELECT id, voter_slug, match_id, moment_id, xuid, vote, window_start_ms, window_end_ms, written_at
			FROM highlight_moment_votes_history
			QUALIFY ROW_NUMBER() OVER (
				PARTITION BY voter_slug, split_part(match_id, '-', 1), moment_id, xuid
				ORDER BY written_at DESC, id DESC
			) = 1`,
	}
	for _, s := range stmts {
		if _, err := db.ExecContext(ctx, s); err != nil {
			return fmt.Errorf("highlight moment votes window: step (%s): %w", firstWords(s, 3), err)
		}
	}
	return nil
}
