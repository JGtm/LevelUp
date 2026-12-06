package handlers

// settings_replay_artifacts.go : validation du réglage `replay_artifacts_dir` (dossier partagé des
// rejeux 2D). Le réglage ne déplace rien : le dossier est lu au démarrage (internal/config) et les
// rejeux déjà cuits restent à leur place ; le serveur les régénère dans le nouveau dossier, rangé par
// empreinte des couches (title.Roots.ReplayArtifactsDir).

import (
	"context"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"

	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/api/middleware"
	"levelup/go-api/internal/authz"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
)

const codeReplayArtifactsNotAbsolute = "replay_artifacts_not_absolute"

// validateReplayArtifacts refuse un dossier non absolu et réserve le réglage à l'administrateur
// quand les comptes sont appliqués. Vide = emplacement par défaut, toujours admis.
func (h *SettingsHandler) validateReplayArtifacts(ctx context.Context, req *domain.UpdateSettingsRequest) error {
	if req.ReplayArtifactsDir == nil {
		return nil
	}
	if h.cfg.Capabilities.UseAccounts && !authz.IsAdmin(middleware.GetSession(ctx), h.users) {
		slog.WarnContext(ctx, "settings: réglage du dossier des rejeux 2D refusé (admin requis)")
		return humacore.NewError(http.StatusForbidden, "admin_required",
			"Seul un administrateur peut modifier le dossier des rejeux 2D.")
	}
	dir := strings.TrimSpace(*req.ReplayArtifactsDir)
	if dir != "" && !filepath.IsAbs(dir) {
		return humacore.NewError(http.StatusBadRequest, codeReplayArtifactsNotAbsolute,
			i18n.Msg(i18n.FromContext(ctx), "settings.replay_artifacts.not_absolute", nil))
	}
	*req.ReplayArtifactsDir = dir
	return nil
}
