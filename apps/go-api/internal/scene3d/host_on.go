//go:build scene3d

package scene3d

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/llampwall/infinite-theater-3d/theater"
)

// Compiled dit si la scène est compilée dans ce serveur : vrai avec l'étiquette `scene3d`.
const Compiled = true

// Host est l'hôte de la scène, ouvert sur le dossier des fichiers 3D.
type Host struct {
	h *theater.Host
}

// Open ouvre l'hôte de la scène sur cfg.DataDir et démarre sa file de constructions. Un seul hôte
// existe par processus : un second [Open] rend [ErrAlreadyOpen] tant que le premier n'est pas fermé.
func Open(ctx context.Context, cfg Config) (*Host, error) {
	h, err := theater.Open(theater.Config{DataDir: cfg.DataDir, GameRoot: cfg.GameRoot})
	if errors.Is(err, theater.ErrAlreadyOpen) {
		return nil, ErrAlreadyOpen
	}
	if err != nil {
		return nil, fmt.Errorf("scene3d: ouverture de l'hôte: %w", err)
	}
	slog.InfoContext(ctx, "scene3d: hôte ouvert", "data_dir", cfg.DataDir, "jeu_present", cfg.GameRoot != "")
	return &Host{h: h}, nil
}

// Close arrête la file de constructions, en laissant grace à une construction en cours pour
// s'arrêter, puis permet d'ouvrir un autre hôte. Sans effet sur un hôte nil.
func (h *Host) Close(grace time.Duration) {
	if h == nil {
		return
	}
	h.h.Close(grace)
}
