package sync

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"levelup/go-api/internal/platform/dblease"
	"levelup/go-api/internal/sync/playerhold"
)

// verrouLibre dit si un autre demandeur obtient tout de suite le verrou d'écriture de la base du joueur.
func verrouLibre(t *testing.T, path string) bool {
	t.Helper()
	w, err := dblease.AcquireWriter(nil, path, dblease.KindPlayer, 0)
	if err != nil {
		return false
	}
	w.Release()
	return true
}

// basePourCitations ouvre une base joueur dont les citations suivent le schéma append-only (génération).
func basePourCitations(t *testing.T) (path string, db *sql.DB) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "player", "stats.duckdb")
	handle, err := OpenPlayerDB(path)
	if err != nil {
		t.Fatalf("OpenPlayerDB: %v", err)
	}
	t.Cleanup(func() { _ = handle.Close() })
	for _, q := range []string{
		`CREATE SEQUENCE IF NOT EXISTS match_citations_generation_seq START 1`,
		`DROP TABLE IF EXISTS match_citations`,
		`CREATE TABLE match_citations (match_id VARCHAR, citation_name_norm VARCHAR, value INTEGER,
			generation_id BIGINT NOT NULL DEFAULT 0)`,
	} {
		if _, err := handle.SQLDb().Exec(q); err != nil {
			t.Fatalf("%s : %v", q, err)
		}
	}
	return path, handle.SQLDb()
}

// Entre deux matchs, le verrou du joueur est rendu : un autre demandeur l'obtient pendant que le lot lit et
// calcule, et le lot le reprend pour écrire le match suivant.
func TestEcrireEnRafale_LeVerrouEstRenduEntreDeuxMatchs(t *testing.T) {
	ctx := context.Background()
	path, db := basePourCitations(t)
	hold, err := playerhold.AcquireWrite(ctx, path, "test", time.Second)
	if err != nil {
		t.Fatalf("AcquireWrite: %v", err)
	}
	t.Cleanup(hold.Release)
	hold.Yield(ctx, "preparation")
	l := lotCitations{playerDB: db, xuid: "x", hold: hold}

	for i, id := range []string{"m1", "m2"} {
		if !verrouLibre(t, path) {
			t.Fatalf("match %d : verrou tenu avant l'écriture, il devait être rendu entre les matchs", i)
		}
		abandon, err := l.ecrireEnRafale(ctx, id, matchCitations{aEcrire: true}, map[string]int{})
		if abandon || err != nil {
			t.Fatalf("match %d : abandon=%v err=%v", i, abandon, err)
		}
	}
	if !verrouLibre(t, path) {
		t.Fatal("verrou tenu après la dernière rafale")
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM match_citations WHERE citation_name_norm = '_processed'`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("%d matchs écrits (err=%v), attendu 2", n, err)
	}
}

// Une reprise refusée (verrou tenu ailleurs) abandonne le lot sans rien écrire.
func TestEcrireEnRafale_RepriseRefuseeAbandonne(t *testing.T) {
	ctx := context.Background()
	path, db := basePourCitations(t)
	hold, err := playerhold.AcquireWrite(ctx, path, "test", 150*time.Millisecond)
	if err != nil {
		t.Fatalf("AcquireWrite: %v", err)
	}
	t.Cleanup(hold.Release)
	hold.Yield(ctx, "preparation")
	autre, err := dblease.AcquireWriter(nil, path, dblease.KindPlayer, time.Second)
	if err != nil {
		t.Fatalf("prise par un autre écrivain : %v", err)
	}
	defer autre.Release()

	l := lotCitations{playerDB: db, xuid: "x", hold: hold}
	abandon, err := l.ecrireEnRafale(ctx, "m1", matchCitations{aEcrire: true}, map[string]int{})
	if !abandon || err == nil {
		t.Fatalf("abandon=%v err=%v, attendu un abandon avec erreur", abandon, err)
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM match_citations`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("%d lignes écrites sans le verrou (err=%v)", n, err)
	}
}

// Sans tenue (appelant qui tient le verrou pour tout le lot), l'écriture n'a aucune cession.
func TestEcrireEnRafale_SansTenueEcritSansCession(t *testing.T) {
	ctx := context.Background()
	_, db := basePourCitations(t)
	l := lotCitations{playerDB: db, xuid: "x"}
	if abandon, err := l.ecrireEnRafale(ctx, "m1", matchCitations{aEcrire: true}, map[string]int{}); abandon || err != nil {
		t.Fatalf("abandon=%v err=%v", abandon, err)
	}
}
