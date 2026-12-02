// server_replay_3d.go — le montage de la préparation du rejeu 3D : quatre routes sous le groupe du rejeu d'un joueur
// (état, demande, annulation, document complet de la scène) et deux routes de l'application de bureau (état
// d'ensemble, libération de la place). Seulement sous la capacité UseGameInstall : l'hébergé n'a ni les routes ni la
// scène.
package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/api/humacore"
	"levelup/go-api/internal/config"
	"levelup/go-api/internal/port"
)

// replay3DRoutes réunit ce que les routes `.../replay/3d/*` demandent au câblage.
type replay3DRoutes struct {
	control port.Replay3DControl
	// xuid donne le joueur du chemin, dont le jeton sert aux lectures de l'API Halo.
	xuid   handlers.PlayerXUIDResolver
	newDoc handlers.ServiceFactory[port.ReplayFullDocument]
	// supports dit si un titre porte la capacité `film.replay_3d`.
	supports func(titleSlug string) bool
	// participated est la garde de participation au match.
	participated func(http.Handler) http.Handler
}

// mountReplay3D monte les routes `.../replay/3d/*` sur le groupe du rejeu de /players/{player_slug} : elles héritent du
// titre actif, de l'authentification des écritures, de la propriété du joueur et de la capacité de rejeu du titre ;
// `participated` ajoute la garde de participation au match. Le handler refuse (404) un titre sans la capacité
// `film.replay_3d`.
func mountReplay3D(r chi.Router, cfg *config.AppConfig, rt replay3DRoutes, opts ...humacore.MountOption) {
	if !cfg.Capabilities.UseGameInstall {
		return
	}
	handlers.NewReplay3DHandler(rt.control, rt.xuid, rt.newDoc, rt.supports).Mount(r.With(rt.participated), opts...)
}

// mountReplayVue3D monte le dépôt de l'image « Vue 3D » d'une carte (`PUT .../replay/background.vue3d`) sur le groupe du
// rejeu, avec la garde de participation au match : bureau seulement (capacité UseGameInstall), l'hébergé n'a pas la
// route.
func mountReplayVue3D(r chi.Router, cfg *config.AppConfig, replay *handlers.ReplayHandler, participated func(http.Handler) http.Handler) {
	if !cfg.Capabilities.UseGameInstall {
		return
	}
	replay.MountVue3D(r.With(participated))
}

// mountDesktopReplay3D monte GET /desktop/replay-3d/state et POST /desktop/replay-3d/purge ; le cookie de la coquille
// est exigé par le garde racine.
func mountDesktopReplay3D(r chi.Router, cfg *config.AppConfig, control port.Replay3DControl, opts ...humacore.MountOption) {
	if cfg.Capabilities.UseGameInstall {
		handlers.NewDesktopReplay3DHandler(control).Mount(r, opts...)
	}
}
