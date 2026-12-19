//go:build integration

// Package duckdb — weapon_accuracy_repo_test.go : tests WeaponAccuracyRepo.
//
// Lancer avec : go test -tags=integration ./internal/platform/duckdb/ -v
package duckdb

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/port"
)

const waTestXUIDOther = "xuid_player_002"

// seedWeaponAccuracy insère des rows de précision pour deux joueurs / deux matchs.
// Joueur 1 (pTestXUID) : weapon 42 → 60 tirés / 30 touchés sur m1, +40/30 sur m2
//
//	(agrégé : 100/60 = 0.60) ; weapon 100 → 50/45 sur m1 (0.90).
//
// Joueur 2 : weapon 42 → 80/8 sur m1 (0.10) — ne doit PAS remonter pour le J1.
func seedWeaponAccuracy(t *testing.T, pdb *PlayerDB) {
	t.Helper()
	ctx := context.Background()
	ins := `INSERT INTO shared.weapon_accuracy (match_id, xuid, weapon_id, shots_fired, shots_landed, drops) VALUES (?,?,?,?,?,?)`

	execOnSharedDBs(t, pdb, ctx, ins, "m1", pTestXUID, uint64(42), 60, 30, 1)
	execOnSharedDBs(t, pdb, ctx, ins, "m2", pTestXUID, uint64(42), 40, 30, 1)
	execOnSharedDBs(t, pdb, ctx, ins, "m1", pTestXUID, uint64(100), 50, 45, 1)
	execOnSharedDBs(t, pdb, ctx, ins, "m1", waTestXUIDOther, uint64(42), 80, 8, 1)

	execOnSharedDBs(t, pdb, ctx,
		`INSERT INTO shared.xuid_aliases (xuid, gamertag) VALUES (?, ?)`,
		waTestXUIDOther, "OtherPlayer")
	// Noms de l'arme 100 en français et en anglais ; la 42 porte les siens depuis seedMetaDBSchema.
	if _, err := pdb.Metadata.Exec(ctx, `INSERT INTO weapon_labels (weapon_id) VALUES (?)`, uint64(100)); err != nil {
		t.Fatalf("seed weapon_label 100: %v", err)
	}
	putWeaponLabelNames(t, pdb.Metadata, 100, frEn("Pistolet", "Magnum"))
	if _, err := pdb.Metadata.Exec(ctx, `DELETE FROM weapon_label_names WHERE weapon_id = ?`, uint64(42)); err != nil {
		t.Fatalf("reset weapon_label 42: %v", err)
	}
	putWeaponLabelNames(t, pdb.Metadata, 42, frEn("BR75", "BR75"))
}

func TestWeaponAccuracyRepo_ByMatch_RejectsBroadFilters(t *testing.T) {
	pdb := newTestPlayerDB(t)
	repo := NewWeaponAccuracyRepo(pdb)
	_, err := repo.LoadWeaponAccuracyByMatch(context.Background(), "halo_5",
		port.WeaponAccuracyFilters{Gamertag: pTestGamertag})
	if !errors.Is(err, port.ErrWeaponAccuracyFiltersTooBroad) {
		t.Errorf("MatchIDs vide → err = %v, want ErrWeaponAccuracyFiltersTooBroad", err)
	}
}
