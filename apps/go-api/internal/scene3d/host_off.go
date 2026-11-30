//go:build !scene3d

package scene3d

import (
	"context"
	"time"
)

// Compiled dit si la scène est compilée dans ce serveur : faux sans l'étiquette `scene3d`.
const Compiled = false

// Host est l'hôte de la scène ; sans l'étiquette `scene3d` aucun n'existe.
type Host struct{}

// Open rend toujours [ErrUnavailable] : la scène n'est pas compilée.
func Open(_ context.Context, _ Config) (*Host, error) {
	return nil, ErrUnavailable
}

// Close ne fait rien : sans la scène, aucun hôte n'est ouvert.
func (*Host) Close(_ time.Duration) {}
