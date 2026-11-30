package scene3d

// gate.go — le verrou de construction entre processus : le point d'accroche `BuildGate` de la scène, tenu par
// des verrous de fichier du noyau (`platform/filelock`) rangés sous le dossier des fichiers 3D, de sorte que
// l'application de bureau et le serveur de développement qui partagent ce dossier ne construisent jamais la même
// unité en même temps. Ce fichier n'importe pas la scène : [Gate] en satisfait l'interface par ses méthodes
// (contrainte de compilation dans `host_on.go`), et se teste sans l'étiquette `scene3d`.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"levelup/go-api/internal/platform/filelock"
)

const (
	// lockDirName est le sous-dossier caché du dossier des fichiers 3D qui range les verrous de
	// construction et de présence. La scène ne lit ni ne supprime ce que son nom ne désigne pas.
	lockDirName = ".verrous"
	// gateFilePrefix et lockFileSuffix encadrent le nom d'un fichier de verrou de construction.
	gateFilePrefix = "build-"
	lockFileSuffix = ".lock"
	// gatePollInterval est l'attente entre deux essais d'une clé tenue par un autre processus : filelock n'a
	// pas d'attente bloquante qu'un contexte puisse annuler.
	gatePollInterval = 200 * time.Millisecond
	// readableKeyMax borne la part lisible du nom d'un fichier de verrou ; l'empreinte garantit l'unicité.
	readableKeyMax = 48
)

// Gate est le verrou de construction d'un dossier des fichiers 3D : une clé de la scène = un fichier de verrou
// du noyau, plus un verrou en mémoire par clé pour les acquisitions d'un même processus (une seule attend le
// noyau, les autres attendent son relâchement). Le fichier d'une clé n'est jamais supprimé (contrat de
// filelock) ; il reste, vide, sous [lockDirName].
type Gate struct {
	dir  string
	poll time.Duration

	mu   sync.Mutex
	held map[string]chan struct{} // clé tenue dans ce processus -> fermé au relâchement
}

// NewGate rend le verrou de construction du dossier des fichiers 3D dataDir, dont il crée le sous-dossier de
// verrous.
func NewGate(dataDir string) (*Gate, error) {
	dir := filepath.Join(dataDir, lockDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // dossier de données, lisible par l'utilisateur
		return nil, fmt.Errorf("scene3d: dossier des verrous %s: %w", dir, err)
	}
	return &Gate{dir: dir, poll: gatePollInterval, held: map[string]chan struct{}{}}, nil
}

// Acquire attend que key soit libre, dans ce processus comme dans les autres, et la prend. Il rend l'erreur du
// contexte s'il se termine avant. release peut être appelé plusieurs fois et depuis une autre goroutine.
func (g *Gate) Acquire(ctx context.Context, key string) (func(), error) {
	for {
		wait, ok := g.claim(key)
		if !ok {
			select {
			case <-wait:
				continue
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		lock, err := g.lockFile(ctx, key)
		if err != nil {
			g.free(key)
			return nil, err
		}
		return g.releaser(key, lock), nil
	}
}

// TryAcquire prend key si elle est libre à l'instant, sans attendre. Une panne du verrou lui-même (disque,
// droits) est journalisée et vaut refus : la scène ne retire rien sans verrou.
func (g *Gate) TryAcquire(key string) (func(), bool) {
	if _, ok := g.claim(key); !ok {
		return nil, false
	}
	lock, err := filelock.TryLock(g.pathOf(key))
	if err != nil {
		g.free(key)
		if !errors.Is(err, filelock.ErrLocked) {
			slog.WarnContext(context.Background(), "scene3d: verrou de construction indisponible", "key", key, "err", err)
		}
		return nil, false
	}
	return g.releaser(key, lock), true
}

// claim prend le verrou en mémoire de key. Faux : il est tenu, et wait se ferme à son relâchement.
func (g *Gate) claim(key string) (wait <-chan struct{}, ok bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if ch, held := g.held[key]; held {
		return ch, false
	}
	g.held[key] = make(chan struct{})
	return nil, true
}

// free rend le verrou en mémoire de key et réveille ses attentes.
func (g *Gate) free(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if ch, held := g.held[key]; held {
		close(ch)
		delete(g.held, key)
	}
}

// lockFile prend le verrou du noyau de key, en sondant tant qu'un autre processus le tient.
func (g *Gate) lockFile(ctx context.Context, key string) (*filelock.Lock, error) {
	path := g.pathOf(key)
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		lock, err := filelock.TryLock(path)
		if err == nil {
			return lock, nil
		}
		if !errors.Is(err, filelock.ErrLocked) {
			return nil, fmt.Errorf("scene3d: verrou de %q: %w", key, err)
		}
		timer.Reset(g.poll)
		select {
		case <-timer.C:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

// releaser rend la fonction de relâchement de key : le verrou du noyau d'abord, puis celui de la mémoire.
func (g *Gate) releaser(key string, lock *filelock.Lock) func() {
	var once sync.Once
	return func() {
		once.Do(func() {
			if err := lock.Unlock(); err != nil {
				slog.WarnContext(context.Background(), "scene3d: libération du verrou de construction", "key", key, "err", err)
			}
			g.free(key)
		})
	}
}

// pathOf rend le fichier de verrou de key.
func (g *Gate) pathOf(key string) string {
	return filepath.Join(g.dir, gateFileName(key))
}

// gateFileName rend le nom du fichier de verrou de construction de key.
func gateFileName(key string) string {
	return gateFilePrefix + encodeKey(key) + lockFileSuffix
}

// encodeKey code une clé de la scène en nom de fichier sûr sous Windows : une part lisible (lettres, chiffres et
// tiret, le reste devenu « _ », car les clés portent « : » et « . ») et l'empreinte de la clé exacte, qui seule la
// distingue d'une autre (le système de fichiers de Windows ignore la casse, l'empreinte non).
func encodeKey(key string) string {
	readable := make([]rune, 0, readableKeyMax)
	for _, r := range key {
		if len(readable) == readableKeyMax {
			break
		}
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-':
			readable = append(readable, r)
		default:
			readable = append(readable, '_')
		}
	}
	sum := sha256.Sum256([]byte(key))
	return string(readable) + "-" + hex.EncodeToString(sum[:8])
}
