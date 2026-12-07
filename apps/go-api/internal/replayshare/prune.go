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
	"time"
)

// Entry est un dossier d'empreinte d'un titre dans le dossier partagé.
type Entry struct {
	Title       string
	Fingerprint string
	Dir         string
	Files       int
	Bytes       int64
	// Latest : date de dernière écriture d'un fichier du dossier (zéro si le dossier est vide).
	Latest time.Time
	// Newer : le dossier a été écrit après le dernier fichier de l'empreinte de ce serveur, ou cette
	// empreinte n'existe pas encore : un autre serveur l'utilise peut-être. Remove le garde sauf demande.
	Newer bool
}

// ErrCurrentFingerprint : une suppression visait l'empreinte courante, refusée sans condition.
var ErrCurrentFingerprint = errors.New("replayshare: l'empreinte courante ne se supprime jamais")

// Scan liste les dossiers d'empreinte de root (<titre>/<empreinte>) autres que current, avec leur
// taille et leur date de dernière écriture, du plus ancien au plus récent. Un dossier dont le nom
// n'a pas la forme d'une empreinte n'est jamais listé. Une racine absente donne une liste vide.
func Scan(ctx context.Context, root, current string) ([]Entry, error) {
	titles, err := os.ReadDir(root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("replayshare: lecture de %s: %w", root, err)
	}
	var out []Entry
	var currentLatest time.Time
	for _, t := range titles {
		if !t.IsDir() {
			continue
		}
		found, cur, err := scanTitle(ctx, root, t.Name(), current)
		if err != nil {
			return nil, err
		}
		out = append(out, found...)
		if cur.After(currentLatest) {
			currentLatest = cur
		}
	}
	for i := range out {
		out[i].Newer = currentLatest.IsZero() || out[i].Latest.After(currentLatest)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].Latest.Equal(out[j].Latest) {
			return out[i].Latest.Before(out[j].Latest)
		}
		return out[i].Dir < out[j].Dir
	})
	return out, nil
}

// scanTitle rend les autres empreintes d'un titre et la date de dernière écriture de l'empreinte courante.
func scanTitle(ctx context.Context, root, title, current string) ([]Entry, time.Time, error) {
	subs, err := os.ReadDir(filepath.Join(root, title))
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("replayshare: lecture du titre %s: %w", title, err)
	}
	var out []Entry
	var currentLatest time.Time
	for _, s := range subs {
		if !s.IsDir() || !IsFingerprintDir(s.Name()) {
			continue
		}
		e := Entry{Title: title, Fingerprint: s.Name(), Dir: filepath.Join(root, title, s.Name())}
		if err := measure(ctx, &e); err != nil {
			return nil, time.Time{}, err
		}
		if s.Name() == current {
			currentLatest = e.Latest
			continue
		}
		out = append(out, e)
	}
	return out, currentLatest, nil
}

// measure compte les fichiers et les octets d'un dossier d'empreinte et relève sa dernière écriture.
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
		if info.ModTime().After(e.Latest) {
			e.Latest = info.ModTime()
		}
		return nil
	})
}

// Remove supprime les dossiers listés. Refuse l'empreinte courante et tout dossier hors de root.
// Un dossier marqué Newer est gardé sauf si includeNewer. S'arrête à la première erreur ; rend le
// nombre de dossiers supprimés et le nombre gardés.
func Remove(ctx context.Context, root, current string, entries []Entry, includeNewer bool) (removed, kept int, err error) {
	for _, e := range entries {
		if e.Fingerprint == current {
			return removed, kept, ErrCurrentFingerprint
		}
		if filepath.Dir(filepath.Dir(e.Dir)) != filepath.Clean(root) || !IsFingerprintDir(filepath.Base(e.Dir)) {
			return removed, kept, fmt.Errorf("replayshare: %s n'est pas un dossier d'empreinte de %s", e.Dir, root)
		}
		if e.Newer && !includeNewer {
			slog.InfoContext(ctx, "replayshare: empreinte plus récente gardée", "dir", e.Dir)
			kept++
			continue
		}
		if err := os.RemoveAll(e.Dir); err != nil {
			slog.ErrorContext(ctx, "replayshare: suppression impossible", "dir", e.Dir, "err", err)
			return removed, kept, fmt.Errorf("replayshare: suppression de %s: %w", e.Dir, err)
		}
		slog.InfoContext(ctx, "replayshare: empreinte supprimée", "dir", e.Dir, "bytes", e.Bytes)
		removed++
	}
	return removed, kept, nil
}
