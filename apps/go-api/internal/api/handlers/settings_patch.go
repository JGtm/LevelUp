// settings_patch.go : seconde moitié du PATCH /settings (settings.go), une fois la requête décodée,
// autorisée et validée : écriture sous le verrou du fichier, application à chaud, overlay du titre et
// réponse.
package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/domain"
	titlePkg "levelup/go-api/internal/domain/title"
	settings_platform "levelup/go-api/internal/platform/settings"
)

// savePatchedSettings écrit le PATCH validé, l'applique au process, persiste l'overlay du titre et rend
// les réglages résolus pour ce titre.
func (h *SettingsHandler) savePatchedSettings(
	ctx context.Context,
	req *domain.UpdateSettingsRequest,
	titleSlug string,
	perTitleOverlay map[string]json.RawMessage,
) (*settingsJSONOutput, error) {
	cfg, prev, err := h.updateSettingsLocked(ctx, req)
	if err != nil {
		return nil, err
	}
	h.applyPatchRuntime(ctx, req, &prev, cfg)

	// PMT-4 PR-3c : persiste l'overlay per-titre (après le Save global réussi).
	if len(perTitleOverlay) > 0 {
		if err := h.settingsStore.SaveTitleOverlay(h.cfg.TitleSettingsPath(titleSlug), perTitleOverlay); err != nil {
			return nil, humacore.NewError(http.StatusInternalServerError, "settings_overlay_save_error",
				"Impossible de sauvegarder l'overlay du titre.")
		}
	}

	// Réponse : settings RÉSOLUS pour le titre (global + overlay). Titre par défaut
	// sans overlay ⇒ == cfg global (byte-identique).
	resolved, rerr := h.settingsStore.ResolveForTitle(h.cfg.TitleSettingsPath(titleSlug))
	if rerr != nil {
		resolved = cfg
	}
	return &settingsJSONOutput{Body: h.settingsResponse(resolved)}, nil
}

// updateSettingsLocked applique le PATCH au fichier de réglages et rend les réglages écrits et ceux d'avant.
// Un refus de validation (4xx) est rendu tel quel et rien n'est écrit.
func (h *SettingsHandler) updateSettingsLocked(
	ctx context.Context,
	req *domain.UpdateSettingsRequest,
) (*settings_platform.AppSettings, settings_platform.AppSettings, error) {
	// Lecture, validation et écriture sous le verrou d'écriture du fichier (Store.Update) : un autre écrivain du
	// serveur (drapeau de la file de régénération, abonnements du watcher) ne peut pas s'intercaler entre la
	// lecture et l'écriture, et voir sa clé réécrite par ce PATCH.
	var (
		prev      settings_platform.AppSettings
		refus     error // refus de validation (4xx) : rien n'est écrit
		lectureOK bool
	)
	cfg, err := h.settingsStore.Update(func(cfg *settings_platform.AppSettings) error {
		lectureOK = true
		prev = *cfg
		settings_platform.Apply(cfg, req)
		if refus = h.validateFilmArchive(ctx, req, &prev, cfg); refus != nil {
			return refus
		}
		if refus = h.validateReplay3D(ctx, req, cfg); refus != nil {
			return refus
		}
		if refus = h.validateReplayArtifacts(ctx, req); refus != nil {
			return refus
		}
		refus = h.validateData(ctx, req, cfg)
		return refus
	})
	switch {
	case refus != nil:
		return nil, prev, refus
	case err != nil && !lectureOK:
		return nil, prev, humacore.NewError(http.StatusInternalServerError, "settings_load_error", "Impossible de charger la configuration.")
	case err != nil:
		return nil, prev, humacore.NewError(http.StatusInternalServerError, "settings_save_error", "Impossible de sauvegarder la configuration.")
	}
	return cfg, prev, nil
}

// applyPatchRuntime propage au process les réglages qui prennent effet à chaud.
func (h *SettingsHandler) applyPatchRuntime(
	ctx context.Context,
	req *domain.UpdateSettingsRequest,
	prev, cfg *settings_platform.AppSettings,
) {
	h.applyDataRuntime(ctx, req, cfg)
	h.applyReplay3DRuntime(ctx, prev, cfg)
	h.notifyReplay3D(ctx, req, prev, cfg)
	if cfg.FilmArchiveDir != prev.FilmArchiveDir {
		// Archive vide (sinon la validation a refusé) : le nouveau dossier sert tout de suite.
		titlePkg.SetFilmArchiveRuntime(cfg.FilmArchiveDir)
	}

	// Le rendement combat (OffensiveConversion) est un réglage global process :
	// propager immédiatement pour que les recomputes au query-time reflètent le
	// toggle sans redémarrage. Idempotent.
	if req.RendementExcludeAssists != nil {
		slog.InfoContext(ctx, "settings: rendement_exclude_assists modifié",
			"value", cfg.RendementExcludeAssists)
	}
	analysis.SetExcludeAssistsFromYield(cfg.RendementExcludeAssists)
}
