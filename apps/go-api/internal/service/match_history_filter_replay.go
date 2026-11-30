// Package service — match_history_filter_replay.go : le filtre « Rejeu » des lignes de
// match (Explorer / historique) et ses états. Fichier à part de
// match_history_service_filters.go, qui est au seuil des 500 lignes.
package service

import (
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// Les états du filtre rejeu, miroir exact du scope escouade : vide = tous. `with_3d` ne garde que les
// matchs qui s'ouvrent en 3D (rejeu 2D et carte reconnue par la scène 3D du bureau).
const (
	scopeWithReplay    = "with"
	scopeWithoutReplay = "without"
	scopeWithReplay3D  = "with_3d"
)

// replayPresence est ce que les lignes d'une requête savent du rejeu : les artefacts 2D (un listing de dossier) et
// la lecture de la scène 3D (l'index en mémoire), résolus UNE FOIS par requête. Nil : aucun rejeu, ce qui est l'état
// d'un titre sans film cuit.
type replayPresence struct {
	twoD  port.ReplayAvailability
	scene port.Replay3DAvailability
}

// Has dit si le match a un artefact de rejeu 2D.
func (p *replayPresence) Has(matchID string) bool {
	return p != nil && p.twoD.Has(matchID)
}

// Opens3D dit si le match porte le repère « rejeu 3D » (règle unique : port.Replay3DAvailability.OpensIn3D).
func (p *replayPresence) Opens3D(matchID string) bool {
	return p != nil && p.scene.OpensIn3D(matchID, p.twoD.Has(matchID))
}

// filterByExplorerReplayScope filtre selon le rejeu : "with" = le match a un rejeu 2D, "without" = il n'en a pas,
// "with_3d" = il s'ouvre en 3D, sinon noop (tous).
//
// `replays` est résolu UNE FOIS par requête : vide (titre sans rejeu cuit, scène 3D fermée) → "with" et "with_3d"
// ne gardent rien et "without" garde tout, ce qui est la vérité mesurée et pas une panne.
func filterByExplorerReplayScope(
	rows []domain.MatchHistoryRawRow, scope string, replays *replayPresence,
) []domain.MatchHistoryRawRow {
	var keep func(matchID string) bool
	switch scope {
	case scopeWithReplay:
		keep = replays.Has
	case scopeWithoutReplay:
		keep = func(id string) bool { return !replays.Has(id) }
	case scopeWithReplay3D:
		keep = replays.Opens3D
	default:
		return rows
	}
	out := rows[:0:0]
	for _, r := range rows {
		if keep(r.MatchID) {
			out = append(out, r)
		}
	}
	return out
}
