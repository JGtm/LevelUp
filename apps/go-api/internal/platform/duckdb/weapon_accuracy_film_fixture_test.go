//go:build integration

// Package duckdb — weapon_accuracy_film_fixture_test.go : la table et la vue de la précision par arme
// LUE DU FILM (Halo Infinite), créées pour les tests de WeaponAccuracyRepo.
package duckdb

import (
	"context"
	"testing"

	"levelup/go-api/internal/migration"
)

// creerPrecisionFilm crée la table et la vue réelles de la précision lue du film (DDL de la migration)
// sur la connexion qui sert la lecture.
func creerPrecisionFilm(t *testing.T, pdb *PlayerDB) {
	t.Helper()
	ctx := context.Background()
	for _, ddl := range []string{
		migration.MatchWeaponAccuracyTableSQL("match_weapon_accuracy"),
		// Colonnes de la migration shared_match_weapon_accuracy_head_hits_v1, avant la vue (SELECT * figé).
		`ALTER TABLE match_weapon_accuracy ADD COLUMN head_hits INTEGER`,
		`ALTER TABLE match_weapon_accuracy ADD COLUMN projection_rev VARCHAR`,
		// Colonnes de la migration shared_match_weapon_accuracy_zones_v1.
		`ALTER TABLE match_weapon_accuracy ADD COLUMN zone_head DOUBLE`,
		`ALTER TABLE match_weapon_accuracy ADD COLUMN zone_chest DOUBLE`,
		`ALTER TABLE match_weapon_accuracy ADD COLUMN zone_pelvis DOUBLE`,
		`ALTER TABLE match_weapon_accuracy ADD COLUMN zone_left_arm DOUBLE`,
		`ALTER TABLE match_weapon_accuracy ADD COLUMN zone_right_arm DOUBLE`,
		`ALTER TABLE match_weapon_accuracy ADD COLUMN zone_left_leg DOUBLE`,
		`ALTER TABLE match_weapon_accuracy ADD COLUMN zone_right_leg DOUBLE`,
		`ALTER TABLE match_weapon_accuracy ADD COLUMN zone_unknown DOUBLE`,
		migration.MatchWeaponAccuracyLatestViewSQL("match_weapon_accuracy"),
	} {
		db, release, err := pdb.SharedReadDB().Get(ctx)
		if err != nil {
			t.Fatalf("shared reader: %v", err)
		}
		if err := migration.ExecScript(db, ddl); err != nil {
			release()
			t.Fatalf("ddl: %v", err)
		}
		release()
	}
}
