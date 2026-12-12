//go:build integration

package persist

// weapon_accuracy_persister_test.go — ce que le persister de la precision par arme ECRIT sur la base
// migree reelle : la passe, l identifiant a bit de poids fort, la retractation par la passe suivante,
// les refus avant toute ecriture, le chemin BatchBuilder.

import (
	"context"
	"database/sql"
	"strconv"
	"testing"
)

const armeBitFort = uint64(0x9D6AAED242C9679F)

func passePrecision() WeaponAccuracyBatch {
	return WeaponAccuracyBatch{MatchID: "m1", DocSchema: 130, Players: []WeaponAccuracyPlayer{
		{XUID: "111", Sufficient: true, Weapons: []WeaponAccuracyWeapon{
			{WeaponID: armeBitFort, Shots: 33, Hits: 14.25, ShotsApprox: 3, HitsApprox: 2.5},
			{WeaponID: 42, Shots: 10, Hits: 4},
		}},
		{XUID: "222", Sufficient: false, Weapons: []WeaponAccuracyWeapon{{WeaponID: 42, Shots: 5, Hits: 1}}},
	}}
}

func comptesPrecision(t *testing.T, db *sql.DB, matchID string) (vue, brut int) {
	t.Helper()
	if err := db.QueryRow(`SELECT COUNT(*) FROM match_weapon_accuracy_latest WHERE match_id = ?`, matchID).Scan(&vue); err != nil {
		t.Fatalf("comptage de la vue: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM match_weapon_accuracy WHERE match_id = ?`, matchID).Scan(&brut); err != nil {
		t.Fatalf("comptage brut: %v", err)
	}
	return vue, brut
}

func TestWeaponAccuracyPersister_EcritLaPasseEtLIdentifiantABitDePoidsFort(t *testing.T) {
	db := openPadTiersTestDB(t)
	if err := NewWeaponAccuracyPersister(db).PersistPass(context.Background(), passePrecision()); err != nil {
		t.Fatalf("PersistPass: %v", err)
	}
	if vue, brut := comptesPrecision(t, db, "m1"); vue != 3 || brut != 3 {
		t.Fatalf("vue=%d brut=%d, attendu 3 et 3", vue, brut)
	}
	var shots, shotsApprox, schema int
	var hits, hitsApprox float64
	var suffisant bool
	if err := db.QueryRow(`SELECT shots, hits, shots_approx, hits_approx, sufficient, doc_schema
		FROM match_weapon_accuracy_latest WHERE xuid = '111' AND weapon_id = CAST(? AS UBIGINT)`, strconv.FormatUint(armeBitFort, 10)).
		Scan(&shots, &hits, &shotsApprox, &hitsApprox, &suffisant, &schema); err != nil {
		t.Fatalf("ligne de l arme a bit de poids fort: %v", err)
	}
	if shots != 33 || hits != 14.25 || shotsApprox != 3 || hitsApprox != 2.5 || !suffisant || schema != 130 {
		t.Errorf("ligne : tirs=%d touches=%v approx=%d/%v suffisant=%v schema=%d", shots, hits, shotsApprox, hitsApprox, suffisant, schema)
	}
	if err := db.QueryRow(`SELECT sufficient FROM match_weapon_accuracy_latest WHERE xuid = '222'`).Scan(&suffisant); err != nil || suffisant {
		t.Errorf("le joueur insuffisant doit porter son verdict (err=%v, suffisant=%v)", err, suffisant)
	}
}

func TestWeaponAccuracyPersister_UneNouvellePasseRetracteLaPrecedente(t *testing.T) {
	db := openPadTiersTestDB(t)
	p := NewWeaponAccuracyPersister(db)
	ctx := context.Background()
	if err := p.PersistPass(ctx, passePrecision()); err != nil {
		t.Fatalf("premiere passe: %v", err)
	}
	seconde := WeaponAccuracyBatch{MatchID: "m1", DocSchema: 131, Players: []WeaponAccuracyPlayer{
		{XUID: "111", Sufficient: true, Weapons: []WeaponAccuracyWeapon{{WeaponID: 42, Shots: 12, Hits: 6}}},
	}}
	if err := p.PersistPass(ctx, seconde); err != nil {
		t.Fatalf("seconde passe: %v", err)
	}
	vue, brut := comptesPrecision(t, db, "m1")
	if vue != 1 || brut != 4 {
		t.Errorf("vue=%d (attendu 1 : le joueur et l arme que la passe ne nomme plus disparaissent) brut=%d (attendu 4, append-only)", vue, brut)
	}
}

func TestWeaponAccuracyPersister_UnePasseVideNEcritRien(t *testing.T) {
	db := openPadTiersTestDB(t)
	if err := NewWeaponAccuracyPersister(db).PersistPass(context.Background(), WeaponAccuracyBatch{MatchID: "m1", DocSchema: 130}); err != nil {
		t.Fatalf("passe vide: %v", err)
	}
	if _, brut := comptesPrecision(t, db, "m1"); brut != 0 {
		t.Errorf("%d lignes ecrites pour une passe vide", brut)
	}
}

func TestWeaponAccuracyPersister_LesRefusNEcriventRien(t *testing.T) {
	cas := map[string]func(*WeaponAccuracyBatch){
		"match vide":             func(b *WeaponAccuracyBatch) { b.MatchID = "" },
		"schema nul":             func(b *WeaponAccuracyBatch) { b.DocSchema = 0 },
		"xuid vide":              func(b *WeaponAccuracyBatch) { b.Players[0].XUID = "" },
		"xuid en double":         func(b *WeaponAccuracyBatch) { b.Players[1].XUID = "111" },
		"arme sentinelle":        func(b *WeaponAccuracyBatch) { b.Players[0].Weapons[1].WeaponID = 1 },
		"arme en double":         func(b *WeaponAccuracyBatch) { b.Players[0].Weapons[1].WeaponID = armeBitFort },
		"compte negatif":         func(b *WeaponAccuracyBatch) { b.Players[0].Weapons[1].Hits = -1 },
		"ni tir ni touche":       func(b *WeaponAccuracyBatch) { b.Players[0].Weapons[1].Shots, b.Players[0].Weapons[1].Hits = 0, 0 },
		"approximation > compte": func(b *WeaponAccuracyBatch) { b.Players[0].Weapons[1].ShotsApprox = 11 },
	}
	for nom, alterer := range cas {
		t.Run(nom, func(t *testing.T) {
			db := openPadTiersTestDB(t)
			in := passePrecision()
			alterer(&in)
			if err := NewWeaponAccuracyPersister(db).PersistPass(context.Background(), in); err == nil {
				t.Fatal("la passe a ete acceptee")
			}
			if _, brut := comptesPrecision(t, db, "m1"); brut != 0 {
				t.Errorf("%d lignes ecrites malgre le refus", brut)
			}
		})
	}
}

func TestWeaponAccuracyPersister_CheminBatchBuilder(t *testing.T) {
	db := openPadTiersTestDB(t)
	passe := passePrecision()
	batch := NewBatchBuilder("halo_infinite", "Joueur", "1", "test").SetFilmWeaponAccuracy(&passe).Build()
	if err := NewWeaponAccuracyPersister(db).Persist(context.Background(), batch); err != nil {
		t.Fatalf("Persist: %v", err)
	}
	if vue, _ := comptesPrecision(t, db, "m1"); vue != 3 {
		t.Errorf("%d lignes servies, attendu 3", vue)
	}
}

func ptrInt64(n int64) *int64 { return &n }

func TestWeaponAccuracyPersister_EcritLesTetesEtLaRevision(t *testing.T) {
	db := openPadTiersTestDB(t)
	in := passePrecision()
	in.ProjectionRev = "rev-test"
	in.Players[0].Weapons[0].HeadHits = ptrInt64(5) // touches 14,25 : 5 tetes
	in.Players[0].Weapons[1].HeadHits = ptrInt64(0) // zero mesure, distinct de NULL
	// le joueur 222 garde HeadHits nil : tetes inconnues
	if err := NewWeaponAccuracyPersister(db).PersistPass(context.Background(), in); err != nil {
		t.Fatalf("PersistPass: %v", err)
	}
	lire := func(xuid, arme string) (sql.NullInt64, sql.NullString) {
		var tetes sql.NullInt64
		var rev sql.NullString
		if err := db.QueryRow(`SELECT head_hits, projection_rev FROM match_weapon_accuracy_latest
			WHERE xuid = ? AND weapon_id = CAST(? AS UBIGINT)`, xuid, arme).Scan(&tetes, &rev); err != nil {
			t.Fatalf("lecture %s/%s: %v", xuid, arme, err)
		}
		return tetes, rev
	}
	if tetes, rev := lire("111", strconv.FormatUint(armeBitFort, 10)); !tetes.Valid || tetes.Int64 != 5 || rev.String != "rev-test" {
		t.Errorf("tetes=%v rev=%v, attendu 5 et rev-test", tetes, rev)
	}
	if tetes, _ := lire("111", "42"); !tetes.Valid || tetes.Int64 != 0 {
		t.Errorf("zero tete mesure : %v, attendu 0 non NULL", tetes)
	}
	if tetes, rev := lire("222", "42"); tetes.Valid || rev.String != "rev-test" {
		t.Errorf("tetes inconnues : %v (attendu NULL), rev=%v", tetes, rev)
	}
}

func TestWeaponAccuracyPersister_SansRevisionLaColonneResteNull(t *testing.T) {
	db := openPadTiersTestDB(t)
	if err := NewWeaponAccuracyPersister(db).PersistPass(context.Background(), passePrecision()); err != nil {
		t.Fatalf("PersistPass: %v", err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM match_weapon_accuracy_latest WHERE projection_rev IS NOT NULL`).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d lignes avec revision (err=%v), attendu 0", n, err)
	}
}

func TestWeaponAccuracyPersister_RefuseDesTetesIncoherentes(t *testing.T) {
	cas := map[string]int64{"negatives": -1, "plus que les touches": 16} // touches 14,25 -> plafond 15
	for nom, tetes := range cas {
		t.Run(nom, func(t *testing.T) {
			db := openPadTiersTestDB(t)
			in := passePrecision()
			in.Players[0].Weapons[0].HeadHits = ptrInt64(tetes)
			if err := NewWeaponAccuracyPersister(db).PersistPass(context.Background(), in); err == nil {
				t.Fatal("la passe a ete acceptee")
			}
			if _, brut := comptesPrecision(t, db, "m1"); brut != 0 {
				t.Errorf("%d lignes ecrites malgre le refus", brut)
			}
		})
	}
	// 15 = arrondi superieur de 14,25 : accepte.
	db := openPadTiersTestDB(t)
	in := passePrecision()
	in.Players[0].Weapons[0].HeadHits = ptrInt64(15)
	if err := NewWeaponAccuracyPersister(db).PersistPass(context.Background(), in); err != nil {
		t.Fatalf("tetes = arrondi superieur des touches refuse : %v", err)
	}
}
