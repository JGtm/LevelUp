package config

import (
	"context"
	"log/slog"

	"levelup/go-api/internal/domain"
)

// TrackedProfileGate rend la porte « profil suivi » (ADR 0035 D3) lue sur db_profiles.json : vraie
// seulement pour un couple (titre, xuid) dont le profil est suivi (HasTrackedProfile). Une erreur de
// lecture est journalisée et refuse : on ne synchronise pas « dans le doute ».
func (c *AppConfig) TrackedProfileGate() domain.ProfileGate {
	return func(ctx context.Context, titleSlug, xuid string) bool {
		ok, err := c.HasTrackedProfile(titleSlug, xuid)
		if err != nil {
			slog.ErrorContext(ctx, "profil suivi : lecture de db_profiles.json échouée, requête refusée",
				"err", err, "title_slug", titleSlug, "xuid", xuid)
			return false
		}
		return ok
	}
}
