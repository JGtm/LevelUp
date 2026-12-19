//go:build integration

package persist

// role_timeline_persister_test.go — ce que le persister des rôles ÉCRIT sur la base migrée RÉELLE : la
// passe et ses trois natures de ligne, la vue `_latest` qui retient la dernière passe entière, le
// refus avant toute écriture, le chemin BatchBuilder.

import (
	"context"
	"database/sql"
	"testing"
)

func comptesRoles(t *testing.T, db *sql.DB, matchID string) (vue, brut int) {
	t.Helper()
	if err := db.QueryRow(`SELECT COUNT(*) FROM match_role_timeline_latest WHERE match_id = ?`, matchID).Scan(&vue); err != nil {
		t.Fatalf("comptage de la vue: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM match_role_timeline WHERE match_id = ?`, matchID).Scan(&brut); err != nil {
		t.Fatalf("comptage brut: %v", err)
	}
	return vue, brut
}

func TestRoleTimelinePersister_PasseMesuree(t *testing.T) {
	db := openPadTiersTestDB(t)
	if err := NewRoleTimelinePersister(db).PersistPass(context.Background(), passeRolesValide()); err != nil {
		t.Fatalf("PersistPass: %v", err)
	}
	if vue, _ := comptesRoles(t, db, "m1"); vue != 6 {
		t.Fatalf("%d lignes servies, attendu 6 (1 match + 2 joueurs + 3 tranches)", vue)
	}
	var mvp, lvp, ranked, joined int64
	var rev int
	if err := db.QueryRow(`SELECT mvp_ms, lvp_ms, ranked_ms, joined_ms, calc_rev FROM match_role_timeline_latest
		WHERE match_id = 'm1' AND row_kind = 'player' AND xuid = '1'`).Scan(&mvp, &lvp, &ranked, &joined, &rev); err != nil {
		t.Fatalf("ligne de joueur: %v", err)
	}
	if mvp != 60_000 || lvp != 15_000 || ranked != 75_000 || joined != 0 || rev != 1 {
		t.Errorf("joueur 1 : mvp=%d lvp=%d classé=%d entrée=%d révision=%d", mvp, lvp, ranked, joined, rev)
	}
	var mvpX, lvpX sql.NullString
	var start, end int64
	if err := db.QueryRow(`SELECT start_ms, end_ms, mvp_xuid, lvp_xuid FROM match_role_timeline_latest
		WHERE match_id = 'm1' AND row_kind = 'slice' AND slice_index = 2`).Scan(&start, &end, &mvpX, &lvpX); err != nil {
		t.Fatalf("ligne de tranche: %v", err)
	}
	if start != 60_000 || end != 75_000 || mvpX.String != "2" || lvpX.String != "1" {
		t.Errorf("tranche 2 : [%d, %d] mvp=%v lvp=%v", start, end, mvpX, lvpX)
	}
	var vide sql.NullString
	if err := db.QueryRow(`SELECT lvp_xuid FROM match_role_timeline_latest
		WHERE match_id = 'm1' AND row_kind = 'slice' AND slice_index = 0`).Scan(&vide); err != nil {
		t.Fatalf("tranche 0: %v", err)
	}
	if vide.Valid {
		t.Errorf("aucun LVP en tranche 0 : attendu NULL, lu %q", vide.String)
	}
}

func TestRoleTimelinePersister_PasseRefusee(t *testing.T) {
	db := openPadTiersTestDB(t)
	refus := RoleTimelineBatch{MatchID: "m1", Reason: "kickoff_unmeasured", DocSchema: 128, CalcRev: 1, SliceMS: 30_000}
	if err := NewRoleTimelinePersister(db).PersistPass(context.Background(), refus); err != nil {
		t.Fatalf("PersistPass: %v", err)
	}
	var measured bool
	var reason, kind string
	if err := db.QueryRow(`SELECT measured, unmeasured_reason, row_kind FROM match_role_timeline_latest WHERE match_id = 'm1'`).
		Scan(&measured, &reason, &kind); err != nil {
		t.Fatalf("lecture: %v", err)
	}
	if measured || reason != "kickoff_unmeasured" || kind != RoleTimelineRowKindMatch {
		t.Errorf("la vue sert measured=%v raison=%q nature=%q", measured, reason, kind)
	}
}

// Deux passes : la vue sert la dernière ENTIÈRE, la table garde les deux (append-only).
func TestRoleTimelinePersister_DeuxPassesLaVueServLaDerniere(t *testing.T) {
	db := openPadTiersTestDB(t)
	p := NewRoleTimelinePersister(db)
	ctx := context.Background()
	if err := p.PersistPass(ctx, passeRolesValide()); err != nil {
		t.Fatalf("première passe: %v", err)
	}
	refus := RoleTimelineBatch{MatchID: "m1", Reason: "players_unnamed", DocSchema: 128, CalcRev: 2, SliceMS: 30_000}
	if err := p.PersistPass(ctx, refus); err != nil {
		t.Fatalf("seconde passe: %v", err)
	}
	vue, brut := comptesRoles(t, db, "m1")
	if vue != 1 || brut != 7 {
		t.Errorf("vue=%d (attendu 1, la ligne match seule) brut=%d (attendu 7, append-only)", vue, brut)
	}
	var rev int
	if err := db.QueryRow(`SELECT calc_rev FROM match_role_timeline_latest WHERE match_id = 'm1'`).Scan(&rev); err != nil {
		t.Fatalf("lecture: %v", err)
	}
	if rev != 2 {
		t.Errorf("révision servie %d, attendu celle de la dernière passe (2)", rev)
	}
}

func TestRoleTimelinePersister_RefusNEcritRien(t *testing.T) {
	db := openPadTiersTestDB(t)
	in := passeRolesValide()
	in.Players[0].MVPMS = 1 // ne vaut plus la somme de ses tranches
	if err := NewRoleTimelinePersister(db).PersistPass(context.Background(), in); err == nil {
		t.Fatal("une passe incohérente doit être refusée")
	}
	if _, brut := comptesRoles(t, db, "m1"); brut != 0 {
		t.Errorf("%d ligne(s) écrite(s) par une passe refusée", brut)
	}
}

func TestRoleTimelinePersister_CheminBatchBuilder(t *testing.T) {
	db := openPadTiersTestDB(t)
	passe := passeRolesValide()
	batch := NewBatchBuilder("halo_infinite", "Joueur", "1", "test").SetRoleTimeline(&passe).Build()
	if err := NewRoleTimelinePersister(db).Persist(context.Background(), batch); err != nil {
		t.Fatalf("Persist: %v", err)
	}
	if vue, _ := comptesRoles(t, db, "m1"); vue != 6 {
		t.Errorf("%d lignes servies, attendu 6", vue)
	}
	vide := NewBatchBuilder("halo_infinite", "Joueur", "1", "test").Build()
	if err := NewRoleTimelinePersister(db).Persist(context.Background(), vide); err != nil {
		t.Errorf("batch sans rôles : %v", err)
	}
}
