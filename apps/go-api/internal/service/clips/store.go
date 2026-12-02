package clips

// store.go — le fichier de la file : un JSON écrit atomiquement (platform/atomicfile) à chaque changement. Il porte les
// clips en file, en cours et terminés, et le seuil d'avertissement du total occupé. Aucun secret.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/platform/atomicfile"
)

// fileVersion : la version du format du fichier ; un fichier d'une autre version est refusé.
const fileVersion = 1

// Snapshot : ce que la file persiste, dans l'ordre de la file (en cours et en attente d'abord, puis les terminés).
type Snapshot struct {
	// WarnBytes : le seuil d'avertissement réglé par l'utilisateur ; zéro = [domain.ClipDefaultWarnBytes].
	WarnBytes int64
	Jobs      []domain.ClipJob
}

// queueFile : le contenu du fichier.
type queueFile struct {
	Version   int              `json:"version"`
	WarnBytes int64            `json:"warn_bytes,omitempty"`
	Jobs      []domain.ClipJob `json:"jobs"`
}

// Store : le magasin de la file.
type Store interface {
	// Load rend le contenu ; un magasin absent rend un contenu vide, un magasin illisible une erreur.
	Load(ctx context.Context) (Snapshot, error)
	// Save remplace le contenu.
	Save(ctx context.Context, s Snapshot) error
}

// FileStore : [Store] sur un fichier (title.PathResolver.ClipQueuePath).
type FileStore struct{ path string }

// NewFileStore crée le magasin du fichier donné.
func NewFileStore(path string) *FileStore { return &FileStore{path: path} }

// Load lit le fichier.
func (f *FileStore) Load(_ context.Context) (Snapshot, error) {
	raw, err := os.ReadFile(f.path)
	if errors.Is(err, os.ErrNotExist) {
		return Snapshot{}, nil
	}
	if err != nil {
		return Snapshot{}, fmt.Errorf("lecture de la file des clips: %w", err)
	}
	var doc queueFile
	if err := json.Unmarshal(raw, &doc); err != nil {
		return Snapshot{}, fmt.Errorf("file des clips illisible (%s): %w", filepath.Base(f.path), err)
	}
	if doc.Version != fileVersion {
		return Snapshot{}, fmt.Errorf("file des clips: version %d inconnue", doc.Version)
	}
	return Snapshot{WarnBytes: doc.WarnBytes, Jobs: doc.Jobs}, nil
}

// Save écrit le fichier (écriture atomique).
func (f *FileStore) Save(ctx context.Context, s Snapshot) error {
	jobs := s.Jobs
	if jobs == nil {
		jobs = []domain.ClipJob{}
	}
	raw, err := json.Marshal(queueFile{Version: fileVersion, WarnBytes: s.WarnBytes, Jobs: jobs})
	if err != nil {
		return fmt.Errorf("encodage de la file des clips: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
		return fmt.Errorf("dossier de la file des clips: %w", err)
	}
	return atomicfile.WriteFile(ctx, f.path, raw, 0o644)
}
