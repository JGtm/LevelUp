//go:build cgo

package migration

// steps_shared_weapon_accuracy_head_hits_test.go — la migration des têtes : une base qui porte la table de la
// précision par arme gagne `head_hits` et `projection_rev` (anciennes lignes à NULL), la vue `_latest` les
// expose, et le step se rejoue sans erreur.

import (
	"database/sql"
	"testing"
)

// baseAvecPrecisionParArme : une base au schéma de `shared_match_weapon_accuracy_v1`, avec une ligne ancienne.
func baseAvecPrecisionParArme(t *testing.T) *sql.DB {
	t.Helper()
	db := openTmpDB(t)
	if err := applyMatchWeaponAccuracy(db); err != nil {
		t.Fatalf("table de départ: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO match_weapon_accuracy (match_id, decode_pass, xuid, weapon_id, shots, hits,
		shots_approx, hits_approx, sufficient, doc_schema)
		VALUES ('m1', 'p1', '111', CAST('42' AS UBIGINT), 10, 4, 0, 0, TRUE, 130)`); err != nil {
		t.Fatalf("ligne ancienne: %v", err)
	}
	return db
}

func TestTetesDeLaPrecision_ColonnesAjouteesVueEtAnciennesLignesANull(t *testing.T) {
	db := baseAvecPrecisionParArme(t)
	if err := applyMatchWeaponAccuracyHeadHits(db); err != nil {
		t.Fatalf("migration: %v", err)
	}
	var tetes sql.NullInt64
	var revision sql.NullString
	if err := db.QueryRow(`SELECT head_hits, projection_rev FROM match_weapon_accuracy_latest WHERE match_id = 'm1'`).
		Scan(&tetes, &revision); err != nil {
		t.Fatalf("la vue doit exposer head_hits et projection_rev: %v", err)
	}
	if tetes.Valid || revision.Valid {
		t.Errorf("une ancienne ligne doit rester à NULL (têtes inconnues) : head_hits=%v projection_rev=%v", tetes, revision)
	}
	if _, err := db.Exec(`INSERT INTO match_weapon_accuracy (match_id, decode_pass, xuid, weapon_id, shots, hits,
		shots_approx, hits_approx, sufficient, doc_schema, head_hits, projection_rev)
		VALUES ('m2', 'p2', '111', CAST('42' AS UBIGINT), 10, 4, 0, 0, TRUE, 130, 3, 'rev-x')`); err != nil {
		t.Fatalf("INSERT avec les colonnes neuves: %v", err)
	}
	if err := db.QueryRow(`SELECT head_hits, projection_rev FROM match_weapon_accuracy_latest WHERE match_id = 'm2'`).
		Scan(&tetes, &revision); err != nil || tetes.Int64 != 3 || revision.String != "rev-x" {
		t.Errorf("lecture par la vue : head_hits=%v projection_rev=%v err=%v", tetes, revision, err)
	}
}

func TestTetesDeLaPrecision_Idempotente(t *testing.T) {
	db := baseAvecPrecisionParArme(t)
	for i := range 2 {
		if err := applyMatchWeaponAccuracyHeadHits(db); err != nil {
			t.Fatalf("passage %d: %v", i+1, err)
		}
	}
}

func TestTetesDeLaPrecision_BaseSansLaTableNeFaitRien(t *testing.T) {
	db := openTmpDB(t)
	if err := applyMatchWeaponAccuracyHeadHits(db); err != nil {
		t.Fatalf("base sans la table: %v", err)
	}
}
