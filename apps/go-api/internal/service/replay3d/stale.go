package replay3d

// stale.go — l'index tient un match pour prêt tant qu'il n'a pas vu ses fichiers disparaître. Un retrait fait par ce
// serveur (plafond du cache, libération) remet l'état à « non prêt » sur le coup ; un retrait fait par un autre
// serveur du dossier commun, ou à la main, ne laisse aucune trace dans l'index de celui-ci. Deux relectures le
// corrigent, toutes deux par l'index de CE serveur (même verrou, même fichier d'état), jamais par une écriture dans
// le dossier des fichiers 3D :
//
//   - à l'ouverture d'un match, quand la scène répond « absent » pour une qualité que l'index tient pour prête
//     ([hosted.forgetStaleReady]) ;
//   - au démarrage de la boucle de préparation, par la mesure du dossier ([Service.dropReadyWithoutFiles]).

import (
	"context"
	"log/slog"
)

// forgetStaleReady remet à « non prêt » la qualité d'un match que l'index tient pour prête alors que la scène dit
// « absent » : ses fichiers ont disparu. Les autres états notés (échec, refus d'espace, annulation) ne sont pas
// touchés. Rend vrai quand l'index a changé.
func (h *hosted) forgetStaleReady(ctx context.Context, matchID, quality string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	m := h.index[matchID]
	if m == nil || m.quality(quality).State != indexReady {
		return false
	}
	*m.quality(quality) = indexQuality{}
	slog.InfoContext(ctx, "replay3d: rejeu 3D noté prêt dont les fichiers ont disparu, remis à non prêt",
		"match_id", matchID, "quality", quality)
	h.persistIndexLocked(ctx)
	return true
}

// dropReadyWithoutFiles remet à « non prêt » les matchs que l'index tient pour prêts et dont la mesure du dossier ne
// montre aucun fichier construit : match que la scène n'enregistre plus (il quitte aussi l'état « enregistré »), ou
// match dont la carte n'a plus ni fichiers propres ni calques. La mesure ne détaille pas les fichiers par match : un
// match dont la carte est construite garde son état, et l'ouverture du match corrige le reste ([hosted.forgetStaleReady]).
// À lancer avant que la boucle ne construise quoi que ce soit : un match prêt entre la mesure et la lecture serait
// pris à tort pour absent. Sans mesure lisible, rien ne change.
func (s *Service) dropReadyWithoutFiles(ctx context.Context, h *hosted) {
	u, ok := s.measure(ctx, h, true)
	if !ok {
		return
	}
	built := map[string]bool{} // match enregistré -> sa carte a des fichiers construits
	for _, m := range u.Maps {
		for _, id := range m.MatchIDs {
			built[id] = m.MapBytes > 0 || m.LayerBytes > 0
		}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	dropped := 0
	for id, m := range h.index {
		if m == nil || (m.Standard.State != indexReady && m.High.State != indexReady) || built[id] {
			continue
		}
		if _, registered := built[id]; !registered {
			m.Registered = false
		}
		for _, q := range []*indexQuality{&m.Standard, &m.High} {
			if q.State == indexReady {
				*q = indexQuality{}
			}
		}
		dropped++
	}
	slog.InfoContext(ctx, "replay3d: matchs prêts à l'index sans fichier dans le dossier, remis à non prêt", "count", dropped)
	if dropped > 0 {
		h.persistIndexLocked(ctx)
	}
}
