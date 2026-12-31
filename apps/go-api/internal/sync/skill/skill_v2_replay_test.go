//go:build cgo

package skill

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"
	"time"

	"levelup/go-api/internal/persist"
)

// newReplayWorld : base jumelle dont la partie déjà traitée est notée par un cycle ordinaire, puis les arrivées.
func newReplayWorld(t *testing.T) parityWorld {
	t.Helper()
	w := newParityWorld(t)
	seedShadowFixtures(t, w.shared, parityHistory()...)
	if _, err := RunLUSRV2ShadowOwnerOnly(context.Background(), w.player, &orderTrackingAccess{db: w.shared}, "owner"); err != nil {
		t.Fatalf("partie déjà traitée : %v", err)
	}
	seedShadowFixtures(t, w.shared, parityArrivals()...)
	return w
}

// Un rejeu en mémoire écrit les mêmes états et les mêmes notes qu'un cycle ordinaire, sur plusieurs segments, avec un
// match en échec, et ne prend l'écrivain partagé qu'une fois, sans lecture en vol.
func TestLUSRV2Replay_MemesEcrituresQuUnCycleOrdinaire(t *testing.T) {
	withBurstLimits(t, lusrBurstLimits{maxMatches: 2, maxHold: time.Hour, now: time.Now})
	cycle, replay := newReplayWorld(t), newReplayWorld(t)
	ctx := context.Background()
	before := countStateRows(t, replay.shared)

	nCycle, err := RunLUSRV2ShadowOwnerOnly(ctx, cycle.player, &orderTrackingAccess{db: cycle.shared}, "owner")
	if err != nil {
		t.Fatalf("cycle ordinaire : %v", err)
	}
	acc := &orderTrackingAccess{db: replay.shared}
	yields := 0
	nReplay, err := RunLUSRV2ShadowOwnerOnly(ctx, replay.player, acc, "owner", WithInMemoryReplay(),
		WithBetweenBursts(func(context.Context) error { yields++; return nil }))
	if err != nil {
		t.Fatalf("rejeu en mémoire : %v", err)
	}
	if nCycle != 3 || nReplay != 3 {
		t.Errorf("matchs traités : cycle %d, rejeu %d, attendu 3 et 3", nCycle, nReplay)
	}
	if acc.writeCalls != 1 || acc.violation != "" {
		t.Errorf("écrivain partagé pris %d fois (attendu 1) ; garde : %q", acc.writeCalls, acc.violation)
	}
	if yields == 0 {
		t.Error("aucune cession entre les segments")
	}
	if after := countStateRows(t, replay.shared); after <= before {
		t.Fatalf("le rejeu n'a écrit aucun état (%d puis %d lignes)", before, after)
	}
	if a, b := statesByGroup(t, cycle.shared), statesByGroup(t, replay.shared); !reflect.DeepEqual(a, b) {
		t.Fatalf("états différents\ncycle = %+v\nrejeu = %+v", a, b)
	}
	if a, b := dumpParityRanks(t, cycle.player), dumpParityRanks(t, replay.player); !reflect.DeepEqual(a, b) {
		t.Fatalf("notes différentes\ncycle = %+v\nrejeu = %+v", a, b)
	}
}

// statesByGroup rend les états écrits, groupe par groupe, dans l'ordre d'écriture et sans identifiant : la relecture en
// base des groupes voisins n'a pas d'ordre fixé, donc l'ordre entre deux groupes d'un même match n'en est pas un.
func statesByGroup(t *testing.T, db *sql.DB) map[string][]parityStateRow {
	t.Helper()
	out := make(map[string][]parityStateRow)
	for _, r := range dumpParityStates(t, db) {
		r.id = 0
		out[r.group] = append(out[r.group], r)
	}
	return out
}

// Un rejeu interrompu entre deux segments n'écrit aucun état : le filigrane ne bouge pas, le cycle suivant reprend tout.
func TestLUSRV2Replay_InterrompuNEcritAucunEtat(t *testing.T) {
	withBurstLimits(t, lusrBurstLimits{maxMatches: 2, maxHold: time.Hour, now: time.Now})
	interrupted, whole := newReplayWorld(t), newReplayWorld(t)
	ctx := context.Background()
	before := countStateRows(t, interrupted.shared)
	refused := errors.New("verrou de la base du joueur non repris")
	acc := &orderTrackingAccess{db: interrupted.shared}
	if _, err := RunLUSRV2ShadowOwnerOnly(ctx, interrupted.player, acc, "owner", WithInMemoryReplay(),
		WithBetweenBursts(func(context.Context) error { return refused })); !errors.Is(err, refused) {
		t.Fatalf("err = %v, attendu l'erreur de la cession", err)
	}
	if after := countStateRows(t, interrupted.shared); after != before || acc.writeCalls != 0 {
		t.Fatalf("états %d puis %d, %d prise(s) de l'écrivain : attendu aucune écriture", before, after, acc.writeCalls)
	}
	for _, w := range []parityWorld{interrupted, whole} {
		if _, err := RunLUSRV2ShadowOwnerOnly(ctx, w.player, &orderTrackingAccess{db: w.shared}, "owner", WithInMemoryReplay()); err != nil {
			t.Fatal(err)
		}
	}
	if a, b := statesByGroup(t, whole.shared), statesByGroup(t, interrupted.shared); !reflect.DeepEqual(a, b) {
		t.Fatalf("reprise après interruption : états différents\nattendu %+v\nobtenu %+v", a, b)
	}
}

// replayNotes sert la même note précédente que la recherche en base : date strictement antérieure, dernière écriture
// d'abord à date égale, matchs exclus et match courant sautés, note réécrite qui remplace l'ancienne.
func TestReplayNotes_Previous(t *testing.T) {
	n := &replayNotes{byGroup: map[string][]replayNote{}, groupOf: map[string]string{}}
	at := func(h int) *time.Time { d := time.Date(2025, 1, 1, h, 0, 0, 0, time.UTC); return &d }
	rec := func(id string, start *time.Time, rating float64) {
		n.record(persist.LUSRRatingInsert{MatchID: id, PlaylistGroup: "g", StartTime: start, RatingValue: rating})
	}
	rec("sans-date", nil, 1)
	rec("c", at(3), 30)
	rec("a", at(1), 10)
	rec("b", at(2), 20)
	rec("b2", at(2), 21)
	rec("a", at(1), 11)

	for _, tc := range []struct {
		name     string
		q        previousQuery
		notNull  string
		want     float64
		wantNone bool
	}{
		{"la plus récente avant la date", previousQuery{group: "g", matchID: "x", start: *at(4)}, "rating_value", 30, false},
		{"date égale exclue, dernière écrite d'abord", previousQuery{group: "g", matchID: "x", start: *at(3)}, "rating_value", 21, false},
		{"match exclu sauté", previousQuery{group: "g", matchID: "x", start: *at(3), excluded: map[string]bool{"b2": true}}, "rating_value", 20, false},
		{"note réécrite", previousQuery{group: "g", matchID: "x", start: *at(2)}, "rating_value", 11, false},
		{"seule une note sans date précède", previousQuery{group: "g", matchID: "x", start: *at(1)}, "rating_value", 1, false},
		{"match courant sauté", previousQuery{group: "g", matchID: "sans-date", start: *at(1)}, "rating_value", 0, true},
		{"aucun palier rangé", previousQuery{group: "g", matchID: "x", start: *at(4)}, "tier", 0, true},
		{"autre groupe", previousQuery{group: "h", matchID: "x", start: *at(4)}, "rating_value", 0, true},
	} {
		got := n.previous(tc.q, tc.notNull)
		if (got == nil) != tc.wantNone || (got != nil && got.rating.Float64 != tc.want) {
			t.Errorf("%s : obtenu %+v, attendu %v (aucune : %v)", tc.name, got, tc.want, tc.wantNone)
		}
	}
	if len(n.byGroup["g"]) != 5 {
		t.Errorf("%d notes, attendu 5 (une par match)", len(n.byGroup["g"]))
	}
}

// asReadBack rend exactement ce que la base relit d'une colonne FLOAT.
func TestAsReadBack_EgaleUneRelectureEnBase(t *testing.T) {
	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close() //nolint:errcheck
	for _, v := range []float64{0, 1234.56789, 25.333333333, 987.654321, 1e-7, 1500} {
		var want float64
		if err := db.QueryRow(`SELECT CAST(? AS FLOAT)`, v).Scan(&want); err != nil {
			t.Fatal(err)
		}
		if got := asReadBack(v); got != want {
			t.Errorf("asReadBack(%v) = %v, la base relit %v", v, got, want)
		}
	}
}
