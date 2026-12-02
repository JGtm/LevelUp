package handlers

// replay_vue3d.go — le dépôt de l'image « Vue 3D » d'une carte (application de bureau).
//
//	PUT /players/{player_slug}/matches/{match_id}/replay/background.vue3d
//	    ?meters_per_pixel=&origin_x=&origin_y=&width_px=&height_px=      204  image rangée
//
// Le corps est l'image elle-même (PNG ou WebP, `Content-Type` de l'image) que la scène 3D de la page a rendue au
// calage du fond ; les cinq paramètres sont le calage que la page avait lu et auquel elle a rendu. La lecture de
// l'image n'a pas de route à elle : c'est `background.png?variante=vue3d` (replay.go).
//
// Route chi NUE, comme les images du fond : la charge utile est binaire. Montée seulement sous la capacité de
// déploiement UseGameInstall (server_replay_3d.go) : l'hébergé n'a pas la route. Le handler décode, borne et
// traduit ; le contrôle de l'image, du calage et le rangement sont du service.

import (
	"errors"
	"io"
	"math"
	"mime"
	"net/http"
	"net/url"
	"strconv"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/port"
)

// tailleMaxImageVue3D borne le corps d'un dépôt : un WebP de grande carte pèse environ 0,5 Mo, un PNG de la plus
// grande (2634 x 2464) quelques mégaoctets. Au-delà, le corps est refusé sans être lu en entier.
const tailleMaxImageVue3D = 24 << 20

// MountVue3D enregistre la route de dépôt de l'image « Vue 3D » sur le sous-routeur du rejeu. Appelée seulement sous la
// capacité du bureau : sans elle, la route n'existe pas (404).
func (h *ReplayHandler) MountVue3D(r chi.Router) {
	r.Put("/matches/{match_id}/replay/background.vue3d", h.handlePutBackgroundVue3D)
}

// handlePutBackgroundVue3D reçoit l'image « Vue 3D » de la carte du match et la fait ranger par le service.
func (h *ReplayHandler) handlePutBackgroundVue3D(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	slug := chi.URLParam(r, "player_slug")
	matchID := chi.URLParam(r, "match_id")
	svc, err := h.newSvc(ctx, slug)
	if err != nil {
		writeErrorFrom(ctx, w, http.StatusNotFound, "player_not_found", err)
		return
	}
	if matchID == "" {
		writeError(ctx, w, http.StatusBadRequest, "missing_match_id", "match_id est requis")
		return
	}
	cal, ok := calageVue3DDeLaRequete(r.URL.Query())
	if !ok {
		writeError(ctx, w, http.StatusBadRequest, "invalid_request",
			"calage attendu : meters_per_pixel, origin_x, origin_y, width_px, height_px")
		return
	}
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil {
		writeError(ctx, w, http.StatusUnsupportedMediaType, "unsupported_media_type",
			"Content-Type attendu : image/webp ou image/png")
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, tailleMaxImageVue3D))
	if err != nil {
		var trop *http.MaxBytesError
		if errors.As(err, &trop) {
			writeError(ctx, w, http.StatusRequestEntityTooLarge, "payload_too_large", "image trop grande")
			return
		}
		writeError(ctx, w, http.StatusBadRequest, "invalid_request", "corps illisible")
		return
	}
	err = svc.StoreMapBackgroundVue3D(ctx, matchID, port.MapVue3DUpload{Calibration: cal, ContentType: contentType, Data: data})
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, port.ErrMapBackgroundNotAvailable):
		writeError(ctx, w, http.StatusNotFound, "map_background_not_available", "aucun fond de carte pour ce match")
	case errors.Is(err, port.ErrMapVue3DStale):
		writeError(ctx, w, http.StatusConflict, "map_vue3d_stale_calibration",
			"background calibration changed: read the background again before rendering")
	case errors.Is(err, port.ErrMapVue3DInvalid):
		writeError(ctx, w, http.StatusUnprocessableEntity, "map_vue3d_invalid_image",
			"image PNG ou WebP aux dimensions du calage attendue")
	default:
		writeErrorFrom(ctx, w, http.StatusInternalServerError, "replay_error", err)
	}
}

// calageVue3DDeLaRequete lit les cinq paramètres du calage ; faux quand l'un manque, n'est pas un nombre fini ou que
// les dimensions ne sont pas des entiers positifs.
func calageVue3DDeLaRequete(q url.Values) (port.MapVue3DCalibration, bool) {
	var c port.MapVue3DCalibration
	floats := []struct {
		nom string
		dst *float64
	}{{"meters_per_pixel", &c.MetersPerPixel}, {"origin_x", &c.OriginX}, {"origin_y", &c.OriginY}}
	for _, f := range floats {
		v, err := strconv.ParseFloat(q.Get(f.nom), 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return port.MapVue3DCalibration{}, false
		}
		*f.dst = v
	}
	ints := []struct {
		nom string
		dst *int
	}{{"width_px", &c.WidthPx}, {"height_px", &c.HeightPx}}
	for _, f := range ints {
		v, err := strconv.Atoi(q.Get(f.nom))
		if err != nil || v <= 0 {
			return port.MapVue3DCalibration{}, false
		}
		*f.dst = v
	}
	return c, true
}
