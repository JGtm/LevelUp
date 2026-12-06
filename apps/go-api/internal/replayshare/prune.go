package replayshare

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
)

// Entry est un dossier d'empreinte d'un titre dans le dossier partagé.
type Entry struct {
	Title       string
	Fingerprint string
	Dir         string
	Files       int
	Bytes       int64
}

// ErrCurrentFingerprint : une suppression visait l'empreinte courante, refusée sans condition.
var ErrCurrentFingerprint = errors.New("replayshare: l'empreinte courante ne se supprime jamais")

// Scan liste les dossiers d'empreinte de root (<titre>/<empreinte>) autres que current, avec leur
// taille. Un dossier dont le nom n'a pas la forme d'une empreinte n'est jamais listé. Une racine
// absente donne une liste vide.
func Scan(ctx context.Context, root, current string) ([]Entry, error) {
	titles, err := os.ReadDir(root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("replayshare: lecture de %s: %w", root, err)
	}
	var out []Entry
	for _, t := range titles {
		if !t.IsDir() {
			continue
		}
		found, err := scanTitle(ctx, root, t.Name(), current)
		if err != nil {
			return nil, err
		}
		out = append(out, found...)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Dir < out[j].Dir })
	return out, nil
}

func scanTitle(ctx context.Context, root, title, current string) ([]Entry, error) {
	subs, err := os.ReadDir(filepath.Join(root, title))
	if err != nil {
		return nil, fmt.Errorf("replayshare: lecture du titre %s: %w", title, err)
	}
	var out []Entry
	for _, s := range subs {
		if !s.IsDir() || !IsFingerprintDir(s.Name()) || s.Name() == current {
			continue
		}
		e := Entry{Title: title, Fingerprint: s.Name(), Dir: filepath.Join(root, title, s.Name())}
		if err := measure(ctx, &e); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

// measure compte les fichiers et les octets d'un dossier d'empreinte.
func measure(ctx context.Context, e *Entry) error {
	return filepath.WalkDir(e.Dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			slog.WarnContext(ctx, "replayshare: mesure interrompue", "dir", e.Dir, "err", err)
			return err
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if d.IsDir() {
			return nil
		}
		info, infoErr := d.Info()
		if infoErr != nil {
			slog.WarnContext(ctx, "replayshare: fichier illisible", "dir", e.Dir, "err", infoErr)
			return infoErr
		}
		e.Files++
		e.Bytes += info.Size()
		return nil
	})
}

// Remove supprime les dossiers listés. Refuse l'empreinte courante et tout dossier hors de root.
// S'arrête à la première erreur ; rend le nombre de dossiers supprimés.
func Remove(ctx context.Context, root, current string, entries []Entry) (int, error) {
	done := 0
	for _, e := range entries {
		if e.Fingerprint == current {
			return done, ErrCurrentFingerprint
		}
		if filepath.Dir(filepath.Dir(e.Dir)) != filepath.Clean(root) || !IsFingerprintDir(filepath.Base(e.Dir)) {
			return done, fmt.Errorf("replayshare: %s n'est pas un dossier d'empreinte de %s", e.Dir, root)
		}
		if err := os.RemoveAll(e.Dir); err != nil {
			slog.ErrorContext(ctx, "replayshare: suppression impossible", "dir", e.Dir, "err", err)
			return done, fmt.Errorf("replayshare: suppression de %s: %w", e.Dir, err)
		}
		slog.InfoContext(ctx, "replayshare: ancienne empreinte supprimée", "dir", e.Dir, "bytes", e.Bytes)
		done++
	}
	return done, nil
}
