// Package persist — role_timeline_persister.go : écriture INSERT-ONLY des RÔLES MVP ET LVP DANS LE
// TEMPS d'un match (rôle de chaque tranche de 30 s, temps passé par chaque joueur dans chaque rôle),
// calculés par `analysis/roletimeline` sur l'artefact de rejeu et le tableau final.
//
// Une destination, une transaction :
//
//	shared.match_role_timeline   une ligne `match` par passe, une ligne `player` par joueur classé,
//	                             une ligne `slice` par tranche (append-only, vue
//	                             match_role_timeline_latest — ADR 0026)
//
// # LA LIGNE « MATCH », ET POURQUOI ELLE EXISTE
//
// Une passe s'écrit TOUJOURS, même refusée : la ligne `match` porte la couverture (mesurée ou non, et
// la raison du refus) et la révision du calcul, et fait que la vue `_latest` retient la passe entière.
// Sans elle, un match dont la re-projection est devenue un refus servirait à jamais les tranches de la
// passe précédente (piège ADR 0026). « Non mesuré » ne se confond jamais avec « aucun rôle ».
//
// # ANTI-ART (ADR 0019/0026/0030)
//
// INSERT purs. Aucun DELETE, aucun UPDATE, aucun ON CONFLICT : `match_role_timeline` entre dans les
// tables PROTÉGÉES de `no_art_patterns_test.go` (ainsi que dans `sync/append_only_state_guard_test.go`,
// la regexp de `duckdb/no_raw_rating_reads_test.go` et le registre de compaction).
//
// PRÉ-REQUIS : le caller doit tenir le lease RW sur shared_matches_v2.duckdb.

package persist

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Les trois natures de ligne de `match_role_timeline`. Valeurs de DONNÉE, jamais des libellés.
const (
	RoleTimelineRowKindMatch  = "match"
	RoleTimelineRowKindPlayer = "player"
	RoleTimelineRowKindSlice  = "slice"
)

// RoleTimelinePlayer : le temps passé par UN joueur dans chaque rôle, en millisecondes de la partie
// jouée.
type RoleTimelinePlayer struct {
	XUID string `json:"xuid"`
	// MVPMS, LVPMS : temps passé MVP, LVP. RankedMS : temps passé dans le classement.
	MVPMS    int64 `json:"mvp_ms"`
	LVPMS    int64 `json:"lvp_ms"`
	RankedMS int64 `json:"ranked_ms"`
	// JoinedMS : entrée dans le classement, depuis le coup d'envoi.
	JoinedMS int64 `json:"joined_ms"`
}

// RoleTimelineSlice : une tranche et ses titulaires (vide = aucun).
type RoleTimelineSlice struct {
	Index   int    `json:"index"`
	StartMS int64  `json:"start_ms"`
	EndMS   int64  `json:"end_ms"`
	MVPXUID string `json:"mvp_xuid,omitempty"`
	LVPXUID string `json:"lvp_xuid,omitempty"`
}

// RoleTimelineBatch est LE RÉSULTAT D'UNE PASSE de calcul des rôles d'un match. L'unité de
// production est le MATCH ENTIER.
type RoleTimelineBatch struct {
	MatchID string `json:"match_id"`
	// Measured faux = « rôles non mesurés » : Reason dit pourquoi, aucune ligne de joueur ni de tranche.
	Measured bool   `json:"measured"`
	Reason   string `json:"reason,omitempty"`
	// DocSchema : version de schéma de l'artefact lu (diagnostic).
	DocSchema int `json:"doc_schema"`
	// CalcRev : révision du calcul (`roletimeline.Rev`), clé du rattrapage. SliceMS : largeur d'une tranche.
	CalcRev int `json:"calc_rev"`
	SliceMS int `json:"slice_ms"`
	// MeasuredMS : durée de la partie jouée. Estimated : dégâts et précision estimés avant la dernière tranche.
	MeasuredMS int64                `json:"measured_ms"`
	Estimated  bool                 `json:"estimated"`
	Players    []RoleTimelinePlayer `json:"players,omitempty"`
	Slices     []RoleTimelineSlice  `json:"slices,omitempty"`
}

// RoleTimelinePersister écrit une passe des rôles dans shared_matches_v2.duckdb.
type RoleTimelinePersister struct {
	db txBeginner
}

// NewRoleTimelinePersister construit un persister. `db` doit tenir le lease RW sur shared.
func NewRoleTimelinePersister(db txBeginner) *RoleTimelinePersister {
	return &RoleTimelinePersister{db: db}
}

// Persist écrit le sous-batch `batch.Shared.RoleTimeline` s'il existe. No-op sinon. Chemin
// BatchBuilder ; le chemin direct (dérivations d'un artefact rangé, rattrapage) passe par
// [RoleTimelinePersister.PersistPass].
func (p *RoleTimelinePersister) Persist(ctx context.Context, batch *MatchBatch) error {
	if batch == nil {
		return errors.New("persist: RoleTimelinePersister.Persist: batch nil")
	}
	if batch.Shared.RoleTimeline == nil {
		return nil
	}
	return p.PersistPass(ctx, *batch.Shared.RoleTimeline)
}

const insertRoleTimelineSQL = `
	INSERT INTO match_role_timeline (
		match_id, decode_pass, written_at, row_kind,
		measured, unmeasured_reason, doc_schema, calc_rev, slice_ms, measured_ms, estimated,
		xuid, mvp_ms, lvp_ms, ranked_ms, joined_ms,
		slice_index, start_ms, end_ms, mvp_xuid, lvp_xuid
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

// PersistPass écrit UNE passe en 1 transaction, en INSERT purs : la ligne match, les joueurs, puis
// les tranches.
func (p *RoleTimelinePersister) PersistPass(ctx context.Context, in RoleTimelineBatch) error {
	if err := ValidateRoleTimelineBatch(in); err != nil {
		return err
	}
	// Le tirage AVANT la transaction : un decode_pass non distinguable ferait rendre à la vue
	// _latest un MÉLANGE de passes (cf. newDecodePassID).
	pass, err := newDecodePassID()
	if err != nil {
		return err
	}
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("persist: BeginTx match_role_timeline %s: %w", in.MatchID, err)
	}
	defer func() { _ = tx.Rollback() }() // no-op après Commit

	stmt, err := tx.PrepareContext(ctx, insertRoleTimelineSQL)
	if err != nil {
		return fmt.Errorf("persist: prepare match_role_timeline %s: %w", in.MatchID, err)
	}
	defer func() { _ = stmt.Close() }()

	now := time.Now().UTC()
	common := []any{in.Measured, in.Reason, in.DocSchema, in.CalcRev, in.SliceMS, in.MeasuredMS, in.Estimated}
	exec := func(kind string, specific ...any) error {
		args := append([]any{in.MatchID, pass, now, kind}, common...)
		args = append(args, specific...)
		if _, err := stmt.ExecContext(ctx, args...); err != nil {
			return fmt.Errorf("persist: INSERT match_role_timeline %s/%s: %w", in.MatchID, kind, err)
		}
		return nil
	}
	if err := exec(RoleTimelineRowKindMatch, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil); err != nil {
		return err
	}
	for _, pl := range in.Players {
		if err := exec(RoleTimelineRowKindPlayer, pl.XUID, pl.MVPMS, pl.LVPMS, pl.RankedMS, pl.JoinedMS,
			nil, nil, nil, nil, nil); err != nil {
			return err
		}
	}
	for _, s := range in.Slices {
		if err := exec(RoleTimelineRowKindSlice, nil, nil, nil, nil, nil,
			s.Index, s.StartMS, s.EndMS, nullIfEmpty(s.MVPXUID), nullIfEmpty(s.LVPXUID)); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("persist: Commit match_role_timeline %s: %w", in.MatchID, err)
	}
	return nil
}
