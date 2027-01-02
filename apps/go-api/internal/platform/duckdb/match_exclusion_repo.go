// Package duckdb — MatchExclusionRepo : lecture/écriture du flag is_excluded.
package duckdb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/platform/dblease"
)

// SyncMetaScoringRevision est la clé du `sync_meta` d'une base joueur qui porte la révision des formules dont les notes
// rangées sont issues. Une valeur différente de la révision du binaire veut dire « notes à rejouer » : le post-sync et
// le démarrage rejouent alors l'historique, puis rangent la révision.
const SyncMetaScoringRevision = "scoring_revision"

// MatchExclusionRepo implémente port.MatchExclusionRepository.
type MatchExclusionRepo struct {
	pdb *PlayerDB
}

// NewMatchExclusionRepo crée un MatchExclusionRepo depuis un PlayerDB.
func NewMatchExclusionRepo(pdb *PlayerDB) *MatchExclusionRepo {
	return &MatchExclusionRepo{pdb: pdb}
}

// SetExclusion positionne is_excluded pour un match s'il diffère de l'état courant, et dit
// s'il l'a écrit. La lecture de l'état, la décision et l'écriture se font sous le verrou
// d'écriture de la base joueur (lease KindPlayer) et sur la même connexion : deux demandes
// qui se chevauchent (exclure puis réinclure) se sérialisent, la seconde décide sur l'état
// que laisse la première. ErrDBLocked remonte et est mappé en 503 par le handler.
//
// La même transaction marque les notes du joueur « à rejouer » (SyncMetaScoringRevision) : si le process s'arrête
// avant la fin du recalcul, il se refait au démarrage ou à la synchronisation suivante.
func (r *MatchExclusionRepo) SetExclusion(ctx context.Context, matchID string, excluded bool) (changed bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	w, err := r.pdb.AcquirePlayerWriterTimeout(dblease.PlayerLeaseTimeout)
	if err != nil {
		return false, fmt.Errorf("MatchExclusionRepo.SetExclusion: lease: %w", err)
	}
	defer w.Release()

	rwDB, err := OpenReadWrite(r.pdb.Player.Path())
	if err != nil {
		return false, fmt.Errorf("MatchExclusionRepo.SetExclusion: open rw: %w", err)
	}
	defer rwDB.Close()

	current, err := excludedState(ctx, rwDB, matchID)
	if err != nil {
		return false, err
	}
	if current == excluded {
		return false, nil
	}
	if err := writeExclusion(ctx, rwDB.SQLDb(), matchID, excluded); err != nil {
		return false, err
	}
	// Toute écriture de player_match_enrichment invalide les lectures joueur mises en
	// cache : un champ de la table qu'elles porteraient resterait sinon périmé jusqu'au TTL.
	InvalidatePlayerReadCaches(ctx, r.pdb.XUID, r.pdb.TitleSlug)
	return true, nil
}

// writeExclusion écrit l'état et marque les notes à rejouer, en une transaction. Append-only #23645 : INSERT pur
// stage='exclusion', valeur booléenne EXPLICITE (is_excluded bidirectionnel, jamais NULL) ; le merge-on-read prend la
// dernière row du stage 'exclusion'. La marque se pose aussi sur une base sans révision rangée : un rejeu en cours, qui
// n'y a rien lu, voit alors que l'exclusion est arrivée après lui.
func writeExclusion(ctx context.Context, db *sql.DB, matchID string, excluded bool) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("MatchExclusionRepo.SetExclusion begin: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck // sans effet après Commit
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO player_match_enrichment (match_id, is_excluded, stage)
		VALUES (?, ?, 'exclusion')`, matchID, excluded); err != nil {
		return fmt.Errorf("MatchExclusionRepo.SetExclusion exec: %w", err)
	}
	if err := markScoresStale(ctx, tx); err != nil {
		return fmt.Errorf("MatchExclusionRepo.SetExclusion notes à rejouer: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("MatchExclusionRepo.SetExclusion commit: %w", err)
	}
	return nil
}

// markScoresStale remplace la révision des formules rangée par une marque datée, ou la crée.
func markScoresStale(ctx context.Context, tx *sql.Tx) error {
	now := time.Now().UTC()
	mark := "exclusion:" + now.Format(time.RFC3339Nano)
	res, err := tx.ExecContext(ctx, `UPDATE sync_meta SET value = ?, updated_at = ? WHERE key = ?`, mark, now, SyncMetaScoringRevision)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n > 0 {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO sync_meta (key, value, updated_at) VALUES (?, ?, ?)`, SyncMetaScoringRevision, mark, now)
	return err
}

// excludedState rend l'état courant du flag is_excluded d'un match, lu sur la vue
// player_match_enrichment_latest (append-only) ; faux si aucune ligne n'existe.
func excludedState(ctx context.Context, db *DB, matchID string) (bool, error) {
	var excluded bool
	err := db.QueryRow(ctx, `
		SELECT COALESCE(is_excluded, FALSE)
		FROM player_match_enrichment_latest
		WHERE match_id = ?
		LIMIT 1`, matchID).Scan(&excluded)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("MatchExclusionRepo.SetExclusion état courant: %w", err)
	}
	return excluded, nil
}

// GetMatchRegistryInfo lit shared.match_registry pour un match donné.
// Renvoie domain.ErrMatchNotFound si le match n'existe pas.
func (r *MatchExclusionRepo) GetMatchRegistryInfo(ctx context.Context, matchID string) (domain.MatchRegistryInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	var (
		info        domain.MatchRegistryInfo
		startTime   time.Time
		isRanked    sql.NullBool
		isFirefight sql.NullBool
		pairName    sql.NullString
	)
	db, release, err := r.pdb.SharedReadDB().Get(ctx)
	if err != nil {
		return domain.MatchRegistryInfo{}, fmt.Errorf("MatchExclusionRepo.GetMatchRegistryInfo: %w", err)
	}
	defer release()

	err = db.QueryRowContext(ctx, `
		SELECT
			match_id,
			start_time,
			COALESCE(is_ranked, FALSE)    AS is_ranked,
			COALESCE(is_firefight, FALSE) AS is_firefight,
			COALESCE(pair_name, '')       AS pair_name
		FROM match_registry
		WHERE match_id = ?
		LIMIT 1
	`, matchID).Scan(&info.MatchID, &startTime, &isRanked, &isFirefight, &pairName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.MatchRegistryInfo{}, domain.ErrMatchNotFound
		}
		return domain.MatchRegistryInfo{}, fmt.Errorf("MatchExclusionRepo.GetMatchRegistryInfo: %w", err)
	}
	info.StartTime = startTime
	if isRanked.Valid {
		info.IsRanked = isRanked.Bool
	}
	if isFirefight.Valid {
		info.IsFirefight = isFirefight.Bool
	}
	if pairName.Valid {
		info.PairName = pairName.String
	}
	return info, nil
}
