package handlers

// settings_replay_3d.go — le réglage « Rejeu 3D » de l'application de bureau dans les réglages :
// validation de la clé `replay_3d` du PATCH (capacité, état, plafond, chemins, installation du jeu)
// et état exposé par GET /settings/replay-3d. Le choix de l'utilisateur passe par PATCH /settings, seul
// écrivain ; la recherche de l'installation (POST /desktop/game-install/search) n'écrit rien.

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"

	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/domain"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/i18n"
	settings_platform "levelup/go-api/internal/platform/settings"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/replay3dmove"
)

// Codes des refus du réglage « Rejeu 3D » (le texte vient du catalogue `settings.replay_3d.*`).
const (
	codeReplay3DNotOffered     = "replay_3d_not_offered"
	codeReplay3DStateInvalid   = "replay_3d_state_invalid"
	codeReplay3DCapInvalid     = "replay_3d_cap_invalid"
	codeReplay3DNotAbsolute    = "replay_3d_not_absolute"
	codeReplay3DDirProtected   = "replay_3d_dir_protected"
	codeReplay3DDeployInvalid  = "replay_3d_deploy_invalid"
	codeReplay3DDeployRequired = "replay_3d_deploy_required"
	codeReplay3DUnavailable    = "replay_3d_unavailable"
)

// WithGameInstall branche la vérification de l'installation du jeu (réglage `replay_3d.deploy`). Sans lui,
// un chemin du jeu ne peut pas être jugé : le PATCH qui en porte un est refusé (503).
func (h *SettingsHandler) WithGameInstall(svc port.GameInstallService) *SettingsHandler {
	h.gameInstall = svc
	return h
}

// WithSceneCompiled dit si la scène 3D est compilée dans ce serveur (GET /settings/replay-3d).
func (h *SettingsHandler) WithSceneCompiled(compiled bool) *SettingsHandler {
	h.sceneCompiled = compiled
	return h
}

// validateReplay3D juge la clé `replay_3d` du PATCH. `next` est le réglage APRÈS application : ses chemins
// sont nettoyés ici avant d'être écrits.
func (h *SettingsHandler) validateReplay3D(ctx context.Context, req *domain.UpdateSettingsRequest, next *settings_platform.AppSettings) error {
	u := req.Replay3D
	if u == nil {
		return nil
	}
	loc := i18n.FromContext(ctx)
	if !h.cfg.Capabilities.UseGameInstall {
		slog.WarnContext(ctx, "settings: réglage replay_3d refusé (capacité absente)")
		return humacore.NewError(http.StatusBadRequest, codeReplay3DNotOffered, i18n.Msg(loc, "settings.replay_3d.not_offered", nil))
	}
	if err := settings_platform.CheckReplay3D(next, u); err != nil {
		if errors.Is(err, settings_platform.ErrReplay3DState) {
			return humacore.NewError(http.StatusBadRequest, codeReplay3DStateInvalid, i18n.Msg(loc, "settings.replay_3d.state_invalid", nil))
		}
		return humacore.NewError(http.StatusBadRequest, codeReplay3DCapInvalid, i18n.Msg(loc, "settings.replay_3d.cap_invalid", nil))
	}
	r := &next.Replay3D
	r.Deploy, r.Dir = strings.TrimSpace(r.Deploy), strings.TrimSpace(r.Dir)
	if u.Dir != nil && r.Dir != "" && !filepath.IsAbs(r.Dir) {
		return humacore.NewError(http.StatusBadRequest, codeReplay3DNotAbsolute, i18n.Msg(loc, "settings.replay_3d.not_absolute", nil))
	}
	if u.Dir != nil && r.Dir != "" {
		pr := h.cfg.PathResolver()
		if err := replay3dmove.ControlerDossier(r.Dir, pr.Replay3DStateDir(), pr.Roots().Data); errors.Is(err, replay3dmove.ErrDossierProtege) {
			slog.WarnContext(ctx, "settings: dossier des fichiers 3D refusé (englobe les données)", "dossier", r.Dir, "err", err)
			return humacore.NewError(http.StatusBadRequest, codeReplay3DDirProtected, i18n.Msg(loc, "settings.replay_3d.dir_protected", i18n.Params{"dir": r.Dir}))
		}
	}
	return h.validateReplay3DDeploy(ctx, u, r)
}

// validateReplay3DDeploy juge l'installation du jeu : un chemin écrit doit être absolu et désigner une racine
// `deploy` ; l'état `actif` exige une installation désignée, écrite par ce PATCH ou déjà enregistrée.
func (h *SettingsHandler) validateReplay3DDeploy(ctx context.Context, u *domain.Replay3DUpdate, r *domain.Replay3DSettings) error {
	loc := i18n.FromContext(ctx)
	activating := u.State != nil && r.State == domain.Replay3DStateActive
	if activating && r.Deploy == "" {
		return humacore.NewError(http.StatusBadRequest, codeReplay3DDeployRequired, i18n.Msg(loc, "settings.replay_3d.deploy_required", nil))
	}
	if r.Deploy == "" || (u.Deploy == nil && !activating) {
		return nil
	}
	if !filepath.IsAbs(r.Deploy) {
		return humacore.NewError(http.StatusBadRequest, codeReplay3DNotAbsolute, i18n.Msg(loc, "settings.replay_3d.not_absolute", nil))
	}
	if h.gameInstall == nil {
		slog.WarnContext(ctx, "settings: installation du jeu non vérifiable (service non branché)")
		return humacore.NewError(http.StatusServiceUnavailable, codeReplay3DUnavailable, i18n.Msg(loc, "settings.replay_3d.unavailable", nil))
	}
	if err := h.gameInstall.ValidateDeploy(r.Deploy); err != nil {
		if !errors.Is(err, domain.ErrGameInstallInvalid) {
			return humacore.NewErrorFrom(ctx, http.StatusInternalServerError, "replay_3d_check_error", err)
		}
		slog.WarnContext(ctx, "settings: dossier du jeu refusé", "dir", r.Deploy, "err", err)
		return humacore.NewError(http.StatusBadRequest, codeReplay3DDeployInvalid, i18n.Msg(loc, "settings.replay_3d.deploy_invalid", i18n.Params{"dir": r.Deploy}))
	}
	return nil
}

// applyReplay3DRuntime porte à chaud le dossier des fichiers 3D enregistré : aucun fichier n'est déplacé ici
// (le déplacement d'un dossier qui en contient est le fait du service des fichiers 3D).
func (h *SettingsHandler) applyReplay3DRuntime(ctx context.Context, prev, next *settings_platform.AppSettings) {
	if next.Replay3D.Dir == prev.Replay3D.Dir {
		return
	}
	titlePkg.SetReplay3DRuntime(next.Replay3D.Dir)
	slog.InfoContext(ctx, "settings: dossier des fichiers 3D appliqué", "dossier", h.cfg.PathResolver().Replay3DRoot())
}

// replay3DStatusOutput : le corps de GET /settings/replay-3d.
type replay3DStatusOutput struct {
	Body *domain.Replay3DStatus
}

// handleGetReplay3D expose le réglage « Rejeu 3D », le dossier par défaut des fichiers 3D, si l'installation
// enregistrée est encore valide et si la scène est compilée dans ce serveur.
// GET /settings/replay-3d
func (h *SettingsHandler) handleGetReplay3D(ctx context.Context, _ *struct{}) (*replay3DStatusOutput, error) {
	cfg, err := h.settingsStore.Load()
	if err != nil {
		return nil, humacore.NewErrorFrom(ctx, http.StatusInternalServerError, "settings_load_error", err)
	}
	pr := h.cfg.PathResolver()
	out := &domain.Replay3DStatus{
		Replay3DSettings: cfg.Replay3D,
		DefaultDir:       pr.Roots().DefaultReplay3DRoot(),
		SceneCompiled:    h.sceneCompiled,
	}
	if cfg.Replay3D.Deploy != "" && h.gameInstall != nil {
		out.GameFound = h.gameInstall.ValidateDeploy(cfg.Replay3D.Deploy) == nil
	}
	return &replay3DStatusOutput{Body: out}, nil
}

// WithReplay3D branche la scène du rejeu 3D : elle est mise en accord avec le réglage à chaque PATCH qui porte
// la clé `replay_3d` (ouverture, réouverture, fermeture, bibliothèques communes à l'activation).
func (h *SettingsHandler) WithReplay3D(svc port.Replay3DService) *SettingsHandler {
	h.replay3D = svc
	return h
}

// notifyReplay3D passe à la scène le réglage qui vient d'être enregistré, après la prise en compte à chaud du
// dossier des fichiers 3D (la scène lit le dossier effectif). Une scène qui ne s'ouvre pas est journalisée par
// le service : le PATCH est déjà enregistré et reste réussi.
func (h *SettingsHandler) notifyReplay3D(ctx context.Context, req *domain.UpdateSettingsRequest, prev, next *settings_platform.AppSettings) {
	if h.replay3D == nil || req.Replay3D == nil {
		return
	}
	h.replay3D.SettingsChanged(ctx, prev.Replay3D, next.Replay3D)
}
