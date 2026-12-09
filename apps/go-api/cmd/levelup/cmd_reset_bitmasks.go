// cmd_reset_bitmasks.go — Sous-commande `levelup reset-bitmasks`.
//
// Phase 4 du plan PLAN_BITMASKS_AUDIT_FIX (mai 2026). One-shot rétroactif
// pour positionner les bits skill/participants/PVE sur les matchs existants
// dont la donnée est déjà présente — évite que `levelup backfill --skill`
// re-traite tout l'historique au premier run après le déploiement Phase 2.
//
// Idempotent. Read-only par défaut (--dry-run obligatoire pour voir l'impact
// avant --apply).
//
// Usage :
//
//	levelup reset-bitmasks --dry-run
//	levelup reset-bitmasks --apply
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"

	"levelup/go-api/internal/config"
	titlePkg "levelup/go-api/internal/domain/title"
	duckdbpkg "levelup/go-api/internal/platform/duckdb"
	go_sync "levelup/go-api/internal/sync"
	"levelup/go-api/internal/sync/matchflags"

	"database/sql"
)

func runResetBitmasks(cfg *config.AppConfig, args []string) error {
	fs := flag.NewFlagSet("reset-bitmasks", flag.ExitOnError)
	apply := fs.Bool("apply", false, "Appliquer les UPDATE (sinon dry-run, lecture seule)")
	dryRun := fs.Bool("dry-run", false, "Afficher les chiffres sans modifier la DB (équivalent à --apply absent)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *apply && *dryRun {
		return fmt.Errorf("--apply et --dry-run sont mutuellement exclusifs")
	}

	ctx := context.Background()
	resolver := cfg.PathResolver()
	sharedPath := resolver.SharedDBPath(titlePkg.DefaultSlug)
	pvePath := resolver.SharedPVEDBPath(titlePkg.DefaultSlug)

	mode := "DRY-RUN"
	if *apply {
		mode = "APPLY"
	}
	fmt.Printf("=== levelup reset-bitmasks (%s) ===\n", mode)
	fmt.Printf("shared : %s\n\n", sharedPath)

	if !*apply {
		// Dry-run : ouvrir en read-only.
		shared, err := duckdbpkg.OpenReadOnly(sharedPath)
		if err != nil {
			return fmt.Errorf("open shared RO: %w", err)
		}
		defer shared.Close()
		previewReset(ctx, shared.SQLDb(), pvePath)
		return nil
	}

	// Apply : ouvrir en RW (échoue si server tient le lock).
	shared, err := duckdbpkg.OpenReadWrite(sharedPath)
	if err != nil {
		return fmt.Errorf("open shared RW (server LevelUp tourne ?): %w", err)
	}
	defer shared.Close()
	return applyReset(ctx, shared.SQLDb(), pvePath)
}

// previewReset compte combien de rows seraient mises à jour par chaque
// UPDATE, sans toucher la DB ; les erreurs de comptage sont ignorées (aperçu).
func previewReset(ctx context.Context, db *sql.DB, pvePath string) {
	// Skill — participants
	var skillParts int
	logPreviewErr(ctx, "participants skill", db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM match_participants
		WHERE team_mmr IS NOT NULL
		  AND (COALESCE(backfill_bits, 0) & ?) != ?
	`, go_sync.PBitSkill, go_sync.PBitSkill).Scan(&skillParts))
	fmt.Printf("[skill]        match_participants à updater (PBit skill) : %d\n", skillParts)

	// Skill — registry
	var skillReg int
	logPreviewErr(ctx, "registre skill", db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM match_registry mr
		WHERE EXISTS (
		    SELECT 1 FROM match_participants mp
		    WHERE mp.match_id = mr.match_id AND mp.team_mmr IS NOT NULL
		)
		AND (COALESCE(mr.backfill_completed, 0) & ?) = 0
	`, go_sync.BackfillFlags[go_sync.BackfillTypeSkill]).Scan(&skillReg))
	fmt.Printf("[skill]        match_registry  à updater (BackfillFlags[skill]) : %d\n", skillReg)

	// Participants
	var partReg int
	logPreviewErr(ctx, "registre participants", db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM match_registry mr
		WHERE EXISTS (SELECT 1 FROM match_participants WHERE match_id = mr.match_id)
		  AND (COALESCE(mr.backfill_completed, 0) & ?) = 0
	`, matchflags.BackfillParticipants).Scan(&partReg))
	fmt.Printf("[participants] match_registry à updater (BackfillFlags[participants]) : %d\n", partReg)

	// PVE — via ATTACH cross-DB
	pveReg := 0
	_, attErr := db.ExecContext(ctx, fmt.Sprintf(`ATTACH '%s' AS pve_db (READ_ONLY)`, pvePath))
	if attErr != nil {
		slog.WarnContext(ctx, "reset-bitmasks: base PVE non attachée, comptage PVE ignoré", "err", attErr)
	} else {
		logPreviewErr(ctx, "registre PVE", db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM match_registry mr
			WHERE mr.is_firefight = TRUE
			  AND EXISTS (
			    SELECT 1 FROM pve_db.pve_match_stats WHERE match_id = mr.match_id
			  )
			  AND (COALESCE(mr.backfill_completed, 0) & ?) = 0
		`, matchflags.MBitPVEStats).Scan(&pveReg))
		if _, err := db.ExecContext(ctx, `DETACH pve_db`); err != nil {
			slog.WarnContext(ctx, "reset-bitmasks: détachement de la base PVE échoué", "err", err)
		}
	}
	fmt.Printf("[pve]          match_registry à updater (MBitPVEStats) : %d\n", pveReg)

	fmt.Println("\nLance `levelup reset-bitmasks --apply` pour appliquer ces UPDATEs.")
}

// logPreviewErr journalise l'échec d'un comptage de l'aperçu ; le compte affiché reste 0.
func logPreviewErr(ctx context.Context, what string, err error) {
	if err != nil {
		slog.WarnContext(ctx, "reset-bitmasks: comptage de l'aperçu échoué", "compte", what, "err", err)
	}
}

// applyReset exécute les UPDATEs idempotents.
func applyReset(ctx context.Context, db *sql.DB, pvePath string) error {
	// Skill participants
	r1, err := db.ExecContext(ctx, `
		UPDATE match_participants
		SET backfill_bits = COALESCE(backfill_bits, 0) | ?
		WHERE team_mmr IS NOT NULL
		  AND (COALESCE(backfill_bits, 0) & ?) != ?
	`, go_sync.PBitSkill, go_sync.PBitSkill, go_sync.PBitSkill)
	if err != nil {
		return fmt.Errorf("UPDATE skill participants: %w", err)
	}
	n1, _ := r1.RowsAffected()
	fmt.Printf("[skill] participants updated : %d\n", n1)

	// Skill registry
	r2, err := db.ExecContext(ctx, `
		UPDATE match_registry
		SET backfill_completed = COALESCE(backfill_completed, 0) | ?
		WHERE EXISTS (
		    SELECT 1 FROM match_participants mp
		    WHERE mp.match_id = match_registry.match_id AND mp.team_mmr IS NOT NULL
		)
		AND (COALESCE(backfill_completed, 0) & ?) = 0
	`, go_sync.BackfillFlags[go_sync.BackfillTypeSkill], go_sync.BackfillFlags[go_sync.BackfillTypeSkill])
	if err != nil {
		return fmt.Errorf("UPDATE skill registry: %w", err)
	}
	n2, _ := r2.RowsAffected()
	fmt.Printf("[skill] registry updated : %d\n", n2)

	// Participants registry
	r3, err := db.ExecContext(ctx, `
		UPDATE match_registry
		SET backfill_completed = COALESCE(backfill_completed, 0) | ?
		WHERE EXISTS (SELECT 1 FROM match_participants WHERE match_id = match_registry.match_id)
		  AND (COALESCE(backfill_completed, 0) & ?) = 0
	`, matchflags.BackfillParticipants, matchflags.BackfillParticipants)
	if err != nil {
		return fmt.Errorf("UPDATE participants registry: %w", err)
	}
	n3, _ := r3.RowsAffected()
	fmt.Printf("[participants] registry updated : %d\n", n3)

	// PVE — uniquement si shared_pve.duckdb accessible
	_, attErr := db.ExecContext(ctx, fmt.Sprintf(`ATTACH '%s' AS pve_db`, pvePath))
	if attErr == nil {
		r4, err := db.ExecContext(ctx, `
			UPDATE match_registry
			SET backfill_completed = COALESCE(backfill_completed, 0) | ?
			WHERE is_firefight = TRUE
			  AND EXISTS (
			    SELECT 1 FROM pve_db.pve_match_stats WHERE match_id = match_registry.match_id
			  )
			  AND (COALESCE(backfill_completed, 0) & ?) = 0
		`, matchflags.MBitPVEStats, matchflags.MBitPVEStats)
		if err != nil {
			return fmt.Errorf("UPDATE pve registry: %w", err)
		}
		n4, _ := r4.RowsAffected()
		fmt.Printf("[pve] registry updated : %d\n", n4)
		if _, err := db.ExecContext(ctx, `DETACH pve_db`); err != nil {
			slog.WarnContext(ctx, "reset-bitmasks: détachement de la base PVE échoué", "err", err)
		}
	} else {
		fmt.Printf("[pve] DB inaccessible — skip (%v)\n", attErr)
	}

	fmt.Println("\nReset terminé. Idempotent — ré-exécution sans dommage.")
	return nil
}
