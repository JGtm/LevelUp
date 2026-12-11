package scene3d

// presence.go — le verrou de présence : chaque hôte ouvert sur un dossier des fichiers 3D tient, tant qu'il est
// ouvert, un fichier de verrou à lui sous [lockDirName]. Une commande qui doit travailler scène fermée (le
// déplacement du dossier) demande par [HostPresent] si un hôte est ouvert, dans n'importe quel processus. Comme
// le verrou est tenu par le noyau, un hôte tué le rend : son fichier devient un reste, que la demande supprime.

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"levelup/go-api/internal/platform/filelock"
)

const (
	// lockDirName est le sous-dossier caché du dossier des fichiers 3D qui range les fichiers de présence et le
	// verrou du tampon de format. La scène ne lit ni ne supprime ce que son nom ne désigne pas.
	lockDirName = ".verrous"
	// lockFileSuffix termine le nom d'un fichier de verrou.
	lockFileSuffix     = ".lock"
	presenceFilePrefix = "presence-"
	// presenceAttempts borne les nouveaux essais quand le fichier tout juste créé est pris ou retiré par une
	// demande de présence concurrente avant que son hôte n'ait pu le verrouiller.
	presenceAttempts = 5
)

// presenceHold est la présence d'un hôte : son verrou et son fichier.
type presenceHold struct {
	lock *filelock.Lock
	path string
}

// takePresence pose la présence d'un nouvel hôte sur le dossier des fichiers 3D dataDir.
func takePresence(dataDir string) (*presenceHold, error) {
	dir := filepath.Join(dataDir, lockDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // dossier de données, lisible par l'utilisateur
		return nil, fmt.Errorf("scene3d: dossier des verrous %s: %w", dir, err)
	}
	var last error
	for range presenceAttempts {
		var id [16]byte
		if _, err := rand.Read(id[:]); err != nil {
			return nil, fmt.Errorf("scene3d: identifiant de présence: %w", err)
		}
		path := filepath.Join(dir, presenceFilePrefix+hex.EncodeToString(id[:])+lockFileSuffix)
		lock, err := filelock.TryLock(path)
		if err != nil {
			last = err
			if errors.Is(err, filelock.ErrLocked) {
				continue
			}
			return nil, fmt.Errorf("scene3d: présence de l'hôte: %w", err)
		}
		// Une demande de présence a pu verrouiller puis retirer le fichier entre sa création et notre verrou :
		// le verrou tenu serait alors celui d'un fichier disparu, que personne ne verrait.
		if _, err := os.Stat(path); err != nil {
			_ = lock.Unlock()
			last = err
			continue
		}
		return &presenceHold{lock: lock, path: path}, nil
	}
	return nil, fmt.Errorf("scene3d: présence de l'hôte: %w", last)
}

// release rend le verrou puis supprime le fichier. Idempotent ; sans effet sur nil.
func (p *presenceHold) release() {
	if p == nil {
		return
	}
	if err := p.lock.Unlock(); err != nil {
		slog.Warn("scene3d: libération de la présence", "file", p.path, "err", err)
	}
	if err := os.Remove(p.path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		slog.Warn("scene3d: suppression du fichier de présence", "file", p.path, "err", err)
	}
}

// HostPresent dit si un hôte de la scène tient sa présence sur le dossier des fichiers 3D dataDir, dans ce
// processus ou dans un autre : chaque fichier de présence est verrouillé à l'essai, et un verrou tenu est un
// hôte ouvert. Un fichier que l'essai verrouille est le reste d'un hôte mort : il est supprimé. Pour une
// commande qui tourne dans son propre processus, vrai veut dire « un autre hôte ». Un dossier sans verrous
// vaut faux. Si un fichier ne se lit pas ou ne se supprime pas, l'erreur est rendue avec le verdict des autres
// fichiers.
func HostPresent(dataDir string) (bool, error) { return OtherHostPresent(dataDir, "") }

// OtherHostPresent dit si un hôte de la scène, autre que celui dont le fichier de présence se nomme own, tient sa
// présence sur le dossier dataDir. Un serveur qui a ouvert son hôte sur le dossier se voit lui-même par
// [HostPresent] : il passe le nom de son fichier ([presenceHold]) pour ne compter que ses voisins. Le fichier own
// n'est jamais verrouillé à l'essai ni supprimé ; own vide : tout hôte compte, comme pour [HostPresent].
func OtherHostPresent(dataDir, own string) (bool, error) {
	dir := filepath.Join(dataDir, lockDirName)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("scene3d: lecture des présences %s: %w", dir, err)
	}
	var (
		present bool
		errs    []error
	)
	for _, e := range entries {
		if e.IsDir() || e.Name() == own || !strings.HasPrefix(e.Name(), presenceFilePrefix) || !strings.HasSuffix(e.Name(), lockFileSuffix) {
			continue
		}
		path := filepath.Join(dir, e.Name())
		lock, err := filelock.TryLock(path)
		if errors.Is(err, filelock.ErrLocked) {
			present = true
			continue
		}
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if err := errors.Join(lock.Unlock(), os.Remove(path)); err != nil {
			errs = append(errs, fmt.Errorf("scene3d: reste de présence %s: %w", path, err))
		}
	}
	return present, errors.Join(errs...)
}
