package replay3d

// availability.go — la lecture de l'index pour les listes de matchs : quels matchs d'un titre la scène a
// enregistrés (carte reconnue). Une copie en mémoire de l'index, sous son verrou : jamais un accès disque, jamais
// une écriture, et rien du tout quand aucune scène n'est ouverte.

import (
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// Opened dit si la scène est ouverte : bureau, « Rejeu 3D » actif, scène compilée et ouverte sans échec. C'est la
// seule condition qui fait exister le repère « rejeu 3D » dans les listes.
func (s *Service) Opened() bool { return s.current() != nil }

// Availability rend, pour un titre, les matchs que l'index tient pour enregistrés auprès de la scène. Sans scène
// ouverte : le type zéro de [port.Replay3DAvailability] (aucun repère). Un match dont les fichiers ont été retirés
// par le plafond reste enregistré : il se regénère à l'ouverture. Celui que le joueur a libéré à la main, ou qui n'a
// jamais passé la file, n'y est pas.
func (s *Service) Availability(titleSlug string) port.Replay3DAvailability {
	h := s.current()
	if h == nil {
		return port.Replay3DAvailability{}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	matches := make(map[string]port.Replay3DMatch, len(h.index))
	for id, m := range h.index {
		if m == nil || !m.Registered || m.TitleSlug != titleSlug {
			continue
		}
		matches[id] = port.Replay3DMatch{DefinitivelyFailed: m.Standard.State == domain.Replay3DBuildFailed && !m.Standard.Retryable}
	}
	return port.NewReplay3DAvailability(matches)
}
