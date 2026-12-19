//go:build integration && cgo

// media_delete_clip_integration_test.go — de bout en bout : supprimer le clip d'un moment, avec le vrai MediaRepo sur une
// shared_social réelle, écrit le rejet du moment (vote « nul » du propriétaire) et la liste ne le rend plus.
package service

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/migration"
	"levelup/go-api/internal/ops"
	"levelup/go-api/internal/persist"
	"levelup/go-api/internal/platform/dblease"
	"levelup/go-api/internal/platform/duckdb"
)

func TestDeleteMedia_UnClipSupprimeEcarteSonMoment(t *testing.T) {
	root := t.TempDir()
	db, err := duckdb.OpenReadWriteShared(filepath.Join(root, "shared_social.duckdb"), "")
	if err != nil {
		t.Fatalf("OpenReadWriteShared: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := migration.RunForDB(db.SQLDb(), migration.TargetSharedSocial); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	const (
		match  = "0edb8512-1111-4222-8333-444455556666"
		moment = "aabbccdd00112233"
		xuid   = "2533274800000001"
	)
	if _, err := db.SQLDb().Exec(`
		CREATE SEQUENCE IF NOT EXISTS media_files_id_seq START 1;
		CREATE TABLE IF NOT EXISTS media_files (
			id INTEGER PRIMARY KEY DEFAULT nextval('media_files_id_seq'),
			player_slug VARCHAR, file_path VARCHAR, file_name VARCHAR, kind VARCHAR, thumbnail_path VARCHAR,
			status VARCHAR, origin VARCHAR, clip_moment_id VARCHAR, clip_xuid VARCHAR,
			clip_window_start_ms BIGINT, clip_window_end_ms BIGINT);
		INSERT INTO media_files (id, player_slug, file_path, file_name, kind, origin, clip_moment_id, clip_xuid)
		VALUES (1, 'Spartan 7', 'Spartan 7/clip.mp4', 'clip.mp4', 'video', 'replay_3d_clip', '` + moment + `', '` + xuid + `');
		INSERT INTO media_match_associations_history (media_file_id, match_id, delta_seconds, is_manual, is_active)
		VALUES (1, '` + match + `', 0, TRUE, TRUE)`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	captures := filepath.Join(root, "captures")
	clip := filepath.Join(captures, "Spartan 7", "clip.mp4")
	if err := os.MkdirAll(filepath.Dir(clip), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(clip, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}

	pdb := &duckdb.PlayerDB{SharedSocial: db, Gamertag: "Spartan 7", SocialPersister: persist.NewSharedSocialPersister(db.SQLDb())}
	repo := duckdb.NewMediaRepo(pdb)
	svc := NewMediaService(repo, "",
		WithMediaTxOpener(duckdb.NewMediaTxOpener(repo, func() (*dblease.LeasedWriter, error) {
			return pdb.AcquireSharedSocialWriterTimeout(dblease.SharedLeaseTimeout)
		})),
		WithMediaFileRemover(ops.NewOSMediaFileRemover(func() string { return captures })))

	ctx := context.Background()
	rejected := duckdb.NewMomentVoteRepo(pdb)
	if got, err := rejected.RejectedMoments(ctx, "Spartan 7"); err != nil || got.Len() != 0 {
		t.Fatalf("avant la suppression, rien n'est écarté : %v, %v", got, err)
	}
	if _, err := svc.DeleteMedia(ctx, domain.MediaDeleteRequest{FilePath: "Spartan 7/clip.mp4", RequesterSlug: "Spartan 7", AuthEnforced: true}); err != nil {
		t.Fatalf("DeleteMedia: %v", err)
	}
	var voter, vote string
	if err := db.SQLDb().QueryRow(`SELECT voter_slug, vote FROM highlight_moment_votes_latest WHERE moment_id = ? AND xuid = ?`, moment, xuid).Scan(&voter, &vote); err != nil {
		t.Fatalf("vote non écrit : %v", err)
	}
	if voter != "spartan 7" || vote != domain.MomentVoteNul {
		t.Errorf("vote = %q / %q ; attendu le propriétaire normalisé et « nul »", voter, vote)
	}
	got, err := rejected.RejectedMoments(ctx, "Spartan 7")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got.Exact[domain.MomentVoteKey("0edb8512", moment, xuid)]; !ok || got.Len() != 1 {
		t.Errorf("moment écarté attendu : %v", got)
	}
}

// Un moment qui a un clip vivant reste listé même quand l'ancre tombe dans la fenêtre du rejet d'un AUTRE moment du même
// match et du même joueur : le clip vivant l'emporte sur la fenêtre.
func TestRejectedMoments_ClipVivantEmporteSurLaFenetreDUnAutreRejet(t *testing.T) {
	root := t.TempDir()
	db, err := duckdb.OpenReadWriteShared(filepath.Join(root, "shared_social.duckdb"), "")
	if err != nil {
		t.Fatalf("OpenReadWriteShared: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := migration.RunForDB(db.SQLDb(), migration.TargetSharedSocial); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	const (
		match   = "0edb8512-1111-4222-8333-444455556666"
		rejete  = "aabbccdd00112233"
		voisin  = "1122334455667788"
		xuid    = "2533274800000001"
		matchSh = "0edb8512"
	)
	if _, err := db.SQLDb().Exec(`
		CREATE SEQUENCE IF NOT EXISTS media_files_id_seq START 1;
		CREATE TABLE IF NOT EXISTS media_files (
			id INTEGER PRIMARY KEY DEFAULT nextval('media_files_id_seq'),
			player_slug VARCHAR, file_path VARCHAR, file_name VARCHAR, kind VARCHAR, thumbnail_path VARCHAR,
			status VARCHAR, origin VARCHAR, clip_moment_id VARCHAR, clip_xuid VARCHAR,
			clip_window_start_ms BIGINT, clip_window_end_ms BIGINT);
		INSERT INTO media_files (id, player_slug, file_path, file_name, kind, origin, clip_moment_id, clip_xuid)
		VALUES (1, 'Spartan 7', 'Spartan 7/voisin.mp4', 'voisin.mp4', 'video', 'replay_3d_clip', '` + voisin + `', '` + xuid + `');
		INSERT INTO media_match_associations_history (media_file_id, match_id, delta_seconds, is_manual, is_active)
		VALUES (1, '` + match + `', 0, TRUE, TRUE)`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	pdb := &duckdb.PlayerDB{SharedSocial: db, Gamertag: "Spartan 7", SocialPersister: persist.NewSharedSocialPersister(db.SQLDb())}
	repo := duckdb.NewMediaRepo(pdb)
	ctx := context.Background()
	if err := repo.RejectClipMoment(ctx, domain.MomentVote{
		VoterSlug: "Spartan 7", MatchID: match, MomentID: rejete, XUID: xuid, Vote: domain.MomentVoteNul,
		HasWindow: true, WindowStartMs: 6_000, WindowEndMs: 8_000,
	}); err != nil {
		t.Fatalf("RejectClipMoment: %v", err)
	}

	got, err := duckdb.NewMomentVoteRepo(pdb).RejectedMoments(ctx, "Spartan 7")
	if err != nil {
		t.Fatal(err)
	}
	anchor := int64(7_000)
	if got.Rejects(matchSh, voisin, xuid, &anchor) {
		t.Error("le moment voisin porte un clip vivant : la fenêtre de l'autre rejet ne doit pas l'écarter")
	}
	if !got.Rejects(matchSh, "sans-clip", xuid, &anchor) {
		t.Error("un moment sans clip, ancre dans la fenêtre du rejet, reste écarté")
	}
}
