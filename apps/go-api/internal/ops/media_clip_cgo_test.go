//go:build cgo

package ops

// media_clip_cgo_test.go — le MP4 d'un clip généré devient UN média de la bibliothèque : créé une seule fois pour une même
// empreinte, rattaché au match, au joueur et au moment, marqué comme clip généré depuis le rejeu 3D. Bases temporaires
// sous t.TempDir() : aucune base réelle.

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	platform_duckdb "levelup/go-api/internal/platform/duckdb"
)

const (
	clipTestPlayer = "spartan"
	clipTestMatch  = "0edb8512-1111-4222-8333-444455556666"
	clipTestMoment = "aabbccdd00112233"
	clipTestXUID   = "2533274800000001"
)

// clipEnv : un dossier de captures, une base partagée temporaire et un MP4 factice.
type clipEnv struct {
	dir, social, capBase, capDir string
}

func newClipEnv(t *testing.T) *clipEnv {
	t.Helper()
	dir := t.TempDir()
	e := &clipEnv{dir: dir, social: filepath.Join(dir, "shared_social.duckdb"), capBase: filepath.Join(dir, "captures")}
	e.capDir = filepath.Join(e.capBase, clipTestPlayer)
	if err := os.MkdirAll(e.capDir, 0o755); err != nil {
		t.Fatal(err)
	}
	return e
}

// temp écrit un MP4 factice (taille de boîte puis `ftyp`) dans le dossier des captures, comme la réception.
func (e *clipEnv) temp(t *testing.T, payload string) string {
	t.Helper()
	f, err := os.CreateTemp(e.capDir, ".upload-clip-*.part")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("\x00\x00\x00\x18ftypisom" + payload); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return f.Name()
}

func (e *clipEnv) opts(tmp, stem string) ClipIngestOptions {
	return ClipIngestOptions{
		SharedSocialDBPath: e.social, CapturesDir: e.capDir, CapturesBase: e.capBase, Gamertag: clipTestPlayer,
		Timezone: "Europe/Paris", TempPath: tmp, Stem: stem, MatchID: clipTestMatch, MomentID: clipTestMoment, XUID: clipTestXUID,
	}
}

// query ouvre la base (cache du processus) pour une assertion.
func (e *clipEnv) query(t *testing.T, fn func(db *sql.DB)) {
	t.Helper()
	h, err := platform_duckdb.OpenReadWriteShared(e.social)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	fn(h.SQLDb())
}

func TestIngestRenderedClip_CreeLeMediaEtLeRattache(t *testing.T) {
	e := newClipEnv(t)
	tmp := e.temp(t, "contenu du clip")
	res, err := IngestRenderedClip(context.Background(), e.opts(tmp, "LevelUp-clip-"+clipTestMoment))
	if err != nil {
		t.Fatalf("IngestRenderedClip: %v", err)
	}
	if !res.Created || res.MediaID == 0 || res.SizeBytes <= 0 {
		t.Fatalf("résultat = %+v", res)
	}
	if want := clipTestPlayer + "/" + ClipsSubdir + "/LevelUp-clip-" + clipTestMoment + ".mp4"; res.StoredPath != want {
		t.Errorf("chemin stocké = %q, attendu %q", res.StoredPath, want)
	}
	if _, err := os.Stat(tmp); !os.IsNotExist(err) {
		t.Errorf("le fichier temporaire doit avoir été déplacé : %v", err)
	}
	if _, err := os.Stat(filepath.Join(e.capDir, ClipsSubdir, "LevelUp-clip-"+clipTestMoment+".mp4")); err != nil {
		t.Errorf("le MP4 doit être dans le dossier des clips : %v", err)
	}
	e.query(t, func(db *sql.DB) {
		var player, origin, moment, xuid, kind, hash string
		var src sql.NullString
		err := db.QueryRow(`SELECT player_slug, origin, clip_moment_id, clip_xuid, kind, file_hash, source_path FROM media_files WHERE id = ?`,
			res.MediaID).Scan(&player, &origin, &moment, &xuid, &kind, &hash, &src)
		if err != nil {
			t.Fatal(err)
		}
		if player != clipTestPlayer || origin != "replay_3d_clip" || moment != clipTestMoment || xuid != clipTestXUID || kind != "video" || hash == "" {
			t.Errorf("ligne = %s %s %s %s %s %s", player, origin, moment, xuid, kind, hash)
		}
		if src.String != res.StoredPath {
			t.Errorf("source_path = %q : le clip est son propre original", src.String)
		}
		var match string
		var manual bool
		if err := db.QueryRow(`SELECT match_id, is_manual FROM media_match_associations_latest WHERE media_file_id = ?`, res.MediaID).Scan(&match, &manual); err != nil {
			t.Fatalf("rattachement : %v", err)
		}
		if match != clipTestMatch || !manual {
			t.Errorf("rattachement = %s manuel=%v, attendu %s manuel", match, manual, clipTestMatch)
		}
	})
	// CHECKPOINT : aucun WAL en attente (ADR 0021).
	if info, err := os.Stat(e.social + ".wal"); err == nil && info.Size() > 0 {
		t.Errorf("WAL non vidé après le rangement : %d octets", info.Size())
	}
}

// Un même contenu, rangé deux fois, ne crée qu'un média : le second appel rend le premier et supprime son fichier temporaire.
func TestIngestRenderedClip_MemeEmpreinteUnSeulMedia(t *testing.T) {
	e := newClipEnv(t)
	first, err := IngestRenderedClip(context.Background(), e.opts(e.temp(t, "identique"), "clip-a"))
	if err != nil {
		t.Fatal(err)
	}
	tmp2 := e.temp(t, "identique")
	second, err := IngestRenderedClip(context.Background(), e.opts(tmp2, "clip-b"))
	if err != nil {
		t.Fatal(err)
	}
	if second.Created || second.MediaID != first.MediaID || second.StoredPath != first.StoredPath {
		t.Errorf("second = %+v, attendu le média %+v sans création", second, first)
	}
	if _, err := os.Stat(tmp2); !os.IsNotExist(err) {
		t.Errorf("le temporaire du doublon doit être supprimé : %v", err)
	}
	entries, _ := os.ReadDir(filepath.Join(e.capDir, ClipsSubdir))
	if len(entries) != 1 {
		t.Errorf("%d fichiers dans le dossier des clips, attendu 1", len(entries))
	}
	e.query(t, func(db *sql.DB) {
		var n int
		if err := db.QueryRow(`SELECT count(*) FROM media_files`).Scan(&n); err != nil || n != 1 {
			t.Errorf("%d médias (err %v), attendu 1", n, err)
		}
		if err := db.QueryRow(`SELECT count(*) FROM media_match_associations_history`).Scan(&n); err != nil || n != 1 {
			t.Errorf("%d rattachements (err %v), attendu 1", n, err)
		}
	})
}

// Un nom déjà pris par un autre contenu n'est jamais écrasé : le nouveau clip prend un suffixe.
func TestIngestRenderedClip_NomPrisNEstJamaisEcrase(t *testing.T) {
	e := newClipEnv(t)
	a, err := IngestRenderedClip(context.Background(), e.opts(e.temp(t, "contenu A"), "meme-nom"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := IngestRenderedClip(context.Background(), e.opts(e.temp(t, "contenu B"), "meme-nom"))
	if err != nil {
		t.Fatal(err)
	}
	if a.MediaID == b.MediaID || a.StoredPath == b.StoredPath || !strings.HasSuffix(b.StoredPath, "meme-nom-2.mp4") {
		t.Errorf("a = %+v, b = %+v", a, b)
	}
}

// Un média supprimé par l'utilisateur ne compte plus : le même contenu se range à nouveau (nouvelle fiche), et la place
// occupée et la présence suivent.
func TestClipMedia_UsageEtPresence(t *testing.T) {
	e := newClipEnv(t)
	ctx := context.Background()
	if u, err := ClipMediaUsage(ctx, e.social); err != nil || u.Count != 0 || u.Bytes != 0 {
		t.Fatalf("base absente : %+v, %v ; attendu zéro", u, err)
	}
	a, err := IngestRenderedClip(ctx, e.opts(e.temp(t, "premier clip"), "clip-1"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := IngestRenderedClip(ctx, e.opts(e.temp(t, "second clip plus long"), "clip-2"))
	if err != nil {
		t.Fatal(err)
	}
	// Un média déposé par l'utilisateur ne compte pas comme un clip.
	e.query(t, func(db *sql.DB) {
		if _, err := db.Exec(`INSERT INTO media_files (player_slug, file_path, file_name, kind, file_hash, source_size)
			VALUES (?, 'spartan/autre.mp4', 'autre.mp4', 'video', 'zz', 999999)`, clipTestPlayer); err != nil {
			t.Fatal(err)
		}
	})
	u, err := ClipMediaUsage(ctx, e.social)
	if err != nil || u.Count != 2 || u.Bytes != a.SizeBytes+b.SizeBytes {
		t.Fatalf("usage = %+v, %v ; attendu 2 clips et %d octets", u, err, a.SizeBytes+b.SizeBytes)
	}
	if ok, err := ClipMediaPresent(ctx, e.social, a.StoredPath); err != nil || !ok {
		t.Fatalf("présence = %v, %v", ok, err)
	}
	e.query(t, func(db *sql.DB) {
		if _, err := db.Exec(`UPDATE media_files SET status = 'deleted' WHERE id = ?`, a.MediaID); err != nil {
			t.Fatal(err)
		}
	})
	if ok, _ := ClipMediaPresent(ctx, e.social, a.StoredPath); ok {
		t.Errorf("un média supprimé n'est plus présent")
	}
	if u, _ := ClipMediaUsage(ctx, e.social); u.Count != 1 || u.Bytes != b.SizeBytes {
		t.Errorf("usage après suppression = %+v", u)
	}
}

// L'indexeur ne touche pas un clip déjà rangé : un passage complet ne crée ni doublon, ni second rattachement, et laisse
// l'origine intacte.
func TestIngestRenderedClip_IndexMediaLeLaisseIntact(t *testing.T) {
	e := newClipEnv(t)
	res, err := IngestRenderedClip(context.Background(), e.opts(e.temp(t, "clip stable"), "clip-stable"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := IndexMedia(context.Background(), MediaIndexOptions{
		SharedSocialDBPath: e.social, CapturesDir: e.capDir, CapturesBase: e.capBase, Gamertag: clipTestPlayer,
		Timezone: "Europe/Paris",
	}); err != nil {
		t.Fatalf("IndexMedia: %v", err)
	}
	e.query(t, func(db *sql.DB) {
		var n int
		if err := db.QueryRow(`SELECT count(*) FROM media_files`).Scan(&n); err != nil || n != 1 {
			t.Errorf("%d médias après indexation, attendu 1 (err %v)", n, err)
		}
		var origin sql.NullString
		if err := db.QueryRow(`SELECT origin FROM media_files WHERE id = ?`, res.MediaID).Scan(&origin); err != nil || origin.String != "replay_3d_clip" {
			t.Errorf("origine = %q (err %v)", origin.String, err)
		}
		var match string
		if err := db.QueryRow(`SELECT match_id FROM media_match_associations_latest WHERE media_file_id = ?`, res.MediaID).Scan(&match); err != nil || match != clipTestMatch {
			t.Errorf("le rattachement manuel doit rester : %q (err %v)", match, err)
		}
	})
}
