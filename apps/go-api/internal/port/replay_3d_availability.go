package port

import (
	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/domain/title"
)

// Replay3DAvailability est la lecture, en mémoire, des matchs d'un titre dont le rejeu 3D est prêt : l'index du
// service de préparation, restreint à la préparation Standard prête et aux fichiers encore présents. Le type zéro est
// l'état « pas de scène » (serveur hébergé, bureau avec « Rejeu 3D » inactif) : aucun match ne s'ouvre en 3D, et ce
// n'est jamais une erreur. Les matchs sont rangés sous la forme COURTE du match_id (title.FilmShortMatchID), comme
// [ReplayAvailability].
//
// Le champ est fermé : la décision « ce match porte le repère » ne se prend que par [Replay3DAvailability.OpensIn3D],
// qui applique la règle unique de `analysis.ReplayOpensIn3D` (garde-rail `archlint/replay_3d_marker_rule_test.go`).
type Replay3DAvailability struct {
	active bool
	ready  map[string]struct{}
}

// NewReplay3DAvailability rend la lecture d'une scène ouverte. ready liste les matchs dont le rejeu 3D est prêt, par
// match_id (complet ou court : la clé est normalisée ici) ; un match absent de la liste n'a pas le repère.
func NewReplay3DAvailability(ready []string) Replay3DAvailability {
	byShort := make(map[string]struct{}, len(ready))
	for _, id := range ready {
		byShort[title.FilmShortMatchID(id)] = struct{}{}
	}
	return Replay3DAvailability{active: true, ready: byShort}
}

// Active dit si la scène 3D est ouverte : le filtre « Avec rejeu 3D » n'a de sens que là.
func (a Replay3DAvailability) Active() bool { return a.active }

// OpensIn3D dit si le match porte le repère « rejeu 3D » : son rejeu 2D existe (has2D) et son rejeu 3D est prêt.
func (a Replay3DAvailability) OpensIn3D(matchID string, has2D bool) bool {
	if !a.active || matchID == "" {
		return false
	}
	_, ready := a.ready[title.FilmShortMatchID(matchID)]
	return analysis.ReplayOpensIn3D(analysis.Replay3DMarkerInput{Has2D: has2D, SceneActive: a.active, StandardReady: ready})
}

// Replay3DAvailabilitySource rend la lecture courante de la scène d'un titre, sans accès disque. Nil ou une source
// qui rend le type zéro : aucun repère.
type Replay3DAvailabilitySource func() Replay3DAvailability
