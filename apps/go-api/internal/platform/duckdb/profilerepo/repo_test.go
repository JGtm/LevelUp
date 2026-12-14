//go:build integration

package profilerepo

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/duckdb/duckdb-go/v2"

	"levelup/go-api/internal/migration"
	"levelup/go-api/internal/platform/duckdb"
)

const (
	testXUID  = "xuid-profilerepo"
	testOther = "xuid-autre-joueur"
	testTitle = "halo_infinite"
)

// repoEnv : bases migrées d'un joueur (joueur, partagée, référentiels) sur fichiers temporaires.
func repoEnv(t *testing.T, withMetadata bool) *duckdb.PlayerDB {
	t.Helper()
	dir := t.TempDir()
	open := func(name string, target migration.TargetDB) *duckdb.DB {
		path := filepath.Join(dir, name+".duckdb")
		raw, err := sql.Open("duckdb", path)
		if err != nil {
			t.Fatalf("open %s: %v", name, err)
		}
		if err := migration.RunForDB(raw, target); err != nil {
			_ = raw.Close()
			t.Fatalf("migrate %s: %v", name, err)
		}
		_ = raw.Close()
		db, err := duckdb.OpenReadWrite(path)
		if err != nil {
			t.Fatalf("reopen %s: %v", name, err)
		}
		t.Cleanup(func() { _ = db.Close() })
		return db
	}
	shared := open("shared", migration.TargetShared)
	player := open("stats", migration.TargetPlayer)
	pdb := &duckdb.PlayerDB{
		Player: player, Shared: shared, SharedReader: duckdb.LegacySharedReader(shared),
		XUID: testXUID, TitleSlug: testTitle,
	}
	if withMetadata {
		pdb.Metadata = open("metadata", migration.TargetMetadata)
	}
	ctx := context.Background()
	if _, err := player.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS personal_score_awards (
			id INTEGER, match_id VARCHAR NOT NULL, xuid VARCHAR NOT NULL, award_name VARCHAR NOT NULL,
			award_category VARCHAR, award_count INTEGER DEFAULT 1, award_score INTEGER DEFAULT 0,
			generation_id BIGINT NOT NULL DEFAULT 0, is_tombstone BOOLEAN DEFAULT FALSE);
		CREATE OR REPLACE VIEW personal_score_awards_latest AS
		SELECT * EXCLUDE (rk) FROM (
			SELECT *, DENSE_RANK() OVER (PARTITION BY match_id, xuid ORDER BY generation_id DESC) AS rk
			FROM personal_score_awards)
		WHERE rk = 1 AND NOT is_tombstone`); err != nil {
		t.Fatalf("personal_score_awards: %v", err)
	}
	return pdb
}

var day0 = time.Date(2026, 5, 18, 12, 0, 0, 0, time.UTC)

// seedMatch écrit un match (début day0 - daysAgo) joué par le joueur, et par un autre joueur si withOther.
func seedMatch(t *testing.T, pdb *duckdb.PlayerDB, id string, daysAgo int, withOther bool) {
	t.Helper()
	ctx := context.Background()
	start := day0.AddDate(0, 0, -daysAgo)
	if _, err := pdb.Shared.Exec(ctx, `INSERT INTO match_registry (match_id, start_time) VALUES (?, ?)`, id, start); err != nil {
		t.Fatalf("match_registry %s: %v", id, err)
	}
	for _, x := range []struct {
		xuid  string
		kills int
		on    bool
	}{{testXUID, 10, true}, {testOther, 3, withOther}} {
		if !x.on {
			continue
		}
		if _, err := pdb.Shared.Exec(ctx, `
			INSERT INTO match_participants (match_id, xuid, gamertag, team_id, outcome, kills, deaths, assists,
				personal_score, max_killing_spree, time_played_seconds)
			VALUES (?, ?, 'gt', 1, 2, ?, 4, 2, 1000, 3, 600)`, id, x.xuid, x.kills); err != nil {
			t.Fatalf("match_participants %s: %v", id, err)
		}
	}
	if _, err := pdb.Player.Exec(ctx, `
		INSERT INTO match_skill_rank (match_id, rating_type, rating_value, rating_deviation, start_time)
		VALUES (?, 'LUSR', ?, 120, ?)`, id, 1500.0+float64(daysAgo), start); err != nil {
		t.Fatalf("match_skill_rank %s: %v", id, err)
	}
}

func TestRepo_LecturesDuJoueur(t *testing.T) {
	pdb := repoEnv(t, false)
	seedMatch(t, pdb, "m-1", 3, false)
	seedMatch(t, pdb, "m-2", 2, true)
	seedMatch(t, pdb, "m-3", 1, false)
	r := New(pdb)
	ctx := context.Background()

	if r.TitleSlug() != testTitle {
		t.Errorf("TitleSlug = %q", r.TitleSlug())
	}

	lusr, err := r.LatestLUSR(ctx)
	if err != nil {
		t.Fatalf("LatestLUSR: %v", err)
	}
	if lusr.MatchesCount != 3 || lusr.Mu != 1501 || lusr.Sigma != 120 || lusr.LastMatchAt == nil {
		t.Errorf("LatestLUSR = %+v, attendu 3 matchs, mu 1501 (le plus récent), sigma 120", lusr)
	}

	series, err := r.LUSRSeries(ctx, day0.AddDate(0, 0, -10), day0)
	if err != nil || len(series) != 3 || series[0] != 1503 || series[2] != 1501 {
		t.Errorf("LUSRSeries = %v (err %v), attendu [1503 1502 1501] en ordre chronologique", series, err)
	}
	pts, err := r.LUSRSeriesPoints(ctx, day0.AddDate(0, 0, -2).Add(-time.Hour), day0)
	if err != nil || len(pts) != 2 || !pts[0].At.Before(pts[1].At) {
		t.Errorf("LUSRSeriesPoints = %v (err %v), attendu 2 points datés croissants", pts, err)
	}

	n, err := r.CountWindowMatches(ctx, testXUID, day0.AddDate(0, 0, -10), day0)
	if err != nil || n != 3 {
		t.Errorf("CountWindowMatches = %d (err %v), attendu 3", n, err)
	}
	if n, _ := r.CountWindowMatches(ctx, testOther, day0.AddDate(0, 0, -10), day0); n != 1 {
		t.Errorf("CountWindowMatches(autre) = %d, attendu 1", n)
	}

	days, err := r.MatchDays(ctx, testXUID, day0.AddDate(0, 0, -10), day0)
	if err != nil || len(days) != 3 {
		t.Errorf("MatchDays = %v (err %v), attendu 3 lignes", days, err)
	}
}
