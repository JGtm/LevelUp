package persist

// event_surfaces_persister.go — l'écriture des surfaces DÉRIVÉES de la timeline d'events d'un match déjà
// rangé (précision par arme, assistances et temps forts « mode » de Halo 5), par le rattrapage des matchs
// collectés avant ces surfaces.
//
// INSERT-ONLY, comme toute écriture per-match sur une base partagée (ADR 0019) : `highlight_events` porte
// des index ART (clé primaire, `idx_highlight_match`, `idx_events_match_type`), un DELETE y est le
// déclencheur du bug `Failed to delete all rows from index`. L'idempotence est celle de la complétion : on
// n'insère que le surplus de ce que la base porte déjà pour chaque clé (events_completion_surplus.go), donc
// rejouer un match ne change rien. Les lignes déjà en base ne sont pas réécrites : une surface déjà posée
// reste telle qu'elle est.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// EventSurfacesInput : les surfaces dérivées d'un match.
type EventSurfacesInput struct {
	MatchID        string
	WeaponAccuracy []WeaponAccuracyInsert
	// Highlights : lignes hors médaille (assistance, « mode »). Le code et le document sont ceux de
	// persistHighlightEvents (TypeHint, sinon DetailsJSON ; RawJSON).
	Highlights []HighlightEventInsert
}

// EventSurfacesPersister écrit les surfaces dérivées en une transaction sur le writer RW partagé.
type EventSurfacesPersister struct {
	db txBeginner
}

// NewEventSurfacesPersister construit un persister ; `db` tient le writer RW de la base partagée.
func NewEventSurfacesPersister(db txBeginner) *EventSurfacesPersister {
	return &EventSurfacesPersister{db: db}
}

// Persist insère, en une transaction, les lignes que le match ne porte pas encore et rend le nombre de
// lignes weapon_accuracy et highlight_events insérées par CET appel (0 quand tout était déjà là).
func (p *EventSurfacesPersister) Persist(ctx context.Context, in EventSurfacesInput) (weaponRows, eventRows int, err error) {
	if in.MatchID == "" {
		return 0, 0, errors.New("persist: EventSurfacesPersister: MatchID vide")
	}
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, fmt.Errorf("persist: EventSurfaces BeginTx %s: %w", in.MatchID, err)
	}
	defer func() { _ = tx.Rollback() }() // sans effet après Commit

	weapons, err := weaponAccuracySurplus(ctx, tx, in.MatchID, in.WeaponAccuracy)
	if err != nil {
		return 0, 0, err
	}
	if err = persistWeaponAccuracy(ctx, tx, weapons); err != nil {
		return 0, 0, err
	}

	highlights, err := highlightSurplusRows(ctx, tx, in.MatchID, in.Highlights)
	if err != nil {
		return 0, 0, err
	}
	if err = persistHighlightEvents(ctx, tx, highlights); err != nil {
		return 0, 0, err
	}

	if err = tx.Commit(); err != nil {
		return 0, 0, fmt.Errorf("persist: EventSurfaces Commit %s: %w", in.MatchID, err)
	}
	return len(weapons), len(highlights), nil
}

// weaponAccuracySurplus rend les lignes de rows dont (joueur, arme) n'est pas encore au match.
func weaponAccuracySurplus(ctx context.Context, tx *sql.Tx, matchID string, rows []WeaponAccuracyInsert) ([]WeaponAccuracyInsert, error) {
	if len(rows) == 0 {
		return nil, nil
	}
	type cle struct {
		xuid   string
		weapon uint64
	}
	res, err := tx.QueryContext(ctx, `SELECT xuid, CAST(weapon_id AS UBIGINT) FROM weapon_accuracy WHERE match_id = ?`, matchID)
	if err != nil {
		return nil, fmt.Errorf("persist: EventSurfaces lecture weapon_accuracy %s: %w", matchID, err)
	}
	defer func() { _ = res.Close() }()
	present := map[cle]bool{}
	for res.Next() {
		var c cle
		if err := res.Scan(&c.xuid, &c.weapon); err != nil {
			return nil, fmt.Errorf("persist: EventSurfaces scan weapon_accuracy %s: %w", matchID, err)
		}
		present[c] = true
	}
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("persist: EventSurfaces lecture weapon_accuracy %s: %w", matchID, err)
	}
	var out []WeaponAccuracyInsert
	for _, r := range rows {
		if !present[cle{r.XUID, r.WeaponID}] {
			out = append(out, r)
		}
	}
	return out, nil
}

// highlightSurplusRows rend les lignes de rows qui dépassent ce que le match porte déjà pour leur clé
// (type, instant, joueur), dans l'ordre de rows, avec leurs champs d'origine (joueur absent, code, document).
//
// Une ligne déjà au match sans joueur (alias inconnu à la première écriture) satisfait, une fois, la même
// clé (type, instant) d'une ligne dont le joueur est maintenant résolu : sans cette règle, le passage
// suivant écrirait la même assistance une seconde fois, sans qu'on puisse retirer la première (jamais de
// DELETE, jamais d'UPDATE).
func highlightSurplusRows(ctx context.Context, tx *sql.Tx, matchID string, rows []HighlightEventInsert) ([]HighlightEventInsert, error) {
	if len(rows) == 0 {
		return nil, nil
	}
	existing, err := loadExistingHighlights(ctx, tx, matchID)
	if err != nil {
		return nil, err
	}
	keys := make([]HLEventCompletion, len(rows))
	for i, r := range rows {
		keys[i] = HLEventCompletion{EventType: r.EventType, TimeMS: r.TimeMS}
		if r.XUID != nil {
			keys[i].XUID = *r.XUID
		}
	}
	kept, existing := absorbNullPlayerRows(keys, existing)
	var out []HighlightEventInsert
	for _, i := range highlightSurplusIdx(selectKeys(keys, kept), existing) {
		out = append(out, rows[kept[i]])
	}
	return out, nil
}

// absorbNullPlayerRows retire de la liste les lignes à joueur résolu qu'une ligne existante sans joueur de
// même (type, instant) satisfait, à raison d'une ligne existante par ligne retirée. Rend les rangs gardés,
// dans l'ordre, et les lignes existantes diminuées d'autant (copie : l'argument n'est pas modifié).
func absorbNullPlayerRows(keys []HLEventCompletion, existing existingHighlight) ([]int, existingHighlight) {
	groups := make(map[highlightGroup]int, len(existing.groups))
	for k, v := range existing.groups {
		groups[k] = v
	}
	left := make(map[highlightGroup]int, len(groups))
	for k, v := range groups {
		left[k] = v
	}
	kept := make([]int, 0, len(keys))
	for i, k := range keys {
		g := highlightGroup{k.EventType, k.TimeMS, k.XUID}
		if left[g] > 0 {
			left[g]--
			kept = append(kept, i)
			continue
		}
		null := highlightGroup{k.EventType, k.TimeMS, ""}
		if k.XUID != "" && left[null] > 0 {
			left[null]--
			groups[null]--
			continue // satisfaite par la ligne sans joueur déjà au match
		}
		kept = append(kept, i)
	}
	existing.groups = groups
	return kept, existing
}

// selectKeys rend les clés de rangs `kept`, dans l'ordre.
func selectKeys(keys []HLEventCompletion, kept []int) []HLEventCompletion {
	out := make([]HLEventCompletion, len(kept))
	for j, i := range kept {
		out[j] = keys[i]
	}
	return out
}
