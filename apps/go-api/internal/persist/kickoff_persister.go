// Package persist — kickoff_persister.go : LE persisteur du coup d'envoi d'un match et du temps
// de jeu de ses joueurs (ADR 0050).
//
// # CE QU'IL ÉCRIT
//
// Pour UN match et dans UNE transaction : `match_registry.real_start_time` et
// `match_registry.real_start_source`, la durée et l'heure de fin du registre quand la reprise des durées
// les corrige (`duration_seconds`, `end_time`, `end_time_utc`), puis
// `match_participants.time_played_seconds` des joueurs dont la valeur change. L'appelant (paquet `sync/kickoff`) a lu l'état rangé, résolu le coup
// d'envoi par `timeline.ResolveKickoff` et calculé le temps de jeu sur ce coup d'envoi ; il ne
// passe que ce qui diffère de la base. Ce fichier ÉCRIT, il ne décide rien. Hors de lui, seules
// les insertions de la synchronisation posent ces colonnes (garde-rail
// `archlint/kickoff_write_guard_test.go`).
//
// # ART-SAFETY
//
// UN `UPDATE ... WHERE match_id = ?` (registre) et UN `UPDATE ... WHERE match_id = ? AND xuid = ?`
// par joueur, séquentiels, sous transaction et sous le writer exclusif de l'appelant : la forme
// row-by-row autorisée par `internal/sync/no_art_patterns_test.go`. Aucune des trois colonnes
// n'est indexée.
package persist

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"levelup/go-api/pkg/duckdbkeys"
)

// KickoffValue est le coup d'envoi à ranger au registre d'un match.
type KickoffValue struct {
	// RealStart : l'instant du coup d'envoi en UTC ; nil = inconnu (colonne remise à NULL).
	RealStart *time.Time
	// Source : `film`, `api`, ou vide (inconnu, rangé NULL).
	Source string
}

// PlayerTimePlayed est le temps de jeu à ranger pour un joueur du match.
type PlayerTimePlayed struct {
	XUID    string
	Seconds int
}

// MatchDuration est la durée du match et l'heure de fin à ranger au registre : la reprise des durées
// écrêtées les corrige à partir d'une relecture de l'API ; les écritures de coup d'envoi n'y touchent pas.
type MatchDuration struct {
	// DurationSeconds : la durée du match (`duration_seconds`).
	DurationSeconds int
	// EndTime : l'heure de fin (UTC, `end_time` et `end_time_utc`) ; nil = laissée telle quelle.
	EndTime *time.Time
}

// MatchKickoffWrite est l'écriture d'UN match.
type MatchKickoffWrite struct {
	MatchID string
	// Kickoff : le coup d'envoi à ranger ; nil = registre déjà à jour, rien à y écrire.
	Kickoff *KickoffValue
	// Duration : la durée et l'heure de fin à ranger ; nil = registre déjà juste sur ce point.
	Duration *MatchDuration
	// TimePlayed : les joueurs dont le temps de jeu change.
	TimePlayed []PlayerTimePlayed
	// ReplayMarks : les joueurs dont les notes sont à rejouer parce que leur temps de jeu ou la durée de leur match
	// vient de changer (publication d'un rejeu, reprise des durées, commande `backfill-kickoff`) ; posées dans la même transaction (cf. scoring_replay_mark.go).
	ReplayMarks []string
}

// KickoffPersister écrit le coup d'envoi et le temps de jeu d'un match. `db` doit porter un write
// lease actif sur la base partagée du titre.
type KickoffPersister struct {
	db txBeginner
}

// NewKickoffPersister construit le persister.
func NewKickoffPersister(db txBeginner) *KickoffPersister {
	return &KickoffPersister{db: db}
}

// WriteMatch écrit, dans une transaction, le coup d'envoi et les temps de jeu d'un match. Une
// écriture vide ne fait rien ; une erreur annule tout le match.
func (p *KickoffPersister) WriteMatch(ctx context.Context, w MatchKickoffWrite) error {
	if w.MatchID == "" {
		return errors.New("persist: KickoffPersister.WriteMatch: matchID vide")
	}
	if w.Kickoff == nil && w.Duration == nil && len(w.TimePlayed) == 0 && len(w.ReplayMarks) == 0 {
		return nil
	}
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("persist: WriteMatch BeginTx %s: %w", w.MatchID, err)
	}
	defer func() { _ = tx.Rollback() }() // no-op après Commit réussi

	if err := writeRegistry(ctx, tx, w); err != nil {
		return err
	}
	if err := writePlayers(ctx, tx, w); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("persist: WriteMatch Commit %s: %w", w.MatchID, err)
	}
	return nil
}

// writePlayers range, dans la transaction du match, le temps de jeu des joueurs puis les marques « notes à
// rejouer » (cf. scoring_replay_mark.go).
func writePlayers(ctx context.Context, tx *sql.Tx, w MatchKickoffWrite) error {
	for _, tp := range w.TimePlayed {
		if _, err := tx.ExecContext(ctx, `
			UPDATE match_participants
			SET time_played_seconds = ?
			WHERE match_id = ? AND xuid = ?`, tp.Seconds, w.MatchID, tp.XUID); err != nil {
			return fmt.Errorf("persist: WriteMatch temps de jeu %s/%s: %w", w.MatchID, tp.XUID, err)
		}
	}
	now := time.Now().UTC()
	for _, xuid := range w.ReplayMarks {
		if err := setSyncMeta(ctx, tx, ScoringReplayMarkKey(xuid), nouvelleMarque(now), now); err != nil {
			return fmt.Errorf("persist: WriteMatch marque de rejeu des notes %s/%s: %w", w.MatchID, xuid, err)
		}
	}
	return nil
}

// writeRegistry range, dans la transaction du match, le coup d'envoi puis la durée et l'heure de fin quand
// l'écriture les porte.
func writeRegistry(ctx context.Context, tx *sql.Tx, w MatchKickoffWrite) error {
	if w.Kickoff != nil {
		var realStart any
		if w.Kickoff.RealStart != nil {
			realStart = w.Kickoff.RealStart.UTC()
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE match_registry
			SET real_start_time = ?, real_start_source = ?
			WHERE match_id = ?`, realStart, nullableStr(w.Kickoff.Source), w.MatchID); err != nil {
			return fmt.Errorf("persist: WriteMatch registre %s: %w", w.MatchID, err)
		}
	}
	if w.Duration != nil {
		return writeDuration(ctx, tx, w.MatchID, *w.Duration)
	}
	return nil
}

// writeDuration range la durée du match, et son heure de fin quand elle est fournie : un UPDATE par
// match, sur des colonnes sans index.
func writeDuration(ctx context.Context, tx *sql.Tx, matchID string, d MatchDuration) error {
	if d.EndTime == nil {
		if _, err := tx.ExecContext(ctx, `
			UPDATE match_registry
			SET duration_seconds = ?
			WHERE match_id = ?`, d.DurationSeconds, matchID); err != nil {
			return fmt.Errorf("persist: WriteMatch durée %s: %w", matchID, err)
		}
		return nil
	}
	// `end_time_utc` reçoit l'instant ; `end_time` (TIMESTAMP naïf) reçoit le même instant décalé comme
	// `start_time` l'est de `start_time_utc` sur cette ligne (les lignes anciennes portent l'heure de Paris,
	// les récentes l'UTC) : la ligne garde sa convention.
	end := d.EndTime.UTC()
	var start time.Time
	var startUTC sql.NullTime
	if err := tx.QueryRowContext(ctx, `SELECT start_time, start_time_utc FROM match_registry WHERE match_id = ?`,
		matchID).Scan(&start, &startUTC); err != nil {
		return fmt.Errorf("persist: WriteMatch lecture du début %s: %w", matchID, err)
	}
	endNaive := end
	if startUTC.Valid {
		// `start_time` se lit comme une heure murale : l'écart avec l'instant UTC est le décalage de la ligne.
		endNaive = end.Add(time.Date(start.Year(), start.Month(), start.Day(), start.Hour(), start.Minute(), start.Second(), start.Nanosecond(), time.UTC).
			Sub(startUTC.Time.UTC()))
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE match_registry
		SET duration_seconds = ?, end_time = ?, end_time_utc = ?
		WHERE match_id = ?`, d.DurationSeconds, endNaive, end, matchID); err != nil {
		return fmt.Errorf("persist: WriteMatch durée et fin %s: %w", matchID, err)
	}
	return nil
}

// StoreRevision range dans `sync_meta` de la base partagée la révision du rattrapage qui vient de
// réussir (SELECT puis UPDATE ou INSERT : jamais d'ON CONFLICT sur la clé, cf. duckdbkeys.Upsert).
func (p *KickoffPersister) StoreRevision(ctx context.Context, key, value string) error {
	if key == "" || value == "" {
		return errors.New("persist: StoreRevision: clé ou valeur vide")
	}
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("persist: StoreRevision BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // no-op après Commit réussi
	now := time.Now().UTC()
	if err := (duckdbkeys.Upsert{
		ExistsSQL: `SELECT 1 FROM sync_meta WHERE key = ?`, ExistsArgs: []any{key},
		UpdateSQL:  `UPDATE sync_meta SET value = ?, updated_at = ? WHERE key = ?`,
		UpdateArgs: []any{value, now, key},
		InsertSQL:  `INSERT INTO sync_meta (key, value, updated_at) VALUES (?, ?, ?)`,
		InsertArgs: []any{key, value, now},
	}).Exec(ctx, tx); err != nil {
		return fmt.Errorf("persist: StoreRevision %s: %w", key, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("persist: StoreRevision Commit: %w", err)
	}
	return nil
}
