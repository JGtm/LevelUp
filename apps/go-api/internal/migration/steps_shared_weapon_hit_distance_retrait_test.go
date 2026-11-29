//go:build cgo

package migration

// steps_shared_weapon_hit_distance_retrait_test.go — le retrait de `match_weapon_hit_distance` : une base qui
// porte la table vide la perd avec sa vue, sa séquence et son index ; une table qui porte des lignes est gardée ;
// le step se rejoue sans erreur. La base neuve, migrée par la chaîne complète d'Halo Infinite, est vérifiée dans
// games/halo_infinite/migrations (shared_drop_match_weapon_hit_distance_test.go).

import (
	"database/sql"
	"testing"

	_ "github.com/duckdb/duckdb-go/v2"
)

// baseAvecDistancesDeTouche : une base qui porte la table, sa vue et sa séquence, comme celles qui ont joué
// `shared_match_weapon_hit_distance_v1` avant le retrait.
func baseAvecDistancesDeTouche(t *testing.T) *sql.DB {
	t.Helper()
	db := openTmpDB(t)
	if err := execScript(db, ddlMatchWeaponHitDistance); err != nil {
		t.Fatalf("table: %v", err)
	}
	if err := execScript(db, ddlMatchWeaponHitDistanceLatest); err != nil {
		t.Fatalf("vue: %v", err)
	}
	return db
}

// objetsDesDistancesDeTouche rend ce que le schéma porte encore de l'ensemble : table, vue, séquence, index.
func objetsDesDistancesDeTouche(t *testing.T, db *sql.DB) (tables, vues, sequences, index int) {
	t.Helper()
	compter := func(requete string) int {
		var n int
		if err := db.QueryRow(requete).Scan(&n); err != nil {
			t.Fatalf("%s: %v", requete, err)
		}
		return n
	}
	return compter(`SELECT COUNT(*) FROM duckdb_tables() WHERE table_name = 'match_weapon_hit_distance'`),
		compter(`SELECT COUNT(*) FROM duckdb_views() WHERE view_name = 'match_weapon_hit_distance_latest'`),
		compter(`SELECT COUNT(*) FROM duckdb_sequences() WHERE sequence_name = 'match_weapon_hit_distance_id_seq'`),
		compter(`SELECT COUNT(*) FROM duckdb_indexes() WHERE index_name = 'idx_match_weapon_hit_distance_match'`)
}

func TestRetraitDistancesDeTouche_TableVideRetireeAvecSesObjets(t *testing.T) {
	db := baseAvecDistancesDeTouche(t)
	if tb, v, s, i := objetsDesDistancesDeTouche(t, db); tb != 1 || v != 1 || s != 1 || i != 1 {
		t.Fatalf("départ : table=%d vue=%d séquence=%d index=%d, attendu 1 partout", tb, v, s, i)
	}
	if err := applyDropMatchWeaponHitDistance(db); err != nil {
		t.Fatalf("retrait: %v", err)
	}
	if tb, v, s, i := objetsDesDistancesDeTouche(t, db); tb != 0 || v != 0 || s != 0 || i != 0 {
		t.Fatalf("après retrait : table=%d vue=%d séquence=%d index=%d, attendu 0 partout", tb, v, s, i)
	}
	// Idempotence : un second passage sur une base qui ne porte plus rien ne rend pas d'erreur.
	if err := applyDropMatchWeaponHitDistance(db); err != nil {
		t.Fatalf("retrait (2e passage): %v", err)
	}
}

func TestRetraitDistancesDeTouche_TableNonVideConservee(t *testing.T) {
	db := baseAvecDistancesDeTouche(t)
	if _, err := db.Exec(`INSERT INTO match_weapon_hit_distance (match_id, decode_pass, decoder_rev, xuid, weapon_id,
		dist_bucket_json, dist_n) VALUES ('m1', 'p1', 'r1', 'x1', CAST('1000' AS UBIGINT), '[1]', 1)`); err != nil {
		t.Fatalf("insert: %v", err)
	}
	if err := applyDropMatchWeaponHitDistance(db); err != nil {
		t.Fatalf("retrait: %v", err)
	}
	if tb, v, s, _ := objetsDesDistancesDeTouche(t, db); tb != 1 || v != 1 || s != 1 {
		t.Fatalf("table=%d vue=%d séquence=%d, attendu 1 partout : une table non vide ne se supprime pas", tb, v, s)
	}
	if got := countRows(t, db, "match_weapon_hit_distance"); got != 1 {
		t.Fatalf("%d ligne(s), attendu 1 : rien n'est effacé", got)
	}
}

func TestRetraitDistancesDeTouche_SequenceSeuleRetiree(t *testing.T) {
	// Séquence seule restée sans sa table : le step la retire aussi.
	db := openTmpDB(t)
	mustExec(t, db, `CREATE SEQUENCE match_weapon_hit_distance_id_seq START 1`)
	if err := applyDropMatchWeaponHitDistance(db); err != nil {
		t.Fatalf("retrait: %v", err)
	}
	if _, _, s, _ := objetsDesDistancesDeTouche(t, db); s != 0 {
		t.Fatalf("séquence = %d, attendu 0", s)
	}
}
