//go:build !scene3d

package scene3d

import (
	"context"
	"net/http"
	"time"

	"levelup/go-api/internal/domain"
)

// Compiled dit si la scène est compilée dans ce serveur : faux sans l'étiquette `scene3d`.
const Compiled = false

// Host est l'hôte de la scène ; sans l'étiquette `scene3d` aucun n'existe.
type Host struct{}

// Open rend toujours [ErrUnavailable] : la scène n'est pas compilée.
func Open(_ context.Context, _ Config) (*Host, error) {
	return nil, ErrUnavailable
}

// Handler rend un gestionnaire qui répond 404 à tout : sans la scène, aucune route n'existe.
func (*Host) Handler() http.Handler { return http.NotFoundHandler() }

// PrepareLibraries ne fait rien : sans la scène, aucune bibliothèque ne se construit.
func (*Host) PrepareLibraries() {}

// Close ne fait rien : sans la scène, aucun hôte n'est ouvert.
func (*Host) Close(_ time.Duration) {}

// PresenceFile rend un nom vide : sans la scène, aucun hôte ne tient de présence.
func (*Host) PresenceFile() string { return "" }

// Register rend [ErrUnavailable] : sans la scène, aucun match ne s'enregistre.
func (*Host) Register(context.Context, string, domain.Replay3DMatch) error { return ErrUnavailable }

// StartBuild rend l'état « indisponible » : sans la scène, rien ne se construit.
func (*Host) StartBuild(string, string) domain.Replay3DBuildStatus { return unavailableStatus() }

// Status rend l'état « indisponible ».
func (*Host) Status(string, string) domain.Replay3DBuildStatus { return unavailableStatus() }

// Cancel rend l'état « indisponible ».
func (*Host) Cancel(string, string) domain.Replay3DBuildStatus { return unavailableStatus() }

// LibrariesStatus rend l'état « indisponible ».
func (*Host) LibrariesStatus() domain.Replay3DBuildStatus { return unavailableStatus() }

// Usage rend [ErrUnavailable] : sans la scène, aucun dossier de fichiers 3D n'est mesuré.
func (*Host) Usage() (domain.Replay3DUsage, error) { return domain.Replay3DUsage{}, ErrUnavailable }

// RemoveMatch rend [ErrUnavailable].
func (*Host) RemoveMatch(string) (int64, error) { return 0, ErrUnavailable }

// RemoveMap rend [ErrUnavailable].
func (*Host) RemoveMap(string) (int64, error) { return 0, ErrUnavailable }

func unavailableStatus() domain.Replay3DBuildStatus {
	return domain.Replay3DBuildStatus{State: domain.Replay3DBuildUnavailable, Error: ErrUnavailable.Error()}
}
