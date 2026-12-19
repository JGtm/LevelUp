//go:build scene3d

package scene3d

import (
	"levelup/go-api/internal/domain"

	"github.com/llampwall/infinite-theater-3d/theater"
)

// CompiledFormat rend le format des fichiers 3D que construit la scène liée dans ce serveur.
func CompiledFormat() domain.Replay3DFormat {
	return domain.Replay3DFormat{Build: theater.BuildFormat, Variant: theater.VariantRevision}
}
