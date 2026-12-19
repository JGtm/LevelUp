package handlers

// desktop_clips_video.go — le dépôt du MP4 d'un clip : PUT /api/v1/desktop/clips/render/{job_id}/video?claim=<jeton>, corps
// brut `video/mp4` en flux. Le fichier n'est jamais tenu en mémoire : le service l'écrit dans un fichier temporaire du
// dossier des médias, plafonné à [domain.ClipMaxBytes], et en contrôle la tête (un MP4 commence par sa boîte `ftyp`).
//
// Modèle : le PUT en flux de `serve_exports.go` chez le contributeur de la scène 3D, avec les gardes de LevelUp : type
// annoncé, taille annoncée, plafond du corps, prise du rendu.

import (
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/domain"
)

const (
	// clipVideoMediaType : le seul type de corps accepté.
	clipVideoMediaType = "video/mp4"
	// clipBodyReadBudget : le délai de lecture du corps d'un clip, reporté à l'arrivée de la requête : le plafond du
	// serveur (une requête ordinaire) serait trop court pour un fichier de plusieurs dizaines de Mo.
	clipBodyReadBudget = 2 * time.Minute
	// clipBodySlack : la marge au-dessus du plafond du fichier que le lecteur de corps tolère avant de couper ; le
	// service applique le plafond exact.
	clipBodySlack = 4096
	// clipClaimParam : le paramètre de requête qui porte le jeton de la prise.
	clipClaimParam = "claim"
)

// MountVideo enregistre le dépôt du MP4 (route chi brute : un corps non JSON, hors des routes Huma).
func (h *DesktopClipsHandler) MountVideo(r chi.Router) {
	r.Put(clipsRenderVideoRoute, h.PutVideo)
}

// PutVideo reçoit le MP4 d'un clip. 204 sans corps une fois le média rangé ; 404 clip inconnu ; 409 prise perdue ; 413 trop volumineux ;
// 415 type refusé (annoncé ou contenu) ; 503 file non reliée.
func (h *DesktopClipsHandler) PutVideo(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != clipVideoMediaType {
		writeError(ctx, w, http.StatusUnsupportedMediaType, codeClipBadType, "body must be "+clipVideoMediaType)
		return
	}
	if r.ContentLength > domain.ClipMaxBytes {
		writeError(ctx, w, http.StatusRequestEntityTooLarge, codeClipTooLarge, "clip trop volumineux")
		return
	}
	if err := http.NewResponseController(w).SetReadDeadline(time.Now().Add(clipBodyReadBudget)); err != nil {
		slog.WarnContext(ctx, "clips: échéance de lecture du corps non reportée", "err", err)
	}
	r.Body = http.MaxBytesReader(w, r.Body, domain.ClipMaxBytes+clipBodySlack)

	err := h.queue.Receive(ctx, chi.URLParam(r, "job_id"), r.URL.Query().Get(clipClaimParam), r.Body)
	if err != nil {
		refuseClipVideo(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// refuseClipVideo écrit le refus du dépôt : la cause va au journal, le client reçoit un code.
func refuseClipVideo(w http.ResponseWriter, r *http.Request, err error) {
	ctx := r.Context()
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge) || errors.Is(err, domain.ErrClipTooLarge):
		writeErrorFrom(ctx, w, http.StatusRequestEntityTooLarge, codeClipTooLarge, err)
	case errors.Is(err, domain.ErrClipBadType):
		writeErrorFrom(ctx, w, http.StatusUnsupportedMediaType, codeClipBadType, err)
	case errors.Is(err, domain.ErrClipNotFound):
		writeErrorFrom(ctx, w, http.StatusNotFound, codeClipNotFound, err)
	case errors.Is(err, domain.ErrClipClaimLost):
		writeErrorFrom(ctx, w, http.StatusConflict, codeClipClaimLost, err)
	case errors.Is(err, domain.ErrClipUnavailable):
		writeErrorFrom(ctx, w, http.StatusServiceUnavailable, codeClipsUnavailable, err)
	case errors.Is(err, os.ErrDeadlineExceeded):
		slog.WarnContext(ctx, "clips: corps du clip non reçu dans son délai", "err", err)
		writeErrorFrom(ctx, w, http.StatusServiceUnavailable, codeClipStoreError, err)
	default:
		writeErrorFrom(ctx, w, http.StatusInternalServerError, codeClipStoreError, err)
	}
}
