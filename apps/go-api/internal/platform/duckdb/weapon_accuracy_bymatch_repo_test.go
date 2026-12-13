//go:build integration

// Package duckdb — weapon_accuracy_bymatch_repo_test.go : lectures par match, totaux de têtes et compteur du
// jeu de WeaponAccuracyRepo.
package duckdb

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
)

const (
	bmBanditA = uint64(0x2fb21c8742c9679f)
	bmBanditB = uint64(0x6acdc44d42c9679f)
	bmBR75    = uint64(0x2b1824d542c9679f)
	bmInconnu = uint64(0x1234567890ABCDEF) // absente du registre
)

// ecrirePasseAvecTetes insère une ligne de la vue du film avec ses têtes (nil = inconnues).
func ecrirePasseAvecTetes(t *testing.T, pdb *PlayerDB, match, pass, xuid string, weapon uint64, shots int, hits float64, head *int, suffisant bool) {
	t.Helper()
	ctx := context.Background()
	db, release, err := pdb.SharedReadDB().Get(ctx)
	if err != nil {
		t.Fatalf("shared reader: %v", err)
	}
	defer release()
	if _, err := db.ExecContext(ctx, `INSERT INTO match_weapon_accuracy
		(match_id, decode_pass, xuid, weapon_id, shots, hits, shots_approx, hits_approx, sufficient, doc_schema, head_hits)
		VALUES (?, ?, ?, CAST(? AS UBIGINT), ?, ?, 0, 0, ?, 130, ?)`,
		match, pass, xuid, strconv.FormatUint(weapon, 10), shots, hits, suffisant, head); err != nil {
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

// TestWeaponAccuracyRepo_ByMatch_ReunitLesIdentifiantsEtGardeLesTetes : une ligne par (match, joueur, arme) ;
// les deux identifiants du Bandit se somment, têtes comprises ; une arme sans clé de registre est servie sous
// son identifiant en 0x ; les têtes inconnues restent nil.
func TestWeaponAccuracyRepo_ByMatch_ReunitLesIdentifiantsEtGardeLesTetes(t *testing.T) {
	repo, pdb := bmRepoFilm(t)
	ecrirePasseAvecTetes(t, pdb, "mf1", "p0", pTestXUID, bmBR75, 999, 999, intPtr(9), true) // passe périmée
	ecrirePasseAvecTetes(t, pdb, "mf1", "p1", pTestXUID, bmBanditA, 10, 5.25, intPtr(2), true)
	ecrirePasseAvecTetes(t, pdb, "mf1", "p1", pTestXUID, bmBanditB, 30, 15, intPtr(3), true)
	ecrirePasseAvecTetes(t, pdb, "mf1", "p1", pTestXUID, bmInconnu, 20, 10, nil, true)
	ecrirePasseAvecTetes(t, pdb, "mf2", "p1", pTestXUID, bmInconnu, 12, 6, nil, false) // lecture insuffisante
	ecrirePasseAvecTetes(t, pdb, "mf1", "p1", waTestXUIDOther, bmBR75, 99, 9, intPtr(1), true)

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
	if b.Shots != 40 || b.Hits != 20.25 || b.HeadHits == nil || *b.HeadHits != 5 || !b.Sufficient || b.Label != "Bandit EVO" {
		t.Errorf("Bandit mf1 = %+v, attendu 40 tirs, 20,25 touches, 5 têtes, suffisant, libellé résolu", b)
	}
	br := by[k{"mf1", "0x1234567890ABCDEF"}]
	if br.Shots != 20 || br.HeadHits != nil || br.Label != "" {
		t.Errorf("Arme hors registre mf1 = %+v, attendu 20 tirs, têtes inconnues (nil), sans libellé (hors registre)", br)
	}
	if ins := by[k{"mf2", "0x1234567890ABCDEF"}]; ins.Sufficient || ins.Shots != 12 {
		t.Errorf("Arme hors registre mf2 = %+v, attendu transmise et insuffisante", ins)
	}
}

// TestWeaponAccuracyRepo_ByMatch_LigneNativeSansTetes : une ligne native (Halo 5) est suffisante, sans têtes ni
// approximation.
func TestWeaponAccuracyRepo_ByMatch_LigneNativeSansTetes(t *testing.T) {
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
		if r.HeadHits != nil || !r.Sufficient || r.Approx || r.XUID != pTestXUID || r.MatchID != "m1" {
			t.Errorf("ligne native = %+v, attendu sans têtes, suffisante, exacte", r)
		}
	}
}

// TestWeaponAccuracyRepo_ByMatch_AucuneSource : ni table native ni vue film -> capability absente, y compris
// pour les totaux de têtes.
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
	if _, err = repo.LoadWeaponHeadTotals(ctx, "halo_infinite"); !errors.Is(err, games.ErrCapabilityNotSupported) {
		t.Errorf("HeadTotals : err = %v, attendu ErrCapabilityNotSupported", err)
	}
	_, err = repo.LoadWeaponAccuracyByMatch(ctx, "halo_infinite", port.WeaponAccuracyFilters{Gamertag: pTestGamertag})
	if !errors.Is(err, port.ErrWeaponAccuracyFiltersTooBroad) {
		t.Errorf("filtre sans match : err = %v, attendu ErrWeaponAccuracyFiltersTooBroad", err)
	}
}

// TestWeaponAccuracyRepo_HeadTotals : totaux par arme sur toute la base ; seules les lignes suffisantes aux
// têtes connues comptent, touches plafonnées aux tirs, identifiants du Bandit réunis par clé.
func TestWeaponAccuracyRepo_HeadTotals(t *testing.T) {
	repo, pdb := bmRepoFilm(t)
	ecrirePasseAvecTetes(t, pdb, "mf1", "p1", pTestXUID, bmBanditA, 10, 5, intPtr(2), true)
	ecrirePasseAvecTetes(t, pdb, "mf2", "p1", waTestXUIDOther, bmBanditB, 10, 12, intPtr(3), true) // plafonnée à 10
	ecrirePasseAvecTetes(t, pdb, "mf1", "p1", pTestXUID, bmInconnu, 20, 10, nil, true)             // têtes inconnues : écartée
	ecrirePasseAvecTetes(t, pdb, "mf3", "p1", pTestXUID, bmInconnu, 20, 10, intPtr(4), false)      // insuffisante : écartée
	ecrirePasseAvecTetes(t, pdb, "mf4", "p1", pTestXUID, bmInconnu, 20, 8, intPtr(1), true)

	totals, err := repo.LoadWeaponHeadTotals(context.Background(), "halo_infinite")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	by := map[string]float64{}
	heads := map[string]int64{}
	keys := map[string]string{}
	for _, tt := range totals {
		by[tt.WeaponID] += tt.Hits
		heads[tt.WeaponID] += tt.HeadHits
		keys[tt.WeaponID] = tt.Key
	}
	if by["hinf_bandit"] != 15 || heads["hinf_bandit"] != 5 || keys["hinf_bandit"] != "hinf_bandit" {
		t.Errorf("Bandit = %v touches, %d têtes, clé %q ; attendu 15, 5, hinf_bandit", by["hinf_bandit"], heads["hinf_bandit"], keys["hinf_bandit"])
	}
	if by["0x1234567890ABCDEF"] != 8 || heads["0x1234567890ABCDEF"] != 1 {
		t.Errorf("Arme hors registre = %v touches, %d têtes ; attendu 8, 1 (la seule ligne suffisante aux têtes connues)", by["0x1234567890ABCDEF"], heads["0x1234567890ABCDEF"])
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

// totauxDeTetesParCle somme les touches et têtes servies par arme.
func totauxDeTetesParCle(t *testing.T, repo *WeaponAccuracyRepo) (hits map[string]float64, heads map[string]int64) {
	t.Helper()
	totals, err := repo.LoadWeaponHeadTotals(context.Background(), "halo_infinite")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	hits, heads = map[string]float64{}, map[string]int64{}
	for _, tt := range totals {
		hits[tt.WeaponID] += tt.Hits
		heads[tt.WeaponID] += tt.HeadHits
	}
	return hits, heads
}

// TestWeaponAccuracyRepo_HeadTotals_UneLectureParInvalidation : deux requêtes de suite ne lisent la table
// qu'une fois (une ligne écrite entre les deux, sans invalidation, n'est pas vue) ; après l'invalidation que
// pose l'écriture d'une passe, la table est relue. Une base sans chemin connu ne se met jamais en cache.
func TestWeaponAccuracyRepo_HeadTotals_UneLectureParInvalidation(t *testing.T) {
	repo, pdb := bmRepoFilm(t)
	pdb.sharedDBPath = t.TempDir() + "/shared_matches_v2.duckdb" // identité de la base : sans elle, aucun cache
	InvalidateWeaponHeadTotals(context.Background())
	t.Cleanup(func() { InvalidateWeaponHeadTotals(context.Background()) })

	ecrirePasseAvecTetes(t, pdb, "mf1", "p1", pTestXUID, bmBanditA, 10, 5, intPtr(2), true)
	if hits, _ := totauxDeTetesParCle(t, repo); hits["hinf_bandit"] != 5 {
		t.Fatalf("première lecture : Bandit = %v touches, attendu 5", hits["hinf_bandit"])
	}
	ecrirePasseAvecTetes(t, pdb, "mf2", "p1", pTestXUID, bmBanditA, 10, 4, intPtr(1), true)
	if hits, heads := totauxDeTetesParCle(t, repo); hits["hinf_bandit"] != 5 || heads["hinf_bandit"] != 2 {
		t.Errorf("seconde lecture : Bandit = %v touches, %d têtes ; attendu 5 et 2 (la table ne se relit pas sans invalidation)",
			hits["hinf_bandit"], heads["hinf_bandit"])
	}
	InvalidateWeaponHeadTotals(context.Background())
	if hits, heads := totauxDeTetesParCle(t, repo); hits["hinf_bandit"] != 9 || heads["hinf_bandit"] != 3 {
		t.Errorf("après invalidation : Bandit = %v touches, %d têtes ; attendu 9 et 3 (table relue)", hits["hinf_bandit"], heads["hinf_bandit"])
	}

	pdb.sharedDBPath = ""
	ecrirePasseAvecTetes(t, pdb, "mf3", "p1", pTestXUID, bmBanditA, 10, 1, intPtr(1), true)
	if hits, _ := totauxDeTetesParCle(t, repo); hits["hinf_bandit"] != 10 {
		t.Errorf("sans chemin de base : Bandit = %v touches, attendu 10 (aucun cache)", hits["hinf_bandit"])
	}
}
