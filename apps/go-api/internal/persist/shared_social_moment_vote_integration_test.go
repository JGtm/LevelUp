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
	db, pdb := openVoteDB(t)
	path := db.Path()
	if _, err := db.SQLDb().Exec("CHECKPOINT"); err != nil {
		t.Fatalf("checkpoint du schéma: %v", err)
	}

	repo := duckdb.NewMediaRepo(pdb)
	ctx := context.Background()
	vote := domain.MomentVote{
		VoterSlug: "JGtm", MatchID: voteMatch, MomentID: voteMoment, XUID: voteXUID,
		Vote: domain.MomentVoteNul,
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
	if _, ok := got.Exact[key]; !ok || got.Len() != 1 {
		t.Errorf("moments écartés = %v ; attendu seulement %q", got, key)
	}
	none, err := duckdb.NewMomentVoteRepo(pdb).RejectedMoments(ctx, "Inconnu")
	if err != nil || none.Len() != 0 {
		t.Errorf("un joueur sans rejet doit voir un ensemble vide : %v, %v", none, err)
	}
}

// openVoteDB ouvre une shared_social réelle (schéma des migrations) avec les colonnes des clips.
func openVoteDB(t *testing.T) (*duckdb.DB, *duckdb.PlayerDB) {
	t.Helper()
	db, err := duckdb.OpenReadWriteShared(filepath.Join(t.TempDir(), "shared_social.duckdb"), "")
	if err != nil {
		t.Fatalf("OpenReadWriteShared: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := migration.RunForDB(db.SQLDb(), migration.TargetSharedSocial); err != nil {
		t.Fatalf("migrations de shared_social: %v", err)
	}
	for _, stmt := range []string{
		`CREATE SEQUENCE IF NOT EXISTS media_files_id_seq START 1`,
		`CREATE TABLE IF NOT EXISTS media_files (
			id INTEGER PRIMARY KEY DEFAULT nextval('media_files_id_seq'),
			player_slug VARCHAR, file_path VARCHAR, file_name VARCHAR, kind VARCHAR, status VARCHAR,
			origin VARCHAR, clip_moment_id VARCHAR, clip_xuid VARCHAR)`,
		`ALTER TABLE media_files ADD COLUMN IF NOT EXISTS origin VARCHAR`,
		`ALTER TABLE media_files ADD COLUMN IF NOT EXISTS clip_moment_id VARCHAR`,
		`ALTER TABLE media_files ADD COLUMN IF NOT EXISTS clip_xuid VARCHAR`,
	} {
		if _, err := db.SQLDb().Exec(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	pdb := &duckdb.PlayerDB{SharedSocial: db, Gamertag: "Spartan 7", SocialPersister: NewSharedSocialPersister(db.SQLDb())}
	return db, pdb
}

// voteClipSeq numérote les clips des tests : l'id est donné, jamais calculé par la base.
var voteClipSeq int64

func nextVoteClipID() int64 { voteClipSeq++; return voteClipSeq }

// seedVoteClip range un clip de ce moment pour ce joueur et rend son id.
func seedVoteClip(t *testing.T, db *duckdb.DB, owner, path string) int64 {
	t.Helper()
	var id int64
	// Id explicite : selon les migrations jouées, media_files peut déjà exister sans valeur par défaut sur son id.
	if err := db.SQLDb().QueryRow(`
		INSERT INTO media_files (id, player_slug, file_path, file_name, kind, origin, clip_moment_id, clip_xuid)
		VALUES (?, ?, ?, ?, 'video', ?, ?, ?) RETURNING id`,
		nextVoteClipID(), owner, path, filepath.Base(path), domain.MediaOriginReplay3DClip, voteMoment, voteXUID).Scan(&id); err != nil {
		t.Fatalf("clip: %v", err)
	}
	if _, err := db.SQLDb().Exec(`
		INSERT INTO media_match_associations_history (media_file_id, match_id, delta_seconds, is_manual, is_active)
		VALUES (?, ?, 0, TRUE, TRUE)`, id, voteMatch); err != nil {
		t.Fatalf("rattachement: %v", err)
	}
	return id
}

// Refaire un clip d'un moment écarté le rend à la liste : un clip vivant du moment prime sur le rejet ; supprimé, il
// redevient écarté.
func TestMomentVote_UnClipVivantRendLeMoment(t *testing.T) {
	db, pdb := openVoteDB(t)
	ctx := context.Background()
	old := seedVoteClip(t, db, "Spartan 7", "Spartan 7/clips/a.mp4")
	if _, err := db.SQLDb().Exec(`UPDATE media_files SET status = ? WHERE id = ?`, domain.MediaStatusDeleted, old); err != nil {
		t.Fatal(err)
	}
	vote := domain.MomentVote{VoterSlug: "Spartan 7", MatchID: voteMatch, MomentID: voteMoment, XUID: voteXUID, Vote: domain.MomentVoteNul}
	if err := duckdb.NewMediaRepo(pdb).RejectClipMoment(ctx, vote); err != nil {
		t.Fatal(err)
	}
	repo := duckdb.NewMomentVoteRepo(pdb)
	got, err := repo.RejectedMoments(ctx, "Spartan 7")
	if err != nil || got.Len() != 1 {
		t.Fatalf("moment écarté attendu : %v, %v", got, err)
	}
	fresh := seedVoteClip(t, db, "Spartan 7", "Spartan 7/clips/b.mp4")
	got, err = repo.RejectedMoments(ctx, "Spartan 7")
	if err != nil || got.Len() != 0 {
		t.Errorf("un clip refait doit rendre le moment à la liste : %v, %v", got, err)
	}
	if _, err := db.SQLDb().Exec(`UPDATE media_files SET status = ? WHERE id = ?`, domain.MediaStatusDeleted, fresh); err != nil {
		t.Fatal(err)
	}
	if got, err = repo.RejectedMoments(ctx, "Spartan 7"); err != nil || got.Len() != 1 {
		t.Errorf("le clip refait supprimé, le moment redevient écarté : %v, %v", got, err)
	}
}

// Le joueur écrit (propriétaire du média) et le joueur lu (gamertag actif) se rejoignent quelles que soient la casse et les
// espaces de bord.
func TestMomentVote_LeJoueurEcritEstLeJoueurLu(t *testing.T) {
	_, pdb := openVoteDB(t)
	ctx := context.Background()
	vote := domain.MomentVote{VoterSlug: "Spartan 7", MatchID: voteMatch, MomentID: voteMoment, XUID: voteXUID, Vote: domain.MomentVoteNul}
	if err := duckdb.NewMediaRepo(pdb).RejectClipMoment(ctx, vote); err != nil {
		t.Fatal(err)
	}
	for _, lu := range []string{"Spartan 7", "spartan 7", "  SPARTAN 7 "} {
		got, err := duckdb.NewMomentVoteRepo(pdb).RejectedMoments(ctx, lu)
		if err != nil || got.Len() != 1 {
			t.Errorf("lecture sous %q : %v, %v", lu, got, err)
		}
	}
	if got, _ := duckdb.NewMomentVoteRepo(pdb).RejectedMoments(ctx, "Spartan 8"); got.Len() != 0 {
		t.Errorf("un autre joueur ne voit pas ce rejet : %v", got)
	}
}

// La fenêtre du moment écarté est rangée avec son rejet (INSERT seul) et relue par la vue `_latest` : fenêtre et identité
// pour un rejet récent, identité seule pour un rejet rangé avant la fenêtre (colonnes nulles).
func TestMomentVote_FenetreRangeeAvecLeRejet(t *testing.T) {
	db, pdb := openVoteDB(t)
	ctx := context.Background()
	repo := duckdb.NewMediaRepo(pdb)
	if err := repo.RejectClipMoment(ctx, domain.MomentVote{
		VoterSlug: "Spartan 7", MatchID: voteMatch, MomentID: voteMoment, XUID: voteXUID, Vote: domain.MomentVoteNul,
		HasWindow: true, WindowStartMs: 6_000, WindowEndMs: 8_000,
	}); err != nil {
		t.Fatalf("RejectClipMoment: %v", err)
	}
	if _, err := db.SQLDb().Exec(`INSERT INTO highlight_moment_votes_history (voter_slug, match_id, moment_id, xuid, vote)
		VALUES ('spartan 7', ?, 'ancien-rejet', ?, 'nul')`, voteMatch, voteXUID); err != nil {
		t.Fatalf("rejet d'avant la fenêtre: %v", err)
	}
	got, err := duckdb.NewMomentVoteRepo(pdb).RejectedMoments(ctx, "Spartan 7")
	if err != nil {
		t.Fatalf("RejectedMoments: %v", err)
	}
	if got.Len() != 2 {
		t.Fatalf("deux moments écartés attendus : %+v", got)
	}
	if len(got.Windows) != 1 {
		t.Fatalf("une seule fenêtre attendue (l'ancien rejet n'en a pas) : %+v", got.Windows)
	}
	w := got.Windows[0]
	if w.ShortMatchID != "0edb8512" || w.XUID != voteXUID || w.StartMs != 6_000 || w.EndMs != 8_000 {
		t.Errorf("fenêtre = %+v", w)
	}
	// Une autre identité dont l'ancre tombe dans la fenêtre est écartée ; l'ancien rejet n'écarte que son identité.
	anchor := int64(7_000)
	if !got.Rejects("0edb8512", "identite-apres-revision", voteXUID, &anchor) {
		t.Error("le moment dont l'ancre tombe dans la fenêtre doit rester écarté")
	}
	if got.Rejects("0edb8512", "identite-apres-revision", "autre-joueur", &anchor) {
		t.Error("la fenêtre ne vaut que pour le joueur du moment")
	}
	if !got.Rejects("0edb8512", "ancien-rejet", voteXUID, nil) {
		t.Error("l'ancien rejet garde la règle de l'identité exacte")
	}
}

// Les rejets de TOUS les joueurs, pour le calibrage du détecteur : l'état courant par la vue `_latest` (un rejet
// ré-écrit avec une fenêtre ne compte qu'une fois, avec la fenêtre la plus récente), un clip vivant du même moment
// l'annule, et la base est ouverte comme le fait le serveur (lecture seule, sans écrire).
func TestMomentVote_RejectionsLitLaVueLatestDeTousLesJoueurs(t *testing.T) {
	db, pdb := openVoteDB(t)
	ctx := context.Background()
	repo := duckdb.NewMediaRepo(pdb)
	reject := func(voter, moment string, window bool, start, end int64) {
		t.Helper()
		if err := repo.RejectClipMoment(ctx, domain.MomentVote{
			VoterSlug: voter, MatchID: voteMatch, MomentID: moment, XUID: voteXUID, Vote: domain.MomentVoteNul,
			HasWindow: window, WindowStartMs: start, WindowEndMs: end,
		}); err != nil {
			t.Fatalf("RejectClipMoment: %v", err)
		}
	}
	reject("Spartan 7", "m-sans-fenetre", false, 0, 0)
	reject("Spartan 7", "m-refait", false, 0, 0)
	reject("Spartan 7", "m-refait", true, 6_000, 8_000) // même moment réécrit : une seule ligne courante
	reject("Autre", "m-autre", true, 1_000, 2_000)
	// Un moment dont un clip vivant existe n'est pas un rejet courant.
	reject("Spartan 7", voteMoment, true, 3_000, 4_000)
	seedVoteClip(t, db, "Spartan 7", "Spartan 7/clips/a.mp4")
	if _, err := db.SQLDb().Exec("CHECKPOINT"); err != nil {
		t.Fatal(err)
	}

	got, err := duckdb.NewMomentVoteRepoAt(db.Path()).Rejections(ctx)
	if err != nil {
		t.Fatalf("Rejections: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("3 rejets courants attendus (sans fenêtre, refait, autre joueur) : %+v", got)
	}
	byMoment := map[string]domain.MomentVote{}
	for _, v := range got {
		byMoment[v.MomentID] = v
	}
	if v := byMoment["m-refait"]; !v.HasWindow || v.WindowStartMs != 6_000 || v.WindowEndMs != 8_000 {
		t.Errorf("le rejet réécrit garde la fenêtre la plus récente : %+v", v)
	}
	if v := byMoment["m-sans-fenetre"]; v.HasWindow || v.MatchID != voteMatch || v.XUID != voteXUID {
		t.Errorf("rejet sans fenêtre : %+v", v)
	}
	if _, ok := byMoment["m-autre"]; !ok {
		t.Error("le rejet d'un autre joueur est lu aussi")
	}
	if _, ok := byMoment[voteMoment]; ok {
		t.Error("un clip vivant du même moment annule le rejet")
	}
}
