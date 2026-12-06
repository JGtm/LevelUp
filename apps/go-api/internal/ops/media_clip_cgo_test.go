//go:build cgo

package ops

// media_clip_cgo_test.go — le MP4 d'un clip généré devient UN média de la bibliothèque : créé une seule fois pour une même
// empreinte, rattaché au match, au joueur et au moment, marqué comme clip généré depuis le rejeu 3D. Bases temporaires
// sous t.TempDir() : aucune base réelle.

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"levelup/go-api/internal/observability"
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

// Un média supprimé par l'utilisateur ne compte plus dans la place occupée par les clips.
func TestClipMedia_Usage(t *testing.T) {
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
	e.query(t, func(db *sql.DB) {
		if _, err := db.Exec(`UPDATE media_files SET status = 'deleted' WHERE id = ?`, a.MediaID); err != nil {
			t.Fatal(err)
		}
	})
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

// Un CHECKPOINT qui échoue après le commit ne change pas le résultat : le média existe, le clip est rangé. L'échec est
// compté, et le CHECKPOINT se fait sur un contexte détaché de la requête (annulée entre-temps) avec son propre délai.
// Le CHECKPOINT périodique de shared_social reprend le WAL laissé (ADR 0021/0022).
func TestIngestRenderedClip_CheckpointEnEchecLeMediaExiste(t *testing.T) {
	e := newClipEnv(t)
	parent, cancelParent := context.WithCancel(context.Background())
	defer cancelParent()
	var sawCtxErr error
	var sawDeadline bool
	orig := checkpointClipDB
	checkpointClipDB = func(ctx context.Context, _ *platform_duckdb.DB) error {
		cancelParent() // la requête est annulée avant le CHECKPOINT
		sawCtxErr = ctx.Err()
		_, sawDeadline = ctx.Deadline()
		return errors.New("disque plein")
	}
	t.Cleanup(func() { checkpointClipDB = orig })
	before := observability.LoadCounter(MetricClipCheckpointFailed)

	res, err := IngestRenderedClip(parent, e.opts(e.temp(t, "clip checkpoint"), "clip-ckpt"))
	if err != nil {
		t.Fatalf("le média est créé : le CHECKPOINT raté ne doit pas faire échouer le rangement : %v", err)
	}
	if !res.Created || res.MediaID == 0 {
		t.Fatalf("résultat = %+v", res)
	}
	if sawCtxErr != nil || !sawDeadline {
		t.Errorf("le CHECKPOINT doit tourner sur un contexte détaché avec son délai : err = %v, délai = %v", sawCtxErr, sawDeadline)
	}
	if got := observability.LoadCounter(MetricClipCheckpointFailed); got != before+1 {
		t.Errorf("compteur = %d, attendu %d", got, before+1)
	}
	if _, err := os.Stat(filepath.Join(e.capDir, ClipsSubdir, "clip-ckpt.mp4")); err != nil {
		t.Errorf("le MP4 doit être rangé : %v", err)
	}
	checkpointClipDB = orig
	e.query(t, func(db *sql.DB) {
		var n int
		if err := db.QueryRow(`SELECT count(*) FROM media_files WHERE id = ?`, res.MediaID).Scan(&n); err != nil || n != 1 {
			t.Errorf("%d médias (err %v), attendu 1", n, err)
		}
	})
	// La redemande du même contenu ne crée pas un second média.
	again, err := IngestRenderedClip(context.Background(), e.opts(e.temp(t, "clip checkpoint"), "clip-ckpt-2"))
	if err != nil || again.Created || again.MediaID != res.MediaID {
		t.Errorf("redemande = %+v, %v ; attendu le média %d sans création", again, err, res.MediaID)
	}
}

// Un clip rendu aujourd'hui pour un match d'il y a trois semaines porte la date de son moment, pas celle du rendu : c'est
// elle que la galerie trie (début) et affiche (fin). La source de la date est marquée, donc ni le recalcul des heures de
// capture ni un passage de l'indexeur ne la réécrivent d'après la date du fichier.
func TestIngestRenderedClip_DateDuMomentEtNonDuRendu(t *testing.T) {
	e := newClipEnv(t)
	moment := time.Now().UTC().Add(-21 * 24 * time.Hour).Truncate(time.Second)
	opts := e.opts(e.temp(t, "clip d'un vieux match"), "clip-vieux-match")
	opts.CapturedAt = &moment
	res, err := IngestRenderedClip(context.Background(), opts)
	if err != nil {
		t.Fatalf("IngestRenderedClip: %v", err)
	}
	check := func(when string) {
		t.Helper()
		e.query(t, func(db *sql.DB) {
			var start, end sql.NullTime
			var source sql.NullString
			if err := db.QueryRow(`SELECT capture_start_utc, capture_end_utc, capture_time_source FROM media_files WHERE id = ?`,
				res.MediaID).Scan(&start, &end, &source); err != nil {
				t.Fatal(err)
			}
			if !start.Valid || !start.Time.UTC().Equal(moment) {
				t.Errorf("%s : début = %v, attendu l'instant du moment %v", when, start.Time.UTC(), moment)
			}
			if !end.Valid || end.Time.UTC().Before(moment) || end.Time.UTC().After(moment.Add(time.Hour)) {
				t.Errorf("%s : fin = %v, attendue à partir de %v (jamais la date du rendu)", when, end.Time.UTC(), moment)
			}
			if source.String != captureSourceReplayClip {
				t.Errorf("%s : source = %q, attendue %q", when, source.String, captureSourceReplayClip)
			}
		})
	}
	check("à l'insertion")
	if _, err := IndexMedia(context.Background(), MediaIndexOptions{
		SharedSocialDBPath: e.social, CapturesDir: e.capDir, CapturesBase: e.capBase, Gamertag: clipTestPlayer,
		Timezone: "Europe/Paris",
	}); err != nil {
		t.Fatalf("IndexMedia: %v", err)
	}
	check("après indexation")
}

// Sans date de moment (match absent du registre), le clip garde la date du rendu : la fenêtre se lit comme avant.
func TestIngestRenderedClip_SansDateDeMomentGardeLeRendu(t *testing.T) {
	e := newClipEnv(t)
	before := time.Now().UTC().Add(-time.Minute)
	res, err := IngestRenderedClip(context.Background(), e.opts(e.temp(t, "clip sans date"), "clip-sans-date"))
	if err != nil {
		t.Fatal(err)
	}
	e.query(t, func(db *sql.DB) {
		var start sql.NullTime
		var source sql.NullString
		if err := db.QueryRow(`SELECT capture_start_utc, capture_time_source FROM media_files WHERE id = ?`, res.MediaID).Scan(&start, &source); err != nil {
			t.Fatal(err)
		}
		if !start.Valid || start.Time.Before(before) {
			t.Errorf("début = %v, attendu la date du rendu (après %v)", start.Time, before)
		}
		if source.String != captureSourceFileDate {
			t.Errorf("source = %q, attendue %q", source.String, captureSourceFileDate)
		}
	})
}

// La miniature du clip est rendue avec le média : la passe des captures la lie à la fiche, le résultat en porte le chemin
// stocké, et le second rangement du même contenu (aucun média créé) le rend aussi.
func TestIngestRenderedClip_RendLaMiniature(t *testing.T) {
	e := newClipEnv(t)
	stem := "LevelUp-clip-" + clipTestMoment
	thumbs := filepath.Join(e.capDir, "thumbs")
	if err := os.MkdirAll(thumbs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(thumbs, stem+".webp"), []byte("RIFFxxxxWEBP"), 0o644); err != nil {
		t.Fatal(err)
	}
	first, err := IngestRenderedClip(context.Background(), e.opts(e.temp(t, "avec miniature"), stem))
	if err != nil {
		t.Fatal(err)
	}
	want := clipTestPlayer + "/thumbs/" + stem + ".webp"
	if first.ThumbnailPath != want {
		t.Errorf("miniature = %q, attendu %q", first.ThumbnailPath, want)
	}
	second, err := IngestRenderedClip(context.Background(), e.opts(e.temp(t, "avec miniature"), "autre-nom"))
	if err != nil {
		t.Fatal(err)
	}
	if second.Created || second.ThumbnailPath != want {
		t.Errorf("second = %+v, attendu la même miniature sans création", second)
	}
}
