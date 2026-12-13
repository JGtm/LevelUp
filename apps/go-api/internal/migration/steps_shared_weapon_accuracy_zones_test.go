//go:build cgo

package migration

// steps_shared_weapon_accuracy_zones_test.go — la migration des zones : huit colonnes DOUBLE ajoutées, vue
// `_latest` recréée (elle les expose), anciennes lignes à NULL, seconde application sans effet.

import (
	"database/sql"
	"testing"
)

func baseAvecTetesDeLaPrecision(t *testing.T) *sql.DB {
	t.Helper()
	db := baseAvecPrecisionParArme(t)
	if err := applyMatchWeaponAccuracyHeadHits(db); err != nil {
		t.Fatalf("migration des têtes: %v", err)
	}
	return db
}

func TestZonesDeLaPrecision_ColonnesVueEtAnciennesLignesANull(t *testing.T) {
	db := baseAvecTetesDeLaPrecision(t)
	if err := applyMatchWeaponAccuracyZones(db); err != nil {
		t.Fatalf("migration: %v", err)
	}
	for _, col := range weaponAccuracyZoneColumns {
		var typ string
		if err := db.QueryRow(`SELECT data_type FROM information_schema.columns
			WHERE table_name = 'match_weapon_accuracy' AND column_name = ?`, col).Scan(&typ); err != nil || typ != "DOUBLE" {
			t.Errorf("colonne %s : type %q err %v, attendu DOUBLE", col, typ, err)
		}
		var v sql.NullFloat64
		if err := db.QueryRow(`SELECT ` + col + ` FROM match_weapon_accuracy_latest WHERE match_id = 'm1'`).Scan(&v); err != nil {
			t.Fatalf("la vue doit exposer %s: %v", col, err)
		}
		if v.Valid {
			t.Errorf("ancienne ligne : %s = %v, attendu NULL (zones inconnues)", col, v.Float64)
		}
	}
	if len(weaponAccuracyZoneColumns) != 8 {
		t.Fatalf("%d colonnes de zone, attendu 8", len(weaponAccuracyZoneColumns))
	}
	if _, err := db.Exec(`INSERT INTO match_weapon_accuracy (match_id, decode_pass, xuid, weapon_id, shots, hits,
		shots_approx, hits_approx, sufficient, doc_schema, zone_head, zone_unknown)
		VALUES ('m2', 'p2', '111', CAST('42' AS UBIGINT), 10, 4, 0, 0, TRUE, 156, 3.5, 0.5)`); err != nil {
		t.Fatalf("INSERT avec les colonnes neuves: %v", err)
	}
	var tete, inconnue sql.NullFloat64
	if err := db.QueryRow(`SELECT zone_head, zone_unknown FROM match_weapon_accuracy_latest WHERE match_id = 'm2'`).
		Scan(&tete, &inconnue); err != nil || tete.Float64 != 3.5 || inconnue.Float64 != 0.5 {
		t.Errorf("lecture par la vue : %v %v err=%v", tete, inconnue, err)
	}
}

func TestZonesDeLaPrecision_Idempotente(t *testing.T) {
	db := baseAvecTetesDeLaPrecision(t)
	for i := range 2 {
		if err := applyMatchWeaponAccuracyZones(db); err != nil {
			t.Fatalf("passage %d: %v", i+1, err)
		}
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM match_weapon_accuracy_latest`).Scan(&n); err != nil || n != 1 {
		t.Errorf("lignes de la vue : %d err %v, attendu 1", n, err)
	}
}

func TestZonesDeLaPrecision_BaseSansLaTableNeFaitRien(t *testing.T) {
	db := openTmpDB(t)
	if err := applyMatchWeaponAccuracyZones(db); err != nil {
		t.Fatalf("base sans la table: %v", err)
	}
}
