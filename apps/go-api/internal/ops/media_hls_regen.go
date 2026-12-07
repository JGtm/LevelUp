package ops

// media_hls_regen.go — régénération du HLS d'un média qui en a déjà un (outil `backfill-media-hls -regen`).
//
// Le balayage [EnsurePendingHLS] ne traite que les médias sans HLS. Quand la règle d'élection des pistes audio change,
// un clip déjà converti garde l'ancien arbre : ce geste le reconstruit depuis l'original encore rangé
// (`source_path`). L'arbre neuf est construit À CÔTÉ, prouvé lisible, puis substitué ; la base n'est pas touchée
// (le chemin du master ne change pas). Un original supprimé après la conversion ne se régénère pas : il est compté
// « source absente ».

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	mediapkg "levelup/go-api/internal/media"
	platform_duckdb "levelup/go-api/internal/platform/duckdb"
)

const (
	regenSuffixNew = ".regen"
	regenSuffixOld = ".avant-regen"
)

// RegenerateHLSParams configure [RegenerateHLS].
type RegenerateHLSParams struct {
	DBPath       string // base partagée des médias (celle de EnsureHLSParams.DBPath)
	CapturesBase string // MediaCapturesBaseDir
	OnlySlug     string // un seul joueur ("" = tous)
	// Files : les médias visés par leur `file_path` (celui du master HLS, `joueur/hls/nom/master.m3u8`), ou par le
	// chemin de leur original. Vide : erreur, jamais « tout » par défaut.
	Files         []string
	DryRun        bool
	AudioRolesFor func(owner string) []string // rôles manuels d'un propriétaire, nil = mode auto
}

type hlsRegenCandidate struct{ filePath, hlsPath, sourcePath, owner string }

// RegenerateHLS reconstruit l'arbre HLS des médias visés. Stats : Transcoded = arbres régénérés, Missing = original
// absent, Failed = construction ou preuve de lecture en échec (l'ancien arbre reste en place).
func RegenerateHLS(ctx context.Context, p RegenerateHLSParams) (EnsureHLSStats, error) {
	log := slog.With("module", logModuleMedia)
	if len(p.Files) == 0 {
		return EnsureHLSStats{}, fmt.Errorf("RegenerateHLS: aucun média visé")
	}
	if !hlsSweepMu.TryLock() {
		return EnsureHLSStats{Busy: true}, nil
	}
	defer hlsSweepMu.Unlock()

	candidates, err := selectRegenCandidates(ctx, p)
	if err != nil {
		return EnsureHLSStats{}, fmt.Errorf("RegenerateHLS: sélection: %w", err)
	}
	var st EnsureHLSStats
	store := MediaPathStore{CapturesBase: p.CapturesBase}
	for _, c := range candidates {
		if ctx.Err() != nil {
			return st, ctx.Err()
		}
		regenerateOne(ctx, log, c, store, p, &st)
	}
	log.InfoContext(ctx, "hls regen: terminé", "regeneres", st.Transcoded, "source_absente", st.Missing, "echecs", st.Failed)
	return st, nil
}

// selectRegenCandidates liste les médias visés qui ont déjà un HLS et dont l'original est encore rangé.
func selectRegenCandidates(ctx context.Context, p RegenerateHLSParams) ([]hlsRegenCandidate, error) {
	var out []hlsRegenCandidate
	err := withSharedSocialDB(ctx, p.DBPath, func(db *sql.DB) error {
		q := `SELECT COALESCE(file_path, ''), COALESCE(hls_path, ''), COALESCE(source_path, ''), COALESCE(player_slug, '')
		      FROM media_files
		      WHERE kind = 'video' AND hls_path IS NOT NULL AND ` + platform_duckdb.MediaVisiblePredicate("") + ` AND (file_path IN (` + placeholders(len(p.Files)) +
			`) OR source_path IN (` + placeholders(len(p.Files)) + `))`
		args := make([]any, 0, 2*len(p.Files)+1)
		for range 2 {
			for _, f := range p.Files {
				args = append(args, filepathToSlash(f))
			}
		}
		if p.OnlySlug != "" {
			q += ` AND player_slug = ?`
			args = append(args, p.OnlySlug)
		}
		rows, err := db.QueryContext(ctx, q+` ORDER BY id`, args...)
		if err != nil {
			return err
		}
		defer rows.Close() //nolint:errcheck
		for rows.Next() {
			var c hlsRegenCandidate
			if err := rows.Scan(&c.filePath, &c.hlsPath, &c.sourcePath, &c.owner); err != nil {
				return err
			}
			out = append(out, c)
		}
		return rows.Err()
	})
	return out, err
}

func filepathToSlash(p string) string { return strings.ReplaceAll(p, `\`, "/") }

// regenerateOne reconstruit l'arbre d'un média : construction à côté, preuve de lecture, substitution.
func regenerateOne(ctx context.Context, log *slog.Logger, c hlsRegenCandidate, store MediaPathStore, p RegenerateHLSParams, st *EnsureHLSStats) {
	if c.sourcePath == "" {
		log.WarnContext(ctx, "hls regen: l'original n'est plus rangé, rien à régénérer", "file", c.filePath)
		st.Missing++
		return
	}
	src := store.ToAbs(c.sourcePath)
	if _, err := os.Stat(src); err != nil {
		log.WarnContext(ctx, "hls regen: original absent du disque", "file", c.filePath, "source", src, "err", err)
		st.Missing++
		return
	}
	outDir := filepath.Dir(store.ToAbs(c.hlsPath))
	if p.DryRun {
		log.InfoContext(ctx, "hls regen: serait régénéré", "file", c.filePath, "arbre", outDir)
		st.Transcoded++
		return
	}
	owner := c.owner
	if owner == "" {
		owner = strings.SplitN(filepath.ToSlash(c.filePath), "/", 2)[0]
	}
	var roles []string
	if p.AudioRolesFor != nil {
		roles = p.AudioRolesFor(owner)
	}
	if err := rebuildHLSTree(ctx, src, outDir, roles); err != nil {
		log.ErrorContext(ctx, "hls regen: échec, l'ancien arbre reste en place", "file", c.filePath, "err", err)
		st.Failed++
		return
	}
	log.InfoContext(ctx, "hls regen: arbre régénéré", "file", c.filePath, "arbre", outDir)
	st.Transcoded++
}

// rebuildHLSTree construit l'arbre neuf à côté de outDir, le prouve lisible, puis le substitue à l'ancien. Un échec
// avant la substitution laisse l'ancien arbre intact ; un échec pendant elle le remet en place.
func rebuildHLSTree(ctx context.Context, src, outDir string, roles []string) error {
	tmp, old := outDir+regenSuffixNew, outDir+regenSuffixOld
	for _, d := range []string{tmp, old} {
		if err := os.RemoveAll(d); err != nil {
			return fmt.Errorf("nettoyage de %s: %w", d, err)
		}
	}
	res, err := mediapkg.BuildHLS(ctx, src, tmp, mediapkg.HLSOptions{ManualAudioRoles: roles})
	if err != nil {
		_ = os.RemoveAll(tmp)
		return fmt.Errorf("construction: %w", err)
	}
	if err := mediapkg.VerifyHLSPlayable(ctx, res.MasterPath, res.AudioTracks); err != nil {
		_ = os.RemoveAll(tmp)
		return fmt.Errorf("arbre neuf illisible: %w", err)
	}
	if err := os.Rename(outDir, old); err != nil {
		_ = os.RemoveAll(tmp)
		return fmt.Errorf("mise de côté de l'ancien arbre: %w", err)
	}
	if err := os.Rename(tmp, outDir); err != nil {
		if back := os.Rename(old, outDir); back != nil {
			return fmt.Errorf("substitution: %w ; ancien arbre resté sous %s: %v", err, old, back)
		}
		_ = os.RemoveAll(tmp)
		return fmt.Errorf("substitution: %w", err)
	}
	if err := os.RemoveAll(old); err != nil {
		slog.With("module", logModuleMedia).WarnContext(ctx, "hls regen: ancien arbre non supprimé", "dir", old, "err", err)
	}
	return nil
}
