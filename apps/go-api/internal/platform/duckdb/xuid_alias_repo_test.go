//go:build integration

package duckdb

import (
	"context"
	"database/sql"
	"testing"
)

func aliasDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("duckdb", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`CREATE TABLE xuid_aliases (xuid VARCHAR PRIMARY KEY, gamertag VARCHAR, last_seen TIMESTAMP);
		INSERT INTO xuid_aliases VALUES
		('1', 'Alpha', TIMESTAMP '2026-01-01 00:00:00'),
		('2', 'BETA', TIMESTAMP '2026-02-01 00:00:00'),
		('3', 'beta', TIMESTAMP '2026-03-01 00:00:00'),
		('4', 'Gamma', NULL)`); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestXuidAliasRepo_XUIDsByGamertags(t *testing.T) {
	r := NewXuidAliasRepo(aliasDB(t))
	got, err := r.XUIDsByGamertags(context.Background(), []string{"ALPHA", "Beta", "gamma", "inconnu", " "})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"alpha": "1", "beta": "3", "gamma": "4"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: %q, want %q (le plus récent l'emporte, casse ignorée)", k, got[k], v)
		}
	}
	if empty, err := r.XUIDsByGamertags(context.Background(), nil); err != nil || len(empty) != 0 {
		t.Errorf("liste vide : %v, %v", empty, err)
	}
}
