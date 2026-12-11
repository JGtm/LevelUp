package replay3d

// registration.go — la révision d'enregistrement : ce que l'enregistrement d'un match range dans le dossier des
// fichiers 3D change avec les versions de la scène, et l'index note sous quelle révision chaque match a été enregistré.

import (
	"context"
	"log/slog"

	"levelup/go-api/internal/domain"
)

// RegistrationRev est la révision de ce que l'enregistrement d'un match range dans le dossier des fichiers 3D. Elle
// monte quand une version de la scène range à l'enregistrement des fichiers que la précédente ne rangeait pas (les
// sondes d'éclairage et les cubes de réflexion d'une carte Forge) : un match enregistré sous une autre révision est
// enregistré de nouveau à sa prochaine demande, avec le jeton du joueur, et la scène refait ce qui en dépend.
const RegistrationRev = 1

// registrationStale dit si le match est enregistré sous une autre révision d'enregistrement que la courante, sans
// nouvel enregistrement déjà tenté dans ce processus (un essai manqué laisse le rejeu construit ouvrable jusqu'au
// prochain démarrage).
func (h *hosted) registrationStale(matchID string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	m := h.index[matchID]
	return m != nil && m.Registered && m.RegisteredRev != RegistrationRev && !h.refreshTried[matchID]
}

// noteRefreshTried retient qu'un nouvel enregistrement du match a été tenté dans ce processus, sans succès.
func (h *hosted) noteRefreshTried(matchID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.refreshTried == nil {
		h.refreshTried = map[string]bool{}
	}
	h.refreshTried[matchID] = true
}

// refreshRegistration enregistre de nouveau un match enregistré sous une révision plus ancienne. Un échec (réseau,
// jeton) se journalise et n'arrête rien : la scène tient déjà le match, sa construction se poursuit telle quelle et le
// prochain démarrage réessaiera. Rend faux seulement quand un arrêt a coupé la demande.
func (s *Service) refreshRegistration(ctx context.Context, h *hosted, it queueItem, m domain.Replay3DMatch) bool {
	h.setStep(domain.Replay3DStepRegistering)
	err := h.scene.Register(ctx, it.XUID, m)
	switch {
	case err == nil:
		h.markRegistered(ctx, it)
		slog.InfoContext(ctx, "replay3d: match enregistré de nouveau sous la révision courante", "match_id", m.ID)
	case ctx.Err() != nil:
		return false
	default:
		slog.WarnContext(ctx, "replay3d: nouvel enregistrement du match impossible, rejeu gardé tel quel",
			"match_id", m.ID, "err", err)
		h.noteRefreshTried(m.ID)
	}
	return true
}
