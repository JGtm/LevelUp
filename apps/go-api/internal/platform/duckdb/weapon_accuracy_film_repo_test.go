//go:build integration

// Package duckdb — weapon_accuracy_film_repo_test.go : la lecture de la précision par arme LUE DU FILM
// (Halo Infinite) par WeaponAccuracyRepo.
package duckdb

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"levelup/go-api/internal/games"
	"levelup/go-api/internal/migration"
	"levelup/go-api/internal/port"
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

func ecrirePassePrecision(t *testing.T, pdb *PlayerDB, match, pass, xuid string, weapon uint64, shots int, hits float64, approx int, suffisant bool) {
	t.Helper()
	ctx := context.Background()
	db, release, err := pdb.SharedReadDB().Get(ctx)
	if err != nil {
		t.Fatalf("shared reader: %v", err)
	}
	defer release()
	if _, err := db.ExecContext(ctx, `INSERT INTO match_weapon_accuracy
		(match_id, decode_pass, xuid, weapon_id, shots, hits, shots_approx, hits_approx, sufficient, doc_schema)
		VALUES (?, ?, ?, CAST(? AS UBIGINT), ?, ?, ?, 0, ?, 130)`,
		match, pass, xuid, strconv.FormatUint(weapon, 10), shots, hits, approx, suffisant); err != nil {
		t.Fatalf("insert: %v", err)
	}
}

// TestWeaponAccuracyRepo_Film_LitLaDernierePasseDesJoueursSuffisants : agrégation par arme sur deux
// matchs, touches fractionnaires arrondies, indicateur d'approximation, passe supplantée, ligne
// insuffisante et autre joueur absents.
func TestWeaponAccuracyRepo_Film_LitLaDernierePasseDesJoueursSuffisants(t *testing.T) {
	pdb := newTestPlayerDB(t)
	creerPrecisionFilm(t, pdb)
	// mf1 : une première passe (périmée) puis la bonne.
	ecrirePassePrecision(t, pdb, "mf1", "p1", pTestXUID, 42, 999, 999, 0, true)
	ecrirePassePrecision(t, pdb, "mf1", "p2", pTestXUID, 42, 60, 30.4, 0, true)
	ecrirePassePrecision(t, pdb, "mf2", "p1", pTestXUID, 42, 40, 30.2, 5, true)
	ecrirePassePrecision(t, pdb, "mf1", "p2", pTestXUID, 100, 50, 45, 0, true)
	ecrirePassePrecision(t, pdb, "mf1", "p2", waTestXUIDOther, 42, 80, 8, 0, true)
	ecrirePassePrecision(t, pdb, "mf1", "p2", pTestXUID, 7, 20, 5, 0, false) // données insuffisantes

	rows, err := NewWeaponAccuracyRepo(pdb).LoadWeaponAccuracyAggregated(context.Background(), "halo_infinite",
		port.WeaponAccuracyFilters{MatchIDs: []string{"mf1", "mf2"}, XUIDs: []string{pTestXUID}})
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	by := map[int64]port.WeaponAccuracyRow{}
	for _, r := range rows {
		by[r.WeaponID] = r
	}
	if w := by[42]; w.ShotsFired != 100 || w.ShotsLanded != 61 || !w.Approximate {
		t.Errorf("arme 42 = %+v, attendu 61/100 approximatif (30,4 + 30,2 arrondi ; part approximative sur mf2)", w)
	}
	if w := by[100]; w.ShotsFired != 50 || w.ShotsLanded != 45 || w.Approximate {
		t.Errorf("arme 100 = %+v, attendu 45/50 exact", w)
	}
	if len(rows) != 2 {
		t.Errorf("%d armes servies, attendu 2 (42 et 100 : ni l'insuffisante, ni l'autre joueur) : %+v", len(rows), rows)
	}
}

// TestWeaponAccuracyRepo_Film_SeSommeALaSourceNative : les deux sources se réunissent par (joueur, arme).
func TestWeaponAccuracyRepo_Film_SeSommeALaSourceNative(t *testing.T) {
	pdb := newTestPlayerDB(t)
	seedWeaponAccuracy(t, pdb) // natif : m1, m2 (arme 42 : 100/60 ; arme 100 : 50/45)
	creerPrecisionFilm(t, pdb)
	ecrirePassePrecision(t, pdb, "m1", "p1", pTestXUID, 100, 10, 5, 1, true)
	rows, err := NewWeaponAccuracyRepo(pdb).LoadWeaponAccuracyAggregated(context.Background(), "halo_infinite",
		port.WeaponAccuracyFilters{MatchIDs: []string{"m1", "m2"}, XUIDs: []string{pTestXUID}})
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	by := map[int64]port.WeaponAccuracyRow{}
	for _, r := range rows {
		by[r.WeaponID] = r
	}
	if w := by[100]; w.ShotsFired != 60 || w.ShotsLanded != 50 || !w.Approximate {
		t.Errorf("arme 100 = %+v, attendu 50/60 approximatif (natif 45/50 + film 5/10)", w)
	}
	if w := by[42]; w.ShotsFired != 100 || w.ShotsLanded != 60 || w.Approximate {
		t.Errorf("arme 42 (native seule) = %+v", w)
	}
}

// TestWeaponAccuracyRepo_Film_ValeurSeule : sans table native, la valeur film est servie telle quelle.
func TestWeaponAccuracyRepo_Film_ValeurSeule(t *testing.T) {
	pdb := newTestPlayerDB(t)
	creerPrecisionFilm(t, pdb)
	ctx := context.Background()
	db, release, err := pdb.SharedReadDB().Get(ctx)
	if err != nil {
		t.Fatalf("shared reader: %v", err)
	}
	if _, err := db.ExecContext(ctx, `DROP VIEW weapon_accuracy`); err != nil {
		t.Fatalf("drop: %v", err)
	}
	release()
	ecrirePassePrecision(t, pdb, "mf1", "p2", pTestXUID, 0x9D6AAED242C9679F, 60, 30.4, 0, true)
	ecrirePassePrecision(t, pdb, "mf2", "p1", pTestXUID, 0x9D6AAED242C9679F, 40, 30.2, 5, true)

	rows, err := NewWeaponAccuracyRepo(pdb).LoadWeaponAccuracyAggregated(ctx, "halo_infinite",
		port.WeaponAccuracyFilters{MatchIDs: []string{"mf1", "mf2"}, XUIDs: []string{pTestXUID}})
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("%d lignes, attendu 1 : %+v", len(rows), rows)
	}
	r := rows[0]
	if uint64(r.WeaponID) != 0x9D6AAED242C9679F || r.ShotsFired != 100 || r.ShotsLanded != 61 || !r.Approximate {
		t.Errorf("ligne film = %+v, attendu 61/100 approximatif (30,4 + 30,2 arrondi)", r)
	}
}

// TestWeaponAccuracyRepo_Film_LesToucheNeDepassentJamaisLesTirs : le quotient reste <= 1.
func TestWeaponAccuracyRepo_Film_LesTouchesNeDepassentJamaisLesTirs(t *testing.T) {
	pdb := newTestPlayerDB(t)
	creerPrecisionFilm(t, pdb)
	ecrirePassePrecision(t, pdb, "mf1", "p1", pTestXUID, 50, 10, 12.5, 0, true)
	rows, err := NewWeaponAccuracyRepo(pdb).LoadWeaponAccuracyAggregated(context.Background(), "halo_infinite",
		port.WeaponAccuracyFilters{MatchIDs: []string{"mf1"}, XUIDs: []string{pTestXUID}})
	if err != nil || len(rows) != 1 {
		t.Fatalf("load: %v (%d lignes)", err, len(rows))
	}
	if rows[0].ShotsLanded > rows[0].ShotsFired {
		t.Errorf("touches %d > tirs %d", rows[0].ShotsLanded, rows[0].ShotsFired)
	}
}

// TestWeaponAccuracyRepo_Film_PlafondParLigneEtMarque : l'excédent de touches d'un match ne compense pas
// les ratés d'un autre, et la ligne plafonnée marque l'agrégat approximatif.
func TestWeaponAccuracyRepo_Film_PlafondParLigneEtMarque(t *testing.T) {
	pdb := newTestPlayerDB(t)
	creerPrecisionFilm(t, pdb)
	ecrirePassePrecision(t, pdb, "mf1", "p1", pTestXUID, 50, 11, 12, 0, true) // roquette : 2 cibles touchées
	ecrirePassePrecision(t, pdb, "mf2", "p1", pTestXUID, 50, 10, 5, 0, true)
	rows, err := NewWeaponAccuracyRepo(pdb).LoadWeaponAccuracyAggregated(context.Background(), "halo_infinite",
		port.WeaponAccuracyFilters{MatchIDs: []string{"mf1", "mf2"}, XUIDs: []string{pTestXUID}})
	if err != nil || len(rows) != 1 {
		t.Fatalf("load: %v (%d lignes)", err, len(rows))
	}
	if r := rows[0]; r.ShotsFired != 21 || r.ShotsLanded != 16 || !r.Approximate {
		t.Errorf("ligne = %+v, attendu 16/21 approximatif (11 plafonné + 5, et non 17)", r)
	}
}

// TestWeaponAccuracyRepo_AucuneSource : ni table native ni vue film -> capability absente.
func TestWeaponAccuracyRepo_AucuneSource(t *testing.T) {
	pdb := newTestPlayerDB(t)
	ctx := context.Background()
	db, release, err := pdb.SharedReadDB().Get(ctx)
	if err != nil {
		t.Fatalf("shared reader: %v", err)
	}
	if _, err := db.ExecContext(ctx, `DROP VIEW weapon_accuracy`); err != nil {
		t.Fatalf("drop: %v", err)
	}
	release()
	_, err = NewWeaponAccuracyRepo(pdb).LoadWeaponAccuracyAggregated(ctx, "halo_infinite",
		port.WeaponAccuracyFilters{MatchIDs: []string{"m1"}, Gamertag: pTestGamertag})
	if !errors.Is(err, games.ErrCapabilityNotSupported) {
		t.Errorf("err = %v, attendu ErrCapabilityNotSupported", err)
	}
}
