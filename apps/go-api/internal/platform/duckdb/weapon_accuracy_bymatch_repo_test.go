//go:build integration

// Package duckdb — weapon_accuracy_bymatch_repo_test.go : lectures par match et compteur du jeu de WeaponAccuracyRepo.
package duckdb

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
)

const (
	bmBanditA = uint64(0x2fb21c8742c9679f)
	bmBanditB = uint64(0x6acdc44d42c9679f)
	bmBR75    = uint64(0x2b1824d542c9679f)
	bmInconnu = uint64(0x1234567890ABCDEF) // absente du registre
)

// ecrirePasseAvecZones insère une ligne de la vue du film avec ses zones (nil = inconnues, huit NULL).
func ecrirePasseAvecZones(t *testing.T, pdb *PlayerDB, match, pass, xuid string, weapon uint64, shots int, hits float64, z *domain.WeaponZoneHits, suffisant bool) {
	t.Helper()
	ctx := context.Background()
	db, release, err := pdb.SharedReadDB().Get(ctx)
	if err != nil {
		t.Fatalf("shared reader: %v", err)
	}
	defer release()
	var zv [8]any
	if z != nil {
		zv = [8]any{z.Head, z.Chest, z.Pelvis, z.LeftArm, z.RightArm, z.LeftLeg, z.RightLeg, z.Unknown}
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO match_weapon_accuracy
		(match_id, decode_pass, xuid, weapon_id, shots, hits, shots_approx, hits_approx, sufficient, doc_schema,
		 zone_head, zone_chest, zone_pelvis, zone_left_arm, zone_right_arm, zone_left_leg, zone_right_leg, zone_unknown)
		VALUES (?, ?, ?, CAST(? AS UBIGINT), ?, ?, 0, 0, ?, 156, ?, ?, ?, ?, ?, ?, ?, ?)`,
		match, pass, xuid, strconv.FormatUint(weapon, 10), shots, hits, suffisant,
		zv[0], zv[1], zv[2], zv[3], zv[4], zv[5], zv[6], zv[7]); err != nil {
		t.Fatalf("insert: %v", err)
	}
}

// bmRepoFilm prépare un dépôt sur une base film avec registre : Bandit (deux identifiants) et BR75.
func bmRepoFilm(t *testing.T) (*WeaponAccuracyRepo, *PlayerDB) {
	t.Helper()
	pdb := newTestPlayerDB(t)
	pdb.Metadata = resolverTestMeta(t, true)
	putCuratedWeaponNames(t, pdb.Metadata, "halo_infinite", "hinf_bandit", frEn("Bandit EVO", "Bandit EVO"))
	creerPrecisionFilm(t, pdb)
	return NewWeaponAccuracyRepo(pdb), pdb
}

// TestWeaponAccuracyRepo_ByMatch_ReunitLesIdentifiantsEtSommeLesZones : une ligne par (match, joueur, arme) ;
// les deux identifiants du Bandit se somment, zones comprises ; une arme sans clé de registre est servie sous
// son identifiant en 0x ; les zones inconnues restent nil.
func TestWeaponAccuracyRepo_ByMatch_ReunitLesIdentifiantsEtSommeLesZones(t *testing.T) {
	repo, pdb := bmRepoFilm(t)
	ecrirePasseAvecZones(t, pdb, "mf1", "p0", pTestXUID, bmBR75, 999, 999, &domain.WeaponZoneHits{Head: 9, Chest: 990}, true) // passe périmée
	ecrirePasseAvecZones(t, pdb, "mf1", "p1", pTestXUID, bmBanditA, 10, 5.25, &domain.WeaponZoneHits{Head: 2, Chest: 3, Unknown: 0.25}, true)
	ecrirePasseAvecZones(t, pdb, "mf1", "p1", pTestXUID, bmBanditB, 30, 15, &domain.WeaponZoneHits{Head: 3, LeftArm: 12}, true)
	ecrirePasseAvecZones(t, pdb, "mf1", "p1", pTestXUID, bmInconnu, 20, 10, nil, true)
	ecrirePasseAvecZones(t, pdb, "mf2", "p1", pTestXUID, bmInconnu, 12, 6, nil, false) // lecture insuffisante
	ecrirePasseAvecZones(t, pdb, "mf1", "p1", waTestXUIDOther, bmBR75, 99, 9, &domain.WeaponZoneHits{Head: 1, Chest: 8}, true)

	ctx := ctxkeys.WithLocale(context.Background(), "en")
	rows, err := repo.LoadWeaponAccuracyByMatch(ctx, "halo_infinite",
		port.WeaponAccuracyFilters{MatchIDs: []string{"mf1", "mf2"}, XUIDs: []string{pTestXUID}})
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	type k struct{ match, weapon string }
	by := map[k]port.WeaponAccuracyMatchRow{}
	for _, r := range rows {
		by[k{r.MatchID, r.WeaponID}] = r
	}
	if len(rows) != 3 {
		t.Fatalf("%d lignes, attendu 3 (Bandit et arme hors registre de mf1, arme hors registre de mf2) : %+v", len(rows), rows)
	}
	b := by[k{"mf1", "hinf_bandit"}]
	if b.Shots != 40 || b.Hits != 20.25 || !b.Sufficient || b.Label != "Bandit EVO" {
		t.Errorf("Bandit mf1 = %+v, attendu 40 tirs, 20,25 touches, suffisant, libellé résolu", b)
	}
	if b.Class != domain.FragClassShoulder || b.Role != "precision" {
		t.Errorf("classe et rôle du Bandit = %q / %q, attendu shoulder / precision (registre)", b.Class, b.Role)
	}
	if z := b.Zones; z == nil || z.Head != 5 || z.Chest != 3 || z.LeftArm != 12 || z.Unknown != 0.25 {
		t.Errorf("zones du Bandit mf1 = %+v, attendu tête 5, torse 3, bras gauche 12, sans zone 0,25", z)
	}
	br := by[k{"mf1", "0x1234567890ABCDEF"}]
	if br.Class != "" || br.Role != "" {
		t.Errorf("arme hors registre : classe et rôle vides attendus, got %q / %q", br.Class, br.Role)
	}
	if br.Shots != 20 || br.Label != "" || br.Zones != nil {
		t.Errorf("Arme hors registre mf1 = %+v, attendu 20 tirs, sans libellé (hors registre)", br)
	}
	if ins := by[k{"mf2", "0x1234567890ABCDEF"}]; ins.Sufficient || ins.Shots != 12 || ins.Zones != nil {
		t.Errorf("Arme hors registre mf2 = %+v, attendu transmise et insuffisante", ins)
	}
}

// TestWeaponAccuracyRepo_ByMatch_LigneNativeSansZones : une ligne native (Halo 5) est suffisante, sans zones ni
// approximation.
func TestWeaponAccuracyRepo_ByMatch_LigneNativeSansZones(t *testing.T) {
	pdb := newTestPlayerDB(t)
	seedWeaponAccuracy(t, pdb)
	rows, err := NewWeaponAccuracyRepo(pdb).LoadWeaponAccuracyByMatch(context.Background(), "halo_5",
		port.WeaponAccuracyFilters{MatchIDs: []string{"m1"}, Gamertag: pTestGamertag})
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("%d lignes, attendu 2 (armes 42 et 100 de m1) : %+v", len(rows), rows)
	}
	for _, r := range rows {
		if !r.Sufficient || r.Approx || r.Zones != nil || r.XUID != pTestXUID || r.MatchID != "m1" {
			t.Errorf("ligne native = %+v, attendu sans zones, suffisante, exacte", r)
		}
	}
}

// TestWeaponAccuracyRepo_ByMatch_AucuneSource : ni table native ni vue film -> capability absente.
func TestWeaponAccuracyRepo_ByMatch_AucuneSource(t *testing.T) {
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
	repo := NewWeaponAccuracyRepo(pdb)
	_, err = repo.LoadWeaponAccuracyByMatch(ctx, "halo_infinite",
		port.WeaponAccuracyFilters{MatchIDs: []string{"m1"}, XUIDs: []string{pTestXUID}})
	if !errors.Is(err, games.ErrCapabilityNotSupported) {
		t.Errorf("ByMatch : err = %v, attendu ErrCapabilityNotSupported", err)
	}
	_, err = repo.LoadWeaponAccuracyByMatch(ctx, "halo_infinite", port.WeaponAccuracyFilters{Gamertag: pTestGamertag})
	if !errors.Is(err, port.ErrWeaponAccuracyFiltersTooBroad) {
		t.Errorf("filtre sans match : err = %v, attendu ErrWeaponAccuracyFiltersTooBroad", err)
	}
}

// TestWeaponAccuracyRepo_ShotCounters : le compteur du jeu par (match, joueur) ; une valeur absente reste nil.
func TestWeaponAccuracyRepo_ShotCounters(t *testing.T) {
	pdb := newTestPlayerDB(t)
	ctx := context.Background()
	for _, r := range []struct {
		match, xuid string
		fired, hit  any
	}{
		{"mc1", pTestXUID, 100, 40}, {"mc2", pTestXUID, nil, nil}, {"mc1", waTestXUIDOther, 50, 5},
	} {
		if _, err := pdb.Player.Exec(ctx, `INSERT INTO shared.match_participants (match_id, xuid, shots_fired, shots_hit) VALUES (?,?,?,?)`,
			r.match, r.xuid, r.fired, r.hit); err != nil {
			t.Fatalf("insert: %v", err)
		}
	}
	got, err := NewWeaponAccuracyRepo(pdb).LoadMatchShotCounters(ctx, "halo_infinite",
		port.WeaponAccuracyFilters{MatchIDs: []string{"mc1", "mc2"}, XUIDs: []string{pTestXUID}})
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("%d compteurs, attendu 2 : %+v", len(got), got)
	}
	for _, c := range got {
		switch c.MatchID {
		case "mc1":
			if c.ShotsFired == nil || *c.ShotsFired != 100 || c.ShotsHit == nil || *c.ShotsHit != 40 {
				t.Errorf("mc1 = %+v, attendu 100/40", c)
			}
		case "mc2":
			if c.ShotsFired != nil || c.ShotsHit != nil {
				t.Errorf("mc2 = %+v, attendu compteur absent (nil)", c)
			}
		}
	}
}
