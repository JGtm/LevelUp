//go:build integration

package persist

// weapon_accuracy_persister_test.go — ce que le persister de la precision par arme ECRIT sur la base
// migree reelle : la passe, l identifiant a bit de poids fort, la retractation par la passe suivante,
// les refus avant toute ecriture, le chemin BatchBuilder.

import (
	"context"
	"database/sql"
	"math"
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

func TestWeaponAccuracyPersister_EcritLaRevision(t *testing.T) {
	db := openPadTiersTestDB(t)
	in := passePrecision()
	in.ProjectionRev = "rev-test"
	if err := NewWeaponAccuracyPersister(db).PersistPass(context.Background(), in); err != nil {
		t.Fatalf("PersistPass: %v", err)
	}
	var rev sql.NullString
	if err := db.QueryRow(`SELECT projection_rev FROM match_weapon_accuracy_latest WHERE xuid = '222'`).Scan(&rev); err != nil || rev.String != "rev-test" {
		t.Errorf("rev=%v err=%v, attendu rev-test", rev, err)
	}
}

func zonesBR() *WeaponZones {
	// 14,25 touches : 5 + 4 + 1,25 + 1 + 0,5 + 1 + 0,5 + 1.
	return &WeaponZones{Head: 5, Chest: 4, Pelvis: 1.25, LeftArm: 1, RightArm: 0.5, LeftLeg: 1, RightLeg: 0.5, Unknown: 1}
}

func lireZones(t *testing.T, db *sql.DB, xuid, arme string) []sql.NullFloat64 {
	t.Helper()
	out := make([]sql.NullFloat64, 8)
	dest := make([]any, 8)
	for i := range out {
		dest[i] = &out[i]
	}
	if err := db.QueryRow(`SELECT zone_head, zone_chest, zone_pelvis, zone_left_arm, zone_right_arm,
		zone_left_leg, zone_right_leg, zone_unknown FROM match_weapon_accuracy_latest
		WHERE xuid = ? AND weapon_id = CAST(? AS UBIGINT)`, xuid, arme).Scan(dest...); err != nil {
		t.Fatalf("lecture des zones %s/%s: %v", xuid, arme, err)
	}
	return out
}

func TestWeaponAccuracyPersister_EcritLesZonesEtLesLaisseNullSiInconnues(t *testing.T) {
	db := openPadTiersTestDB(t)
	in := passePrecision()
	in.Players[0].Weapons[0].Zones = zonesBR()
	in.Players[0].Weapons[1].Zones = &WeaponZones{} // zero mesure (aucune touche rangee), distinct de NULL
	// l arme du joueur 222 garde Zones nil : zones inconnues
	if err := NewWeaponAccuracyPersister(db).PersistPass(context.Background(), in); err != nil {
		t.Fatalf("PersistPass: %v", err)
	}
	attendu := zonesBR().terms()
	for i, v := range lireZones(t, db, "111", strconv.FormatUint(armeBitFort, 10)) {
		if !v.Valid || v.Float64 != attendu[i] {
			t.Errorf("zone %d : %v, attendu %v", i, v, attendu[i])
		}
	}
	for i, v := range lireZones(t, db, "111", "42") {
		if !v.Valid || v.Float64 != 0 {
			t.Errorf("zones a zero mesure, zone %d : %v, attendu 0 non NULL", i, v)
		}
	}
	for i, v := range lireZones(t, db, "222", "42") {
		if v.Valid {
			t.Errorf("zones inconnues, zone %d : %v, attendu NULL", i, v)
		}
	}
	var tetes sql.NullInt64
	if err := db.QueryRow(`SELECT head_hits FROM match_weapon_accuracy_latest WHERE xuid = '111' LIMIT 1`).Scan(&tetes); err != nil || tetes.Valid {
		t.Errorf("head_hits n a plus d ecrivain : %v err=%v, attendu NULL", tetes, err)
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

func TestWeaponAccuracyPersister_RefuseDesZonesIncoherentes(t *testing.T) {
	cas := map[string]*WeaponZones{
		"negative":           {Head: -1, Chest: 5},
		"non finie":          {Head: math.NaN()},
		"somme > touches":    {Head: 14.25, Chest: 0.06}, // 14,31 pour 14,25 touches
		"somme tres grande":  {Head: 20},
		"sans zone negative": {Unknown: -0.5},
	}
	for nom, z := range cas {
		t.Run(nom, func(t *testing.T) {
			db := openPadTiersTestDB(t)
			in := passePrecision()
			in.Players[0].Weapons[0].Zones = z
			if err := NewWeaponAccuracyPersister(db).PersistPass(context.Background(), in); err == nil {
				t.Fatal("la passe a ete acceptee")
			}
			if _, brut := comptesPrecision(t, db, "m1"); brut != 0 {
				t.Errorf("%d lignes ecrites malgre le refus", brut)
			}
		})
	}
	// somme = touches + 0,05 : accepte (tolerance de l arrondi au centieme).
	db := openPadTiersTestDB(t)
	in := passePrecision()
	in.Players[0].Weapons[0].Zones = &WeaponZones{Head: 14.25, Chest: 0.05}
	if err := NewWeaponAccuracyPersister(db).PersistPass(context.Background(), in); err != nil {
		t.Fatalf("somme a la tolerance refusee : %v", err)
	}
}
