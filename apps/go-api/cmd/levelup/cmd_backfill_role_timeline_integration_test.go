//go:build integration

package main

// cmd_backfill_role_timeline_integration_test.go — `levelup backfill-role-timeline` : --dry-run
// (rien n'est écrit), écriture, reprise par la révision du calcul (une passe de la révision courante
// est sautée, une autre révision est reprise), match sans artefact (aucune ligne). La base est migrée
// par le chemin réel (`migrerSchemaPartage`), les artefacts sont lus d'un dossier passé en option.

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"levelup/go-api/internal/analysis/roletimeline"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/persist"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/replayartifact"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

const (
	rlMatchA = "d1d1d1d1-0000-4000-8000-000000000001"
	rlAucun  = "d3d3d3d3-0000-4000-8000-000000000003"
)

// rlArtefact range dans `dossier` un film de 600 s où a mène au début et b à la fin.
func rlArtefact(t *testing.T, dossier, id string) {
	t.Helper()
	o, t0f := int64(5000), int64(20000)
	courbe := func(points ...int) replay.ScoreSeries {
		s := replay.ScoreSeries{}
		for i := 0; i+1 < len(points); i += 2 {
			s.Total = append(s.Total, replay.ScoreTick{T: points[i], V: points[i+1]})
		}
		return s
	}
	doc := replay.ReplayDocument{
		SchemaVersion: replay.SchemaVersion, MatchID: id, FrameIntervalMS: 100, FrameCount: 10000,
		OriginMs: &o, T0FilmMs: &t0f,
		Coverage: &replay.Coverage{Score: &replay.ScoreCoverage{TeamIdentity: "a", ModeSupported: true, Rounds: 1}},
		ScoreTimeline: &replay.ScoreTimeline{Players: []replay.PlayerScore{
			{XUID: "a", Kills: courbe(200, 1, 300, 2, 3000, 3), Deaths: courbe(2100, 2, 4100, 5)},
			{XUID: "b", Kills: courbe(2000, 3, 4000, 6), Deaths: courbe(400, 1)},
		}},
	}
	path := filepath.Join(dossier, titlePkg.ReplayArtifactFileName(id))
	if err := os.MkdirAll(dossier, 0o755); err != nil {
		t.Fatal(err)
	}
	blob, _ := json.Marshal(doc)
	if _, _, err := replayartifact.Write(context.Background(), path, blob); err != nil {
		t.Fatal(err)
	}
}

// rlMatch inscrit le match au registre (600 s) et pose son tableau final (b MVP, a LVP).
func rlMatch(t *testing.T, db *sql.DB, id string) {
	t.Helper()
	lsRegistre(t, db, id, "Team Slayer:Arena on Recharge")
	for _, p := range []struct {
		xuid          string
		kills, deaths int
	}{{"a", 3, 5}, {"b", 6, 1}} {
		if _, err := db.Exec(`INSERT INTO match_participants (match_id, xuid, team_id, kills, deaths, assists)
			VALUES (?, ?, 0, ?, ?, 0)`, id, p.xuid, p.kills, p.deaths); err != nil {
			t.Fatalf("insert participant: %v", err)
		}
	}
}

func rlPasses(t *testing.T, db *sql.DB, id string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(DISTINCT decode_pass) FROM match_role_timeline WHERE match_id = ?`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestBackfillRoleTimeline_DryRunEcritEtReprendParRevision(t *testing.T) {
	db, dossier, ctx := lsBase(t), t.TempDir(), context.Background()
	rlMatch(t, db, rlMatchA)
	rlMatch(t, db, rlAucun)
	rlArtefact(t, dossier, rlMatchA)
	cands := []string{rlMatchA, rlAucun}
	o := roleTimelineOptions{titleSlug: titlePkg.DefaultSlug, replaysDir: dossier}
	run := func(o roleTimelineOptions) bilanRoleTimeline {
		revs, err := duckdb.ReadRoleTimelineRevs(ctx, db)
		if err != nil {
			t.Fatalf("révisions: %v", err)
		}
		return passeRoles{db: db, o: o}.projeterCorpus(ctx, cands, revs)
	}

	od := o
	od.dryRun = true
	if b := run(od); b.ecrits != 0 || b.mesures != 1 || b.badgeDifferent != 0 || b.sansArtefact != 1 {
		t.Fatalf("dry-run : %+v", b)
	}
	if rlPasses(t, db, rlMatchA) != 0 {
		t.Fatal("--dry-run a écrit en base")
	}

	if b := run(o); b.ecrits != 1 || b.mesures != 1 || b.badgeDifferent != 0 || b.sansArtefact != 1 || b.echecs != 0 {
		t.Fatalf("première passe : %+v", b)
	}
	if rlPasses(t, db, rlAucun) != 0 {
		t.Error("un match sans artefact a des lignes")
	}

	// Reprise : la passe porte la révision courante, elle est sautée.
	if b := run(o); b.ecrits != 0 || b.aJour != 1 || rlPasses(t, db, rlMatchA) != 1 {
		t.Fatalf("reprise : %+v, passes=%d", b, rlPasses(t, db, rlMatchA))
	}

	// Une passe d'une AUTRE révision est reprise.
	ancienne := persist.RoleTimelineBatch{MatchID: rlMatchA, Reason: "players_unnamed",
		CalcRev: roletimeline.Rev + 1, SliceMS: roletimeline.SliceMS}
	if err := persist.NewRoleTimelinePersister(db).PersistPass(ctx, ancienne); err != nil {
		t.Fatalf("passe d'une autre révision: %v", err)
	}
	if b := run(o); b.ecrits != 1 || rlPasses(t, db, rlMatchA) != 3 {
		t.Fatalf("reprise d'une autre révision : %+v, passes=%d", b, rlPasses(t, db, rlMatchA))
	}

	of := o
	of.force = true
	if b := run(of); b.ecrits != 1 || rlPasses(t, db, rlMatchA) != 4 {
		t.Fatalf("force : %+v, passes=%d", b, rlPasses(t, db, rlMatchA))
	}
}
