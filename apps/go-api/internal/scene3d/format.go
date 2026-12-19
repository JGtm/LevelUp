package scene3d

// format.go — le tampon de format du dossier des fichiers 3D : un petit fichier JSON à sa racine qui porte le
// format le plus récent (`BuildFormat` et `VariantRevision` de la scène) qu'un serveur y ait posé. Deux serveurs
// qui partagent le dossier peuvent lier deux versions de la scène ; chacune lit l'autre comme « périmée » et
// reconstruit ses fichiers, à chaque alternance. Le tampon permet au serveur de format plus ancien de ne pas
// ouvrir ce dossier (la décision est celle du service). Le fichier ne descend jamais : un serveur ne l'écrit que
// s'il est plus récent que lui. Aucune étiquette de compilation : un serveur sans la scène lit le tampon aussi.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/platform/atomicfile"
	"levelup/go-api/internal/platform/filelock"
)

const (
	// FormatFileName est le tampon, à la racine du dossier des fichiers 3D.
	FormatFileName = "levelup-format.json"
	// formatLockName est le verrou qui sérialise la lecture-écriture du tampon entre processus, sous [lockDirName].
	formatLockName = "format.lock"
	// formatLockAttempts et formatLockPoll bornent l'attente du verrou du tampon : une lecture-écriture dure
	// quelques millisecondes, un verrou tenu plus longtemps est une panne.
	formatLockAttempts = 50
	formatLockPoll     = 40 * time.Millisecond
)

// ErrFormatStampInvalid : le tampon existe mais ne se lit pas (JSON invalide, ou aucun numéro de format).
var ErrFormatStampInvalid = errors.New("scene3d: tampon de format illisible")

// ReadFormat lit le tampon du dossier dataDir. Un tampon absent n'est pas une erreur (found faux). Un tampon
// illisible rend [ErrFormatStampInvalid] : l'appelant le traite en absent, et le prochain [RaiseFormat] le remplace.
func ReadFormat(dataDir string) (f domain.Replay3DFormat, found bool, err error) {
	path := filepath.Join(dataDir, FormatFileName)
	raw, err := os.ReadFile(path) //nolint:gosec // chemin du dossier des fichiers 3D, composé ici
	if errors.Is(err, fs.ErrNotExist) {
		return domain.Replay3DFormat{}, false, nil
	}
	if err != nil {
		return domain.Replay3DFormat{}, false, fmt.Errorf("scene3d: lecture du tampon de format %s: %w", path, err)
	}
	if err := json.Unmarshal(raw, &f); err != nil || !f.Known() {
		return domain.Replay3DFormat{}, false, fmt.Errorf("%w: %s", ErrFormatStampInvalid, path)
	}
	return f, true, nil
}

// RaiseFormat porte le tampon du dossier dataDir au format f, sous le verrou du tampon : il l'écrit quand il manque,
// est illisible ou annonce un format plus ancien, et ne touche à rien quand il annonce le même format ou un plus
// récent. Il rend vrai quand il a écrit.
func RaiseFormat(ctx context.Context, dataDir string, f domain.Replay3DFormat) (bool, error) {
	dir := filepath.Join(dataDir, lockDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // dossier de données, lisible par l'utilisateur
		return false, fmt.Errorf("scene3d: dossier des verrous %s: %w", dir, err)
	}
	lock, err := takeFormatLock(ctx, filepath.Join(dir, formatLockName))
	if err != nil {
		return false, err
	}
	defer func() { _ = lock.Unlock() }()
	cur, found, err := ReadFormat(dataDir)
	if err != nil && !errors.Is(err, ErrFormatStampInvalid) {
		return false, err
	}
	if found && !f.Newer(cur) {
		return false, nil
	}
	raw, err := json.Marshal(f)
	if err != nil {
		return false, fmt.Errorf("scene3d: écriture du tampon de format: %w", err)
	}
	if err := atomicfile.WriteFile(ctx, filepath.Join(dataDir, FormatFileName), raw, 0o644); err != nil { //nolint:gosec // lisible par l'utilisateur
		return false, fmt.Errorf("scene3d: écriture du tampon de format: %w", err)
	}
	return true, nil
}

// takeFormatLock prend le verrou du tampon : filelock n'attend pas, d'où les essais espacés.
func takeFormatLock(ctx context.Context, path string) (*filelock.Lock, error) {
	for range formatLockAttempts {
		lock, err := filelock.TryLock(path)
		if err == nil {
			return lock, nil
		}
		if !errors.Is(err, filelock.ErrLocked) {
			return nil, fmt.Errorf("scene3d: verrou du tampon de format: %w", err)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(formatLockPoll):
		}
	}
	return nil, fmt.Errorf("scene3d: verrou du tampon de format tenu trop longtemps: %s", path)
}
