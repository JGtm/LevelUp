//go:build integration && cgo

// shared_social_moment_vote_integration_test.go — le rejet d'un moment fort (D-12) sur une vraie shared_social DuckDB :
// INSERT seul dans l'historique, état courant par la vue `_latest`, CHECKPOINT à chaud, lecture par `MomentVoteRepo`.
package persist

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/migration"
	"levelup/go-api/internal/platform/duckdb"
)

const (
	voteMatch  = "0edb8512-1111-4222-8333-444455556666"
	voteMoment = "aabbccdd00112233"
	voteXUID   = "2533274800000001"
)

func TestMomentVote_RejetAppendOnlyEtLuParLaVue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shared_social.duckdb")
	db, err := duckdb.OpenReadWriteShared(path, "")
	if err != nil {
		t.Fatalf("OpenReadWriteShared: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := migration.RunForDB(db.SQLDb(), migration.TargetSharedSocial); err != nil {
		t.Fatalf("migrations de shared_social: %v", err)
	}
	if _, err := db.SQLDb().Exec("CHECKPOINT"); err != nil {
		t.Fatalf("checkpoint du schéma: %v", err)
	}

	pdb := &duckdb.PlayerDB{SharedSocial: db, Gamertag: "JGtm", SocialPersister: NewSharedSocialPersister(db.SQLDb())}
	repo := duckdb.NewMediaRepo(pdb)
	ctx := context.Background()
	vote := domain.MomentVote{
		VoterSlug: "JGtm", MatchID: voteMatch, MomentID: voteMoment, XUID: voteXUID,
		Vote: domain.MomentVoteNul, Source: domain.MomentVoteSourceClipDeleted,
	}
	if err := repo.RejectClipMoment(ctx, vote); err != nil {
		t.Fatalf("RejectClipMoment: %v", err)
	}
	// Le même rejet sous la forme courte du match, puis le rejet d'un autre joueur : l'historique grossit, l'état courant
	// d'un moment reste une seule ligne.
	vote.MatchID = "0edb8512"
	if err := repo.RejectClipMoment(ctx, vote); err != nil {
		t.Fatalf("RejectClipMoment (forme courte): %v", err)
	}
	other := vote
	other.VoterSlug = "Autre"
	if err := repo.RejectClipMoment(ctx, other); err != nil {
		t.Fatalf("RejectClipMoment (autre joueur): %v", err)
	}

	var history, latest int
	if err := db.SQLDb().QueryRow(`SELECT COUNT(*) FROM highlight_moment_votes_history`).Scan(&history); err != nil {
		t.Fatalf("historique: %v", err)
	}
	if err := db.SQLDb().QueryRow(`SELECT COUNT(*) FROM highlight_moment_votes_latest`).Scan(&latest); err != nil {
		t.Fatalf("vue: %v", err)
	}
	if history != 3 || latest != 2 {
		t.Errorf("historique = %d (attendu 3, un INSERT par rejet), état courant = %d (attendu 2, un par joueur)", history, latest)
	}
	if st, err := os.Stat(path + ".wal"); err == nil && st.Size() > 0 {
		t.Errorf("WAL non flushé (%d octets) : le rejet n'est pas durable", st.Size())
	}

	got, err := duckdb.NewMomentVoteRepo(pdb).RejectedMoments(ctx, "JGtm")
	if err != nil {
		t.Fatalf("RejectedMoments: %v", err)
	}
	key := domain.MomentVoteKey("0edb8512", voteMoment, voteXUID)
	if _, ok := got[key]; !ok || len(got) != 1 {
		t.Errorf("moments écartés = %v ; attendu seulement %q", got, key)
	}
	none, err := duckdb.NewMomentVoteRepo(pdb).RejectedMoments(ctx, "Inconnu")
	if err != nil || len(none) != 0 {
		t.Errorf("un joueur sans rejet doit voir un ensemble vide : %v, %v", none, err)
	}
}
