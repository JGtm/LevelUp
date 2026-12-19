package ops

// media_clip.go — UN CLIP GÉNÉRÉ DEPUIS LE REJEU 3D DEVIENT UN MÉDIA DE LA BIBLIOTHÈQUE (ADR 0046). Identité = empreinte du
// contenu (`file_hash`) : un même contenu ne crée jamais deux médias. Le média est rattaché au match (rattachement
// MANUEL : l'heure de capture d'un clip rendu après coup ne dit rien du match), au joueur propriétaire du dossier, et
// porte le moment des temps forts et le joueur dont il montre la vue ; `origin` vaut domain.MediaOriginReplay3DClip, ce
// que la galerie lit pour le symbole de pellicule.
//
// RÈGLES D'ÉCRITURE (shared_social). Même chemin que l'indexeur et l'envoi de captures : verrou `indexLock` par base,
// handle RW du cache process (`OpenReadWriteShared`, jamais un second process), INSERT de la ligne et INSERT du
// rattachement dans `media_match_associations_history` (append-only, vue `_latest`, jamais d'UPDATE ni de DELETE), puis
// CHECKPOINT dur (ADR 0021/0022 : sans lui un WAL perdu emporterait le média). La ligne est écrite EN UNE FOIS, origine
// comprise : aucune fenêtre où le clip existerait sans son origine. La lecture de la place occupée passe par
// `OpenReadForQuery` et porte le prédicat de visibilité ; la lecture du média d'un moment vit dans platform/duckdb.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability"
	platform_duckdb "levelup/go-api/internal/platform/duckdb"
)

// ClipsSubdir : le sous-dossier du dossier de captures du joueur où se rangent les clips générés. L'indexeur le parcourt
// comme le reste du dossier ; « Ouvrir le dossier » et la suppression avec Corbeille sont ceux de tout média.
const ClipsSubdir = "LevelUp clips"

// clipExt : l'extension d'un clip rangé.
const clipExt = ".mp4"

// clipReadTimeout : le temps accordé à une lecture de shared_social (place occupée).
const clipReadTimeout = 5 * time.Second

// MetricClipCheckpointFailed : le compteur expvar des CHECKPOINT qui ont échoué après le rangement d'un clip.
const MetricClipCheckpointFailed = "clips_checkpoint_failed_total"

// clipCheckpointTimeout : le temps propre du CHECKPOINT d'un clip, indépendant de la requête qui l'a lancé.
const clipCheckpointTimeout = 30 * time.Second

// checkpointClipDB : le CHECKPOINT de shared_social après le rangement d'un clip ; une variable pour que les tests le
// fassent échouer.
var checkpointClipDB = platform_duckdb.CheckpointSharedSocial

// ClipIngestOptions : ce qu'il faut pour ranger un clip.
type ClipIngestOptions struct {
	// SharedSocialDBPath : shared_social.duckdb du titre.
	SharedSocialDBPath string
	// CapturesDir : le dossier de captures du joueur ({CapturesBase}/{Gamertag}) ; CapturesBase : la racine multi-joueur
	// (vide en mode historique) ; Gamertag : le propriétaire du média.
	CapturesDir, CapturesBase, Gamertag string
	// Timezone : IANA, appliqué à l'ouverture de la base.
	Timezone string
	// TempPath : le MP4 reçu, entier ; il est déplacé dans le dossier des clips, ou supprimé si le contenu existe déjà.
	TempPath string
	// Stem : le nom du fichier sans extension.
	Stem string
	// MatchID, MomentID, XUID : le match, le moment des temps forts et le joueur dont le clip montre la vue.
	MatchID, MomentID, XUID string
	// CapturedAt : la date du clip dans la bibliothèque : l'instant du moment dans le match (ou, à défaut, la date du match).
	// Nil : le match n'a pas pu être daté, la date du rendu (celle du fichier) reste la date du clip.
	CapturedAt *time.Time
	// StartReplayMs et EndReplayMs : les bornes du moment sur l'axe du rejeu, rangées avec le clip (colonnes
	// clip_window_start_ms et clip_window_end_ms).
	StartReplayMs, EndReplayMs int64
}

// ClipIngestResult : le média qui porte le clip.
type ClipIngestResult struct {
	MediaID    int64
	StoredPath string
	SizeBytes  int64
	// ThumbnailPath : la miniature animée du média, sous la forme stockée en base ; vide quand elle n'existe pas (la passe
	// des captures a échoué, ou le média l'a perdue).
	ThumbnailPath string
	// Created : faux quand un média de même contenu existait déjà.
	Created bool
}

// IngestRenderedClip range un clip dans la bibliothèque. Idempotent : un contenu déjà présent rend le média existant,
// supprime le fichier temporaire et n'écrit rien.
func IngestRenderedClip(ctx context.Context, opts ClipIngestOptions) (ClipIngestResult, error) {
	hash, err := HashFile(opts.TempPath)
	if err != nil {
		return ClipIngestResult{}, fmt.Errorf("empreinte du clip: %w", err)
	}
	unlock := indexLock(opts.SharedSocialDBPath)
	defer unlock()
	handle, err := platform_duckdb.OpenReadWriteShared(opts.SharedSocialDBPath, SanitizeMediaTimezone(opts.Timezone))
	if err != nil {
		return ClipIngestResult{}, fmt.Errorf("ouverture DB: %w", err)
	}
	defer handle.Close()
	db := handle.SQLDb()
	if err := ensureMediaTables(ctx, db); err != nil {
		return ClipIngestResult{}, err
	}
	if known, found, err := mediaByHash(ctx, db, hash); err != nil {
		return ClipIngestResult{}, err
	} else if found {
		removeTemp(ctx, opts.TempPath)
		slog.InfoContext(ctx, "clip: contenu déjà dans la bibliothèque, aucun média créé",
			"media_id", known.MediaID, "file_path", known.StoredPath, "hash", hash)
		return known, nil
	}
	res, err := storeClipRow(ctx, db, opts, hash)
	if err != nil {
		return ClipIngestResult{}, err
	}
	// Miniature : la même passe que l'indexeur (les vidéos visibles qui n'en ont pas). Un échec n'annule pas le clip.
	store := MediaPathStore{CapturesBase: opts.CapturesBase}
	idx := MediaIndexOptions{CapturesDir: opts.CapturesDir, CapturesBase: opts.CapturesBase, Gamertag: opts.Gamertag}
	if _, errs := EnsureVideoThumbnails(ctx, db, idx, store); len(errs) > 0 {
		slog.WarnContext(ctx, "clip: miniature non générée", "media_id", res.MediaID, "errs", errs)
	}
	res.ThumbnailPath = thumbnailOf(ctx, db, res.MediaID)
	// Le média existe : le commit est fait. Un CHECKPOINT raté ne change donc pas le résultat (le clip finirait en échec
	// et sa redemande produirait un second média).
	checkpointClipMedia(ctx, handle, res)
	return res, nil
}

// checkpointClipMedia vide le WAL de shared_social après le rangement d'un clip (ADR 0021/0022). Il tourne sur un contexte
// détaché de la requête, qui a pu être annulée après le commit, avec son délai propre. Un échec se journalise (l'assistant
// central le fait aussi, avec la base) et se compte, sans rien rendre : le CHECKPOINT périodique de shared_social
// (`socialCheckpointTask`, cmd/server) reprend le WAL laissé, comme pour toute écriture isolée de la base.
func checkpointClipMedia(ctx context.Context, handle *platform_duckdb.DB, res ClipIngestResult) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), clipCheckpointTimeout)
	defer cancel()
	if err := checkpointClipDB(ctx, handle); err != nil {
		observability.IncCounter(MetricClipCheckpointFailed)
		slog.ErrorContext(ctx, "clip: CHECKPOINT raté après le rangement, le média existe ; le CHECKPOINT périodique reprendra le WAL",
			"media_id", res.MediaID, "file_path", res.StoredPath, "err", err)
	}
}

// thumbnailOf rend la miniature liée à un média, sous la forme stockée. Une lecture qui échoue se journalise et vaut « pas de
// miniature » : le clip existe et se sert sans elle.
func thumbnailOf(ctx context.Context, db *sql.DB, mediaID int64) string {
	var thumb sql.NullString
	if err := db.QueryRowContext(ctx, `SELECT thumbnail_path FROM media_files WHERE id = ?`, mediaID).Scan(&thumb); err != nil {
		slog.WarnContext(ctx, "clip: miniature du média illisible", "media_id", mediaID, "err", err)
		return ""
	}
	return thumb.String
}

// mediaByHash rend le média non supprimé de cette empreinte, s'il existe.
func mediaByHash(ctx context.Context, db *sql.DB, hash string) (ClipIngestResult, bool, error) {
	var (
		id          int64
		path, thumb sql.NullString
		size        sql.NullInt64
	)
	err := db.QueryRowContext(ctx,
		`SELECT id, file_path, source_size, thumbnail_path FROM media_files WHERE file_hash = ? AND `+
			platform_duckdb.MediaNotDeletedPredicate("")+` ORDER BY id LIMIT 1`, hash).Scan(&id, &path, &size, &thumb)
	if errors.Is(err, sql.ErrNoRows) {
		return ClipIngestResult{}, false, nil
	}
	if err != nil {
		return ClipIngestResult{}, false, fmt.Errorf("recherche du média par empreinte: %w", err)
	}
	return ClipIngestResult{MediaID: id, StoredPath: path.String, SizeBytes: size.Int64, ThumbnailPath: thumb.String}, true, nil
}

// storeClipRow déplace le MP4 dans le dossier des clips, écrit la ligne de média (origine comprise) et le
// rattachement manuel au match. Un échec de la base retire le fichier déplacé : rien ne reste sans fiche.
func storeClipRow(ctx context.Context, db *sql.DB, opts ClipIngestOptions, hash string) (ClipIngestResult, error) {
	dir := filepath.Join(opts.CapturesDir, ClipsSubdir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ClipIngestResult{}, fmt.Errorf("dossier des clips: %w", err)
	}
	dest := uniqueClipPath(dir, opts.Stem)
	if err := moveClipFile(ctx, opts.TempPath, dest); err != nil {
		return ClipIngestResult{}, fmt.Errorf("rangement du fichier du clip: %w", err)
	}
	if err := os.Chmod(dest, 0o644); err != nil {
		slog.WarnContext(ctx, "clip: chmod du fichier échoué", "dest", dest, "err", err)
	}
	res, err := insertClipRow(ctx, db, opts, hash, dest)
	if err != nil {
		if rmErr := os.Remove(dest); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
			slog.WarnContext(ctx, "clip: fichier orphelin non supprimé", "dest", dest, "err", rmErr)
		}
		return ClipIngestResult{}, err
	}
	slog.InfoContext(ctx, "clip: média créé", "media_id", res.MediaID, "file_path", res.StoredPath,
		"match_id", opts.MatchID, "moment_id", opts.MomentID, "size_bytes", res.SizeBytes)
	return res, nil
}

// insertClipRow écrit la ligne et le rattachement dans UNE transaction.
func insertClipRow(ctx context.Context, db *sql.DB, opts ClipIngestOptions, hash, dest string) (ClipIngestResult, error) {
	store := MediaPathStore{CapturesBase: opts.CapturesBase}
	stored := store.ToRel(dest, opts.Gamertag)
	if stored == "" {
		stored = dest
	}
	base := filepath.Base(dest)
	stem := base[:len(base)-len(clipExt)]
	srcSize, srcMtime := sourceStat(ctx, dest)
	duration, known := 0.0, false
	if d, err := probeVideoDuration(ctx, dest); err == nil {
		duration, known = d, true
	} else {
		slog.DebugContext(ctx, "clip: durée illisible (ffprobe)", "file", base, "err", err)
	}
	inst := clipCaptureInstant(dest, base, opts.CapturedAt)
	win := captureWindow(mediaKindVideo, inst, duration, known)
	if win.Start != nil && win.End == nil {
		// Durée illisible : la galerie lit la FIN de la fenêtre pour afficher la date ; sans elle elle retomberait sur la
		// date du match. Le clip tient alors en un point, le moment.
		win.End = win.Start
	}
	var sourceKey *string
	if inst != nil {
		sourceKey = &inst.Source.Key
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return ClipIngestResult{}, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	var id int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO media_files (
			player_slug, file_path, file_name, file_stem, file_ext, file_hash, kind,
			capture_start_utc, capture_end_utc, duration_seconds, capture_time_source,
			source_path, source_size, source_mtime_ns, origin, clip_moment_id, clip_xuid,
			clip_window_start_ms, clip_window_end_ms
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		RETURNING id`,
		opts.Gamertag, stored, base, stem, clipExt, hash, mediaKindVideo,
		win.Start, win.End, win.DurationSec, sourceKey,
		stored, srcSize, srcMtime, domain.MediaOriginReplay3DClip, opts.MomentID, opts.XUID, opts.StartReplayMs, opts.EndReplayMs,
	).Scan(&id)
	if err != nil {
		return ClipIngestResult{}, fmt.Errorf("insertion du média du clip: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO media_match_associations_history
			(media_file_id, match_id, delta_seconds, is_manual, is_active, associated_at, written_at)
		VALUES (?, ?, 0, TRUE, TRUE, CAST(now() AT TIME ZONE 'UTC' AS TIMESTAMP), CAST(now() AT TIME ZONE 'UTC' AS TIMESTAMP))`,
		id, opts.MatchID); err != nil {
		return ClipIngestResult{}, fmt.Errorf("rattachement du clip au match: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return ClipIngestResult{}, fmt.Errorf("commit du média du clip: %w", err)
	}
	return ClipIngestResult{MediaID: id, StoredPath: stored, SizeBytes: srcSize.Int64, Created: true}, nil
}

// clipCaptureInstant rend l'heure qui date un clip : celle du moment quand l'application l'a calculée (source
// captureSourceReplayClip, ancrée au début de la fenêtre du clip), sinon celle du rendu, lue comme pour tout
// fichier (le nom d'un clip ne porte jamais d'heure, c'est la date du fichier).
func clipCaptureInstant(dest, base string, capturedAt *time.Time) *captureInstant {
	if capturedAt != nil && !capturedAt.IsZero() {
		return &captureInstant{At: capturedAt.UTC(), Source: captureSourceByKey(captureSourceReplayClip)}
	}
	return resolveCaptureInstant(dest, base, nil, nil)
}

// moveClipFile déplace le MP4 reçu à sa place : un renommage (même volume : le fichier temporaire est dans le dossier de
// captures), sinon une copie puis la suppression de la source (volumes différents, dossier de réception réglé ailleurs).
// La destination n'est jamais écrasée.
func moveClipFile(ctx context.Context, src, dst string) error {
	if _, err := os.Stat(dst); err == nil {
		return fmt.Errorf("%s existe déjà", filepath.Base(dst))
	}
	if err := os.Rename(src, dst); err == nil {
		return nil
	} else {
		slog.DebugContext(ctx, "clip: renommage impossible, copie", "err", err)
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(dst)
		return err
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		_ = os.Remove(dst)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(dst)
		return err
	}
	removeTemp(ctx, src)
	return nil
}

// uniqueClipPath rend un chemin libre dans dir : stem.mp4, puis stem-2.mp4, stem-3.mp4... Un clip supprimé de la
// bibliothèque puis redemandé peut retrouver son nom ; un fichier encore présent n'est jamais écrasé.
func uniqueClipPath(dir, stem string) string {
	path := filepath.Join(dir, stem+clipExt)
	for n := 2; ; n++ {
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
			return path
		}
		path = filepath.Join(dir, stem+"-"+strconv.Itoa(n)+clipExt)
	}
}

// removeTemp supprime un fichier temporaire ; un échec se journalise.
func removeTemp(ctx context.Context, path string) {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.WarnContext(ctx, "clip: fichier temporaire non supprimé", "path", filepath.Base(path), "err", err)
	}
}

// ClipUsage : les clips générés présents dans la bibliothèque d'un titre et la place qu'ils occupent (taille relevée à
// l'indexation, `source_size`).
type ClipUsage struct {
	Count int
	Bytes int64
}

// ClipMediaUsage compte les clips générés visibles. Une base absente (aucun média encore) vaut zéro.
func ClipMediaUsage(ctx context.Context, sharedSocialDBPath string) (ClipUsage, error) {
	var u ClipUsage
	err := withSharedSocialRead(ctx, sharedSocialDBPath, func(ctx context.Context, db *sql.DB) error {
		var bytes sql.NullInt64
		if err := db.QueryRowContext(ctx,
			`SELECT COUNT(*), SUM(source_size) FROM media_files WHERE origin = ? AND `+
				platform_duckdb.MediaVisiblePredicate(""), domain.MediaOriginReplay3DClip).Scan(&u.Count, &bytes); err != nil {
			return fmt.Errorf("place occupée par les clips: %w", err)
		}
		u.Bytes = bytes.Int64
		return nil
	})
	return u, err
}

// withSharedSocialRead exécute une lecture sur shared_social sans prendre le verrou d'indexation : la lecture ne
// doit pas attendre une indexation longue. Une base absente n'est pas une erreur : la lecture n'a rien à lire.
func withSharedSocialRead(ctx context.Context, path string, fn func(ctx context.Context, db *sql.DB) error) error {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	db, release, err := platform_duckdb.OpenReadForQuery(path)
	if err != nil {
		return fmt.Errorf("ouverture de shared_social en lecture: %w", err)
	}
	defer release()
	ctx, cancel := context.WithTimeout(ctx, clipReadTimeout)
	defer cancel()
	return fn(ctx, db)
}
