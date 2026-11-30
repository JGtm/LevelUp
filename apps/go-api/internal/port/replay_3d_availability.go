package port

import (
	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/domain/title"
)

// Replay3DMatch est ce que l'index de la préparation 3D dit d'un match enregistré auprès de la scène.
type Replay3DMatch struct {
	// DefinitivelyFailed : la préparation Standard a échoué sans réessai possible.
	DefinitivelyFailed bool
}

// Replay3DAvailability est la lecture, en mémoire, des matchs d'un titre que la scène 3D a enregistrés (carte
// reconnue) : l'index du service de préparation. Le type zéro est l'état « pas de scène » (serveur hébergé, bureau
// avec « Rejeu 3D » inactif) : aucun match ne s'ouvre en 3D, et ce n'est jamais une erreur. Les matchs sont
// rangés sous la forme COURTE du match_id (title.FilmShortMatchID), comme [ReplayAvailability].
//
// Le champ est fermé : la décision « ce match porte le repère » ne se prend que par [Replay3DAvailability.OpensIn3D],
// qui applique la règle unique de `analysis.ReplayOpensIn3D` (garde-rail `archlint/replay_3d_marker_rule_test.go`).
type Replay3DAvailability struct {
	active  bool
	matches map[string]Replay3DMatch
}

// NewReplay3DAvailability rend la lecture d'une scène ouverte. matches est rangé par match_id (complet ou
// court : la clé est normalisée ici).
func NewReplay3DAvailability(matches map[string]Replay3DMatch) Replay3DAvailability {
	byShort := make(map[string]Replay3DMatch, len(matches))
	for id, m := range matches {
		byShort[title.FilmShortMatchID(id)] = m
	}
	return Replay3DAvailability{active: true, matches: byShort}
}

// Active dit si la scène 3D est ouverte : le filtre « Avec rejeu 3D » n'a de sens que là.
func (a Replay3DAvailability) Active() bool { return a.active }

// OpensIn3D dit si le match porte le repère « rejeu 3D » : son rejeu 2D existe (has2D) et la scène l'a reconnu.
func (a Replay3DAvailability) OpensIn3D(matchID string, has2D bool) bool {
	if !a.active || matchID == "" {
		return false
	}
	m, known := a.matches[title.FilmShortMatchID(matchID)]
	return analysis.ReplayOpensIn3D(analysis.Replay3DMarkerInput{
		Has2D: has2D, SceneActive: a.active, MapRecognised: known, DefinitivelyFailed: m.DefinitivelyFailed,
	})
}

// Replay3DAvailabilitySource rend la lecture courante de la scène d'un titre, sans accès disque. Nil ou une source
// qui rend le type zéro : aucun repère.
type Replay3DAvailabilitySource func() Replay3DAvailability
