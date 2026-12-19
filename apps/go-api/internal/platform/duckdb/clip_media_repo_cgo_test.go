//go:build cgo

// clip_media_repo_cgo_test.go — la lecture du média d'un clip par son moment, sur une vraie shared_social DuckDB.
package duckdb

import (
	"context"
	"path/filepath"
	"testing"

	"levelup/go-api/internal/domain"
)

const (
	clipRepoMatch  = "0edb8512-1111-4222-8333-444455556666"
	clipRepoMoment = "aabbccdd00112233"
	clipRepoXUID   = "2533274800000001"
)

// clipRepoDB : media_files avec les colonnes des clips, sans ligne témoin.
func clipRepoDB(t *testing.T) *DB {
	t.Helper()
	db := missingSchemaDB(t)
	for _, stmt := range []string{
		`ALTER TABLE media_files ADD COLUMN IF NOT EXISTS origin VARCHAR`,
		`ALTER TABLE media_files ADD COLUMN IF NOT EXISTS clip_moment_id VARCHAR`,
		`ALTER TABLE media_files ADD COLUMN IF NOT EXISTS clip_xuid VARCHAR`,
		`ALTER TABLE media_files ADD COLUMN IF NOT EXISTS source_size BIGINT`,
		`ALTER TABLE media_files ADD COLUMN IF NOT EXISTS clip_window_start_ms BIGINT`,
		`ALTER TABLE media_files ADD COLUMN IF NOT EXISTS clip_window_end_ms BIGINT`,
	} {
		if _, err := db.SQLDb().Exec(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	return db
}

// seedClip range un clip (média + rattachement manuel) et rend son id.
func seedClip(t *testing.T, db *DB, path, status, matchID, momentID, xuid string) int64 {
	t.Helper()
	var id int64
	err := db.SQLDb().QueryRow(`
		INSERT INTO media_files (player_slug, file_path, file_name, kind, status, origin, clip_moment_id, clip_xuid, source_size)
		VALUES ('spartan', ?, ?, 'video', NULLIF(?, ''), ?, ?, ?, 4321) RETURNING id`,
		path, filepath.Base(path), status, domain.MediaOriginReplay3DClip, momentID, xuid).Scan(&id)
	if err != nil {
		t.Fatalf("seed clip %s: %v", path, err)
	}
	seedManualAssociation(t, db, id, matchID)
	return id
}

func TestClipMediaRepo_FindRenderedClip(t *testing.T) {
	db := clipRepoDB(t)
	ctx := context.Background()
	id := seedClip(t, db, "spartan/LevelUp clips/a.mp4", "", clipRepoMatch, clipRepoMoment, clipRepoXUID)
	repo := ClipMediaRepo{}

	got, ok, err := repo.FindRenderedClip(ctx, db.Path(), clipRepoMatch, clipRepoMoment, clipRepoXUID)
	if err != nil || !ok || got.MediaID != id || got.FilePath != "spartan/LevelUp clips/a.mp4" || got.SizeBytes != 4321 {
		t.Fatalf("clip = %+v, %v, %v ; attendu le média %d", got, ok, err, id)
	}
	// La forme courte de l'identifiant du match désigne le même match (celle de l'identité d'une demande).
	if _, ok, err := repo.FindRenderedClip(ctx, db.Path(), "0edb8512", clipRepoMoment, clipRepoXUID); err != nil || !ok {
		t.Errorf("forme courte du match : ok = %v, err = %v", ok, err)
	}
	for nom, args := range map[string][3]string{
		"autre match":  {"0edb8513-1111-4222-8333-444455556666", clipRepoMoment, clipRepoXUID},
		"autre moment": {clipRepoMatch, "aabbccdd00112234", clipRepoXUID},
		"autre joueur": {clipRepoMatch, clipRepoMoment, "2533274800000002"},
	} {
		if _, ok, err := repo.FindRenderedClip(ctx, db.Path(), args[0], args[1], args[2]); err != nil || ok {
			t.Errorf("%s : ok = %v, err = %v ; attendu aucun média", nom, ok, err)
		}
	}
}

// Un chemin changé par la réconciliation reste le média du moment ; un média supprimé ou introuvable n'en est plus un.
func TestClipMediaRepo_FindRenderedClip_ChemindEtStatut(t *testing.T) {
	db := clipRepoDB(t)
	ctx := context.Background()
	id := seedClip(t, db, "spartan/LevelUp clips/a.mp4", "", clipRepoMatch, clipRepoMoment, clipRepoXUID)
	repo := ClipMediaRepo{}

	if _, err := db.SQLDb().Exec(`UPDATE media_files SET file_path = 'spartan/Déplacé/b.mp4' WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	got, ok, err := repo.FindRenderedClip(ctx, db.Path(), clipRepoMatch, clipRepoMoment, clipRepoXUID)
	if err != nil || !ok || got.FilePath != "spartan/Déplacé/b.mp4" {
		t.Fatalf("média déplacé : %+v, %v, %v", got, ok, err)
	}
	for _, status := range []string{domain.MediaStatusDeleted, domain.MediaStatusMissing} {
		if _, err := db.SQLDb().Exec(`UPDATE media_files SET status = ? WHERE id = ?`, status, id); err != nil {
			t.Fatal(err)
		}
		if _, ok, err := repo.FindRenderedClip(ctx, db.Path(), clipRepoMatch, clipRepoMoment, clipRepoXUID); err != nil || ok {
			t.Errorf("statut %s : ok = %v, err = %v ; attendu aucun média", status, ok, err)
		}
	}
	// Un second média du même moment, présent : c'est lui qui répond.
	seedClip(t, db, "spartan/LevelUp clips/c.mp4", "", clipRepoMatch, clipRepoMoment, clipRepoXUID)
	if got, ok, err := repo.FindRenderedClip(ctx, db.Path(), clipRepoMatch, clipRepoMoment, clipRepoXUID); err != nil || !ok || got.FilePath != "spartan/LevelUp clips/c.mp4" {
		t.Errorf("média présent : %+v, %v, %v", got, ok, err)
	}
}

// Une base absente (aucun média encore) n'est pas une erreur : aucun média.
func TestClipMediaRepo_FindRenderedClip_BaseAbsente(t *testing.T) {
	_, ok, err := ClipMediaRepo{}.FindRenderedClip(context.Background(), filepath.Join(t.TempDir(), "absente.duckdb"),
		clipRepoMatch, clipRepoMoment, clipRepoXUID)
	if err != nil || ok {
		t.Errorf("base absente : ok = %v, err = %v", ok, err)
	}
}

// La suppression d'un clip connaît son moment, son joueur et son match ; un média déposé n'en a aucun.
func TestLoadMediaForDeletion_PorteLeMomentDuClip(t *testing.T) {
	db := clipRepoDB(t)
	ctx := context.Background()
	seedClip(t, db, "spartan/LevelUp clips/a.mp4", "", clipRepoMatch, clipRepoMoment, clipRepoXUID)
	seedMedia(t, db, "spartan", "spartan/b.mp4", "video", "", "")
	repo := NewMediaRepo(&PlayerDB{SharedSocial: db, Gamertag: "spartan"})

	got, err := repo.LoadMediaForDeletion(ctx, "spartan/LevelUp clips/a.mp4")
	if err != nil {
		t.Fatal(err)
	}
	if got.ClipMomentID != clipRepoMoment || got.ClipXUID != clipRepoXUID || got.ClipMatchID != clipRepoMatch {
		t.Errorf("moment du clip = %q / %q / %q", got.ClipMomentID, got.ClipXUID, got.ClipMatchID)
	}
	other, err := repo.LoadMediaForDeletion(ctx, "spartan/b.mp4")
	if err != nil {
		t.Fatal(err)
	}
	if other.ClipMomentID != "" || other.ClipXUID != "" || other.ClipMatchID != "" {
		t.Errorf("un média déposé ne porte aucun moment : %+v", other)
	}
}
