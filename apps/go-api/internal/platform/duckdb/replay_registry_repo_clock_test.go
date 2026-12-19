package duckdb

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

// MatchClock rend le début canonique du match (start_time_utc, sinon start_time lu en UTC) et son coup d'envoi en ms
// depuis ce début ; le coup d'envoi inconnu reste nil, le match absent rend une horloge vide.
func TestReplayRegistryRepo_MatchClock(t *testing.T) {
	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	for _, q := range []string{
		`CREATE TABLE match_registry (match_id VARCHAR, start_time TIMESTAMP, start_time_utc TIMESTAMPTZ, real_start_time TIMESTAMP)`,
		`INSERT INTO match_registry VALUES
			('aaaaaaaa-0000-4000-8000-000000000001', TIMESTAMP '2026-11-10 20:30:00', TIMESTAMPTZ '2026-11-10 19:30:00+00', TIMESTAMP '2026-11-10 19:30:25'),
			('bbbbbbbb-0000-4000-8000-000000000002', TIMESTAMP '2026-11-11 18:00:00', NULL, NULL)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	repo := NewReplayRegistryRepo(db, nil)
	ctx := context.Background()

	got, err := repo.MatchClock(ctx, "aaaaaaaa-0000-4000-8000-000000000001")
	if err != nil {
		t.Fatalf("MatchClock: %v", err)
	}
	if want := time.Date(2026, 11, 10, 19, 30, 0, 0, time.UTC); !got.StartUTC.Equal(want) {
		t.Errorf("début = %v, attendu %v", got.StartUTC, want)
	}
	if got.T0Ms == nil || *got.T0Ms != 25_000 {
		t.Errorf("coup d'envoi = %v, attendu 25000 ms", got.T0Ms)
	}

	// Sans start_time_utc : start_time lu en UTC ; sans real_start_time : coup d'envoi inconnu.
	got, err = repo.MatchClock(ctx, "bbbbbbbb-0000-4000-8000-000000000002")
	if err != nil {
		t.Fatalf("MatchClock: %v", err)
	}
	if want := time.Date(2026, 11, 11, 18, 0, 0, 0, time.UTC); !got.StartUTC.Equal(want) {
		t.Errorf("début de repli = %v, attendu %v", got.StartUTC, want)
	}
	if got.T0Ms != nil {
		t.Errorf("coup d'envoi = %d, attendu inconnu", *got.T0Ms)
	}

	got, err = repo.MatchClock(ctx, "cccccccc-0000-4000-8000-000000000003")
	if err != nil || !got.StartUTC.IsZero() || got.T0Ms != nil {
		t.Errorf("match absent : %+v, %v ; attendu une horloge vide", got, err)
	}
}
