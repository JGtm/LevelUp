package duckdb

import (
	"database/sql"
	"testing"

	"levelup/go-api/internal/platform/duckdb/sqlfrag"
)

// SQLMatchEndMs donne le début plus la durée, jamais l'heure de fin du registre (qui suit l'écran de fin) ; l'heure
// de fin ne sert qu'à un match sans durée. Le début vient de `start_time_utc`, sinon de `start_time` lu en UTC.
func TestSQLMatchEndMs_DebutPlusDuree(t *testing.T) {
	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`CREATE TABLE match_registry (match_id VARCHAR, start_time TIMESTAMP, start_time_utc TIMESTAMPTZ,
		end_time TIMESTAMP, end_time_utc TIMESTAMPTZ, duration_seconds INTEGER)`); err != nil {
		t.Fatalf("create: %v", err)
	}
	for _, q := range []string{
		// Jeu de 600 s, l'API ferme l'écran de fin 29 s plus tard.
		`INSERT INTO match_registry VALUES ('avec_ecart', TIMESTAMP '2026-06-01 12:00:00', TIMESTAMPTZ '2026-06-01 12:00:00+00',
			TIMESTAMP '2026-06-01 12:10:29', TIMESTAMPTZ '2026-06-01 12:10:29+00', 600)`,
		// Ancienne ligne : début naïf en heure de Paris (UTC+2), seul le début UTC fait foi.
		`INSERT INTO match_registry VALUES ('ancienne', TIMESTAMP '2025-06-01 14:00:00', TIMESTAMPTZ '2025-06-01 12:00:00+00',
			TIMESTAMP '2025-06-01 14:10:00', TIMESTAMPTZ '2025-06-01 12:10:00+00', 600)`,
		// Sans début UTC : le début naïf est lu en UTC.
		`INSERT INTO match_registry VALUES ('sans_utc', TIMESTAMP '2026-06-01 12:00:00', NULL, NULL, NULL, 600)`,
		// Durée à 0 : traitée comme absente, repli sur l'heure de fin (jamais une fenêtre vide).
		`INSERT INTO match_registry VALUES ('duree_nulle', TIMESTAMP '2026-06-01 12:00:00', TIMESTAMPTZ '2026-06-01 12:00:00+00',
			TIMESTAMP '2026-06-01 12:08:00', TIMESTAMPTZ '2026-06-01 12:08:00+00', 0)`,
		// Sans durée : repli sur l'heure de fin du registre.
		`INSERT INTO match_registry VALUES ('sans_duree', TIMESTAMP '2026-06-01 12:00:00', TIMESTAMPTZ '2026-06-01 12:00:00+00',
			TIMESTAMP '2026-06-01 12:09:00', TIMESTAMPTZ '2026-06-01 12:09:00+00', NULL)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("insert: %v", err)
		}
	}
	const jun2026, jun2025 = int64(1780315200000), int64(1748779200000) // 2026-06-01 12:00 UTC, 2025-06-01 12:00 UTC
	want := map[string]int64{
		"avec_ecart":  jun2026 + 600_000,
		"ancienne":    jun2025 + 600_000,
		"sans_utc":    jun2026 + 600_000,
		"sans_duree":  jun2026 + 540_000,
		"duree_nulle": jun2026 + 480_000,
	}
	rows, err := db.Query(`SELECT match_id, ` + sqlfrag.SQLMatchEndMs("") + ` FROM match_registry`)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer func() { _ = rows.Close() }()
	got := map[string]int64{}
	for rows.Next() {
		var id string
		var ms int64
		if err := rows.Scan(&id, &ms); err != nil {
			t.Fatalf("scan: %v", err)
		}
		got[id] = ms
	}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("%s : fin du jeu = %d, attendu %d (écart %d ms)", id, got[id], w, got[id]-w)
		}
	}
}
