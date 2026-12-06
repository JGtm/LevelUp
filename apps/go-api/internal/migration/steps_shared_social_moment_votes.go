package migration

// steps_shared_social_moment_votes.go — la table des votes sur les moments des temps forts, APPEND-ONLY dès sa création
// (D-12 : supprimer un clip écarte son moment, et le rejet compte comme un vote de plus pour la vérité terrain).
//
// Chaque vote = un INSERT pur dans highlight_moment_votes_history (id BIGINT par séquence, jamais d'UPDATE ni de DELETE) ;
// l'état courant d'un (joueur, match, moment, joueur du moment) se lit sur la vue highlight_moment_votes_latest, la seule
// lecture permise. Calqué sur shared_social_favorites_append_only_v1. Idempotent : no-op si la table existe.

import (
	"database/sql"
	"fmt"
)

func init() {
	Register(Migration{
		Name:        "shared_social_highlight_moment_votes_v1",
		TargetDB:    TargetSharedSocial,
		Description: "highlight_moment_votes_history (vote d'un joueur sur un moment des temps forts, append-only) + vue _latest",
		ApplySchema: applyHighlightMomentVotes,
	})
}

func applyHighlightMomentVotes(db *sql.DB) error {
	ctx := bootCtx()
	has, err := tableExists(db, "highlight_moment_votes_history")
	if err != nil {
		return fmt.Errorf("highlight moment votes: check history: %w", err)
	}
	if has {
		return nil
	}
	stmts := []string{
		`CREATE SEQUENCE IF NOT EXISTS highlight_moment_votes_history_id_seq START 1`,
		`CREATE TABLE highlight_moment_votes_history (
			id          BIGINT PRIMARY KEY DEFAULT nextval('highlight_moment_votes_history_id_seq'),
			voter_slug  VARCHAR NOT NULL,
			match_id    VARCHAR NOT NULL,
			moment_id   VARCHAR NOT NULL,
			xuid        VARCHAR NOT NULL,
			vote        VARCHAR NOT NULL,
			source      VARCHAR NOT NULL,
			written_at  TIMESTAMP NOT NULL DEFAULT CAST(now() AT TIME ZONE 'UTC' AS TIMESTAMP)
		)`,
		`CREATE OR REPLACE VIEW highlight_moment_votes_latest AS
			SELECT id, voter_slug, match_id, moment_id, xuid, vote, source, written_at
			FROM highlight_moment_votes_history
			QUALIFY ROW_NUMBER() OVER (
				PARTITION BY voter_slug, split_part(match_id, '-', 1), moment_id, xuid
				ORDER BY written_at DESC, id DESC
			) = 1`,
	}
	for _, s := range stmts {
		if _, err := db.ExecContext(ctx, s); err != nil {
			return fmt.Errorf("highlight moment votes: step (%s): %w", firstWords(s, 3), err)
		}
	}
	return nil
}
