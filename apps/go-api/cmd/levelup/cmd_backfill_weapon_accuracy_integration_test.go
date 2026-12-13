//go:build integration

package main

// cmd_backfill_weapon_accuracy_integration_test.go — `levelup backfill-weapon-accuracy` : ecriture,
// reprise (un match deja en base est saute), --force (nouvelle passe), --dry-run (rien n'est ecrit),
// artefact absent, document sans bilan par arme, --limit. Base migree par le chemin reel.

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/duckdb/duckdb-go/v2"

	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/replayartifact"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

const (
	waMatchA    = "d1d1d1d1-0000-4000-8000-000000000001"
	waMatchB    = "d2d2d2d2-0000-4000-8000-000000000002"
	waSansBilan = "d3d3d3d3-0000-4000-8000-000000000003"
	waAucun     = "d4d4d4d4-0000-4000-8000-000000000004"
)

func waBase(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("duckdb", filepath.Join(t.TempDir(), "shared.duckdb"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := migrerSchemaPartage(db, titlePkg.DefaultSlug); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	return db
}

func waRegistre(t *testing.T, db *sql.DB, id string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO match_registry
		(match_id, start_time, start_time_utc, backfill_completed, map_name, pair_name, duration_seconds)
		VALUES (?, TIMESTAMP '2026-01-01 10:00:00', TIMESTAMP '2026-01-01 10:00:00', 0, 'Recharge', 'Team Slayer:Arena on Recharge', 600)`, id); err != nil {
		t.Fatalf("insert registre: %v", err)
	}
}

func waArtefact(t *testing.T, racine, id string, stats []replay.ShotStat) {
	t.Helper()
	doc := replay.ReplayDocument{SchemaVersion: 156, MatchID: id, FrameIntervalMS: 100, FrameCount: 100, ShotStats: stats}
	path := titlePkg.NewPathResolver(racine).ReplayArtifactPath(titlePkg.DefaultSlug, id)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	blob, _ := json.Marshal(doc)
	if _, _, err := replayartifact.Write(context.Background(), path, blob); err != nil {
		t.Fatal(err)
	}
}

func waPasses(t *testing.T, db *sql.DB, id string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(DISTINCT decode_pass) FROM match_weapon_accuracy WHERE match_id = ?`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestBackfillWeaponAccuracy_EcritReprendForceEtDryRun(t *testing.T) {
	db, racine, ctx := waBase(t), t.TempDir(), context.Background()
	pr := titlePkg.NewPathResolver(racine)
	for _, id := range []string{waMatchA, waMatchB, waSansBilan, waAucun} {
		waRegistre(t, db, id)
	}
	bilan := []replay.ShotStat{{XUID: "111", Sufficient: true, Weapons: []replay.WeaponStat{
		{Weapon: "0x9D6AAED242C9679F", Shots: 30, Hits: 12.5, ShotsApprox: 3, HitsApprox: 1, Zones: map[string]float64{"head": 5, "chest": 7.5}},
		{Weapon: "0x2B1824D542C9679F", Shots: 10, Hits: 4, ZoneUnknown: 4},
	}}}
	waArtefact(t, racine, waMatchA, bilan)
	waArtefact(t, racine, waMatchB, bilan)
	waArtefact(t, racine, waSansBilan, []replay.ShotStat{{XUID: "111", Sufficient: true}})
	o := weaponAccuracyOptions{titleSlug: titlePkg.DefaultSlug, zones: true}
	run := func(o weaponAccuracyOptions) bilanWeaponAccuracyBackfill {
		b, err := executerWeaponAccuracy(ctx, db, pr, o)
		if err != nil {
			t.Fatalf("passe : %v", err)
		}
		return b
	}

	// --dry-run : rien n'est ecrit.
	od := o
	od.dryRun = true
	if b := run(od); b.Written != 0 || b.NoArtifact != 1 || b.NoBreakdown != 1 || b.lignes != 4 || b.lignesApprox != 2 {
		t.Fatalf("dry-run : %+v", b)
	}
	if waPasses(t, db, waMatchA)+waPasses(t, db, waMatchB) != 0 {
		t.Fatal("--dry-run a ecrit en base")
	}

	// Premiere passe reelle.
	b := run(o)
	if b.Written != 2 || b.NoArtifact != 1 || b.NoBreakdown != 1 || b.Failed != 0 {
		t.Fatalf("premiere passe : %+v", b)
	}
	var shots int
	var approx bool
	if err := db.QueryRow(`SELECT shots, hits_approx > 0 FROM match_weapon_accuracy_latest
		WHERE match_id = ? AND xuid = '111' AND weapon_id = ?`, waMatchA, "11343070829572876191").Scan(&shots, &approx); err != nil || shots != 30 || !approx {
		t.Errorf("ligne ecrite : tirs=%d approx=%v (err=%v)", shots, approx, err)
	}

	var tete float64
	if err := db.QueryRow(`SELECT zone_head FROM match_weapon_accuracy_latest
		WHERE match_id = ? AND xuid = '111' AND weapon_id = ?`, waMatchA, "11343070829572876191").Scan(&tete); err != nil || tete != 5 {
		t.Errorf("zone tete = %v (err=%v), attendu 5", tete, err)
	}

	// Reprise : les matchs deja a la revision courante sont sautes.
	if b = run(o); b.Written != 0 || b.Current != 2 || waPasses(t, db, waMatchA) != 1 {
		t.Fatalf("reprise : %+v, passes=%d", b.Report, waPasses(t, db, waMatchA))
	}

	// --force : nouvelle passe, la vue ne retient que la derniere.
	of := o
	of.force = true
	if b = run(of); b.Written != 2 || waPasses(t, db, waMatchA) != 2 {
		t.Fatalf("force : %+v, passes=%d", b.Report, waPasses(t, db, waMatchA))
	}
	var lignes int
	if err := db.QueryRow(`SELECT COUNT(*) FROM match_weapon_accuracy_latest WHERE match_id = ?`, waMatchA).Scan(&lignes); err != nil || lignes != 2 {
		t.Errorf("la vue doit ne garder que la derniere passe : %d lignes (err=%v)", lignes, err)
	}

	// --limit borne les matchs projetes.
	ol := of
	ol.limit = 1
	if b = run(ol); b.Written != 1 {
		t.Fatalf("limit : %+v", b.Report)
	}
}
