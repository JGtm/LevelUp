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
	return c.trackedProfileGate(false)
}

// TrackedProfileGateDansLeDoute est la même porte pour les marques « notes à rejouer », où l'erreur de
// lecture de db_profiles.json se journalise puis RÉPOND vrai : une marque de trop s'efface au passage
// suivant, une marque manquante laisse des notes périmées.
func (c *AppConfig) TrackedProfileGateDansLeDoute() domain.ProfileGate {
	return c.trackedProfileGate(true)
}

// trackedProfileGate est l'unique lecture de HasTrackedProfile pour une porte ; failOpen dit la réponse
// quand la lecture échoue.
func (c *AppConfig) trackedProfileGate(failOpen bool) domain.ProfileGate {
	return func(ctx context.Context, titleSlug, xuid string) bool {
		ok, err := c.HasTrackedProfile(titleSlug, xuid)
		if err != nil {
			slog.ErrorContext(ctx, "profil suivi : lecture de db_profiles.json échouée",
				"err", err, "title_slug", titleSlug, "xuid", xuid, "reponse_dans_le_doute", failOpen)
			return failOpen
		}
		return ok
	}
}
