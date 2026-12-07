// Package persist — scoring_replay_mark.go : la marque « notes à rejouer » d'un joueur (ADR 0050).
//
// Quand la publication d'un rejeu, la reprise des durées ou la commande `levelup backfill-kickoff` change le temps
// de jeu d'un joueur d'un écart qui se voit dans ses notes (ou, pour la reprise des durées, la durée de son match), les notes déjà calculées (performance, LUSR) sont périmées. Le persisteur du coup
// d'envoi pose alors, dans la transaction qui écrit le temps de jeu, la marque de ce joueur dans le `sync_meta`
// de la base partagée ; le post-sync du joueur la lit, rejoue ses notes UNE fois pour toutes les marques
// accumulées, puis la lève. La marque est une valeur de `sync_meta` (SELECT puis UPDATE ou INSERT, jamais d'ON
// CONFLICT ni de DELETE) : l'instant de la pose (au nanoseconde, avec un compteur de pose, donc différent à chaque pose) quand elle est
// posée, vide quand elle est levée.
package persist

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"levelup/go-api/pkg/duckdbkeys"
)

// scoringReplayMarkPrefix précède l'identifiant du joueur dans la clé de la marque.
const scoringReplayMarkPrefix = "scoring_replay_pending:"

// ScoringReplayMarkKey rend la clé `sync_meta` (base partagée) de la marque « notes à rejouer » du joueur.
func ScoringReplayMarkKey(xuid string) string { return scoringReplayMarkPrefix + xuid }

// marqueSeq rend la valeur d'une marque différente à chaque pose, dans le processus et entre processus : l'instant au
// nanoseconde, suivi d'un compteur de pose. Deux poses d'une même seconde (ou d'un même instant) ne se confondent pas, et
// la levée conditionnelle ([KickoffPersister.ClearScoringReplay]) distingue la marque lue de la marque reposée.
var marqueSeq atomic.Uint64

func nouvelleMarque(at time.Time) string {
	return at.UTC().Format(time.RFC3339Nano) + "#" + strconv.FormatUint(marqueSeq.Add(1), 10)
}

// ScoringReplayMarkPosedAt rend l'instant de la dernière pose d'une marque lue ; faux pour une marque levée (vide)
// ou une valeur dont l'instant ne se lit pas.
func ScoringReplayMarkPosedAt(v string) (time.Time, bool) {
	head, _, _ := strings.Cut(strings.TrimSpace(v), "#")
	if head == "" {
		return time.Time{}, false
	}
	at, err := time.Parse(time.RFC3339Nano, head)
	if err != nil {
		return time.Time{}, false
	}
	return at, true
}

// MarkScoringReplay pose, dans une transaction, la marque « notes à rejouer » des joueurs hors de l'écriture d'un
// match : un match ancien rangé sous le filigrane LUSR d'un joueur reste sans note tant qu'un rejeu complet ne l'a pas
// repris. `db` doit porter un write lease actif sur la base partagée du titre. Sans joueur, rien n'est écrit.
func (p *KickoffPersister) MarkScoringReplay(ctx context.Context, xuids ...string) error {
	if len(xuids) == 0 {
		return nil
	}
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("persist: MarkScoringReplay BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // no-op après Commit réussi
	now := time.Now().UTC()
	for _, xuid := range xuids {
		if xuid == "" {
			return errors.New("persist: MarkScoringReplay: xuid vide")
		}
		if err := setSyncMeta(ctx, tx, ScoringReplayMarkKey(xuid), nouvelleMarque(now), now); err != nil {
			return fmt.Errorf("persist: MarkScoringReplay %s: %w", xuid, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("persist: MarkScoringReplay Commit: %w", err)
	}
	return nil
}

// setSyncMeta range une valeur de `sync_meta` sur q : SELECT puis UPDATE ou INSERT.
func setSyncMeta(ctx context.Context, q duckdbkeys.Querier, key, value string, at time.Time) error {
	return duckdbkeys.Upsert{
		ExistsSQL: `SELECT 1 FROM sync_meta WHERE key = ?`, ExistsArgs: []any{key},
		UpdateSQL:  `UPDATE sync_meta SET value = ?, updated_at = ? WHERE key = ?`,
		UpdateArgs: []any{value, at, key},
		InsertSQL:  `INSERT INTO sync_meta (key, value, updated_at) VALUES (?, ?, ?)`,
		InsertArgs: []any{key, value, at},
	}.Exec(ctx, q)
}

// ClearScoringReplay lève la marque « notes à rejouer » du joueur, après un rejeu réussi de ses notes, À
// CONDITION qu'elle porte encore la valeur lue avant le rejeu (seen) : une marque reposée pendant le rejeu
// (un temps de jeu changé après sa lecture) reste, et le prochain post-sync rejoue de nouveau.
func (p *KickoffPersister) ClearScoringReplay(ctx context.Context, xuid, seen string) error {
	if xuid == "" || seen == "" {
		return errors.New("persist: ClearScoringReplay: xuid ou valeur lue vide")
	}
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("persist: ClearScoringReplay BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // no-op après Commit réussi
	if _, err := tx.ExecContext(ctx, `UPDATE sync_meta SET value = '', updated_at = ? WHERE key = ? AND value = ?`,
		time.Now().UTC(), ScoringReplayMarkKey(xuid), seen); err != nil {
		return fmt.Errorf("persist: ClearScoringReplay %s: %w", xuid, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("persist: ClearScoringReplay Commit: %w", err)
	}
	return nil
}
