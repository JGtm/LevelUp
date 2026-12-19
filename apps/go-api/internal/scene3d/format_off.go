//go:build !scene3d

package scene3d

import "levelup/go-api/internal/domain"

// CompiledFormat rend le format zéro (inconnu) : sans l'étiquette `scene3d`, aucune scène n'est liée, ce serveur
// ne construit aucun fichier 3D et n'a donc pas de format à protéger.
func CompiledFormat() domain.Replay3DFormat { return domain.Replay3DFormat{} }
