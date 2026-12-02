// Package handlers — scene3d.go : le montage de la scène du rejeu 3D sous /api/v1/scene3d/ (application de
// bureau). La scène a son propre serveur de fichiers ; ce handler ne fait que le monter : le préfixe est
// retiré avant de passer la requête, et la session de LevelUp se contrôle avant lui : Mount se pose sur un routeur
// déjà derrière RequireAuth.
//
// Une requête que la scène ne peut pas servir reçoit 404 : scène non ouverte (réglage inactif, jeu absent,
// scène non compilée) ou titre sans la capacité `film.replay_3d`. Les routes que la scène ne connaît pas
// (connexion, liste de matchs) répondent 404 de son côté : elle ne porte que ce que sa page lit.
package handlers

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/ctxkeys"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
)

// Scene3DMountPath est le segment sous lequel la scène se monte, sous le préfixe de l'API.
const Scene3DMountPath = "/scene3d"

// codeScene3DUnavailable est le code du 404 d'une scène qui ne sert pas cette requête.
const codeScene3DUnavailable = "scene3d_unavailable"

// errScene3DClosed : aucune scène n'est ouverte dans ce processus (cause journalisée, jamais envoyée au client).
var errScene3DClosed = errors.New("scene3d: no scene open")

// Scene3DHandler monte la scène du rejeu 3D.
type Scene3DHandler struct {
	svc           port.Replay3DService
	titleSupports func(titleSlug string) bool
	prefix        string
}

// NewScene3DHandler crée le handler. titleSupports dit si un titre porte la capacité `film.replay_3d` ;
// basePath est le préfixe de l'API (« /api/v1 ») sous lequel Mount monte la route.
func NewScene3DHandler(svc port.Replay3DService, titleSupports func(titleSlug string) bool, basePath string) *Scene3DHandler {
	return &Scene3DHandler{svc: svc, titleSupports: titleSupports, prefix: basePath + Scene3DMountPath}
}

// Mount enregistre la scène à tous ses chemins, toutes méthodes (ses routes mutatrices portent leur propre
// contrôle d'origine, [middleware.OriginAllowed]). Hors du contrat OpenAPI : ce sont les routes de la scène,
// pas celles de LevelUp.
func (h *Scene3DHandler) Mount(r chi.Router) {
	r.Handle(Scene3DMountPath+"/*", http.StripPrefix(h.prefix, http.HandlerFunc(h.serve)))
}

func (h *Scene3DHandler) serve(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	slug := ctxkeys.TitleSlug(ctx)
	if slug == "" {
		slug = titlePkg.DefaultSlug
	}
	if !h.titleSupports(slug) {
		err := fmt.Errorf("%w: %s for title %s", games.ErrCapabilityNotSupported, games.CapFilmReplay3D, slug)
		writeErrorFrom(ctx, w, http.StatusNotFound, codeScene3DUnavailable, err)
		return
	}
	if !h.svc.ServeScene(w, r) {
		writeErrorFrom(ctx, w, http.StatusNotFound, codeScene3DUnavailable, errScene3DClosed)
	}
}
