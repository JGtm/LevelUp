//go:build cgo

// shared_drop_match_weapon_hit_distance_test.go — LE RETRAIT DE `match_weapon_hit_distance` SUR LA CHAÎNE
// COMPLÈTE : une base neuve n'en porte plus, et une base existante qui la porte vide la perd au démarrage suivant.
package migrations

import (
	"database/sql"
	"testing"

	"levelup/go-api/internal/migration"
)

const stepRetraitDistancesDeTouche = "shared_drop_match_weapon_hit_distance_v1"

// objetsRestants rend le nombre d'objets du schéma qui portent encore le nom de la table, de sa vue ou de sa séquence.
func objetsRestants(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT
		(SELECT COUNT(*) FROM duckdb_tables() WHERE table_name = 'match_weapon_hit_distance') +
		(SELECT COUNT(*) FROM duckdb_views() WHERE view_name = 'match_weapon_hit_distance_latest') +
		(SELECT COUNT(*) FROM duckdb_sequences() WHERE sequence_name = 'match_weapon_hit_distance_id_seq')`).Scan(&n); err != nil {
		t.Fatalf("objets restants: %v", err)
	}
	return n
}

func stepRange(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE name = ?`, stepRetraitDistancesDeTouche).Scan(&n); err != nil {
		t.Fatalf("journal: %v", err)
	}
	return n
}

func TestRetraitDistancesDeTouche_BaseNeuveSansLaTable(t *testing.T) {
	db := ouvrirSchemaPartageReel(t)
	if n := objetsRestants(t, db); n != 0 {
		t.Fatalf("base neuve : %d objet(s) de match_weapon_hit_distance, attendu 0", n)
	}
	if stepRange(t, db) != 1 {
		t.Fatal("le step de retrait n'est pas au journal des migrations")
	}
}

// Une base d'avant le retrait porte la table vide, sa vue et sa séquence, et son journal ne connaît pas le step :
// la chaîne le joue au démarrage suivant et ne laisse rien.
func TestRetraitDistancesDeTouche_BaseExistanteDEntreeDeJeu(t *testing.T) {
	db := ouvrirSchemaPartageReel(t)
	for _, q := range []string{
		`CREATE SEQUENCE match_weapon_hit_distance_id_seq START 1`,
		`CREATE TABLE match_weapon_hit_distance (id BIGINT PRIMARY KEY DEFAULT nextval('match_weapon_hit_distance_id_seq'),
			match_id VARCHAR NOT NULL, decode_pass VARCHAR NOT NULL, written_at TIMESTAMP NOT NULL DEFAULT CAST(now() AT TIME ZONE 'UTC' AS TIMESTAMP))`,
		`CREATE INDEX idx_match_weapon_hit_distance_match ON match_weapon_hit_distance(match_id, written_at)`,
		`CREATE VIEW match_weapon_hit_distance_latest AS SELECT * FROM match_weapon_hit_distance`,
		`DELETE FROM schema_migrations WHERE name = '` + stepRetraitDistancesDeTouche + `'`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	if objetsRestants(t, db) != 3 || stepRange(t, db) != 0 {
		t.Fatal("départ mal posé : la table, sa vue et sa séquence doivent exister, le step ne doit pas être au journal")
	}
	if err := migration.RunForDB(db, migration.TargetShared); err != nil {
		t.Fatalf("RunForDB: %v", err)
	}
	if n := objetsRestants(t, db); n != 0 {
		t.Fatalf("après le démarrage : %d objet(s) restent, attendu 0", n)
	}
	if stepRange(t, db) != 1 {
		t.Fatal("le step de retrait n'est pas rangé au journal")
	}
}
