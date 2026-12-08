package handlers_test

// background_vue3d_test.go — L'IMAGE « VUE 3D » : lue par `?variante=vue3d` sur la route du rejeu d'un match et sur
// celle de l'onglet Tactique, déposée par `PUT .../background.vue3d` (route montée seulement au bureau).
//
// Ce que ces tests cadenassent : la lecture passe par sa propre méthode du service ; une image absente ou périmée est
// l'absence normale d'un fond (404) ; la route de la carte sert la même variante avec le même cache ; l'image se
// revalide à chaque lecture (elle se refait sous la même adresse) ; le dépôt borne le corps, contrôle le type, exige le calage et
// traduit les refus du service en codes ; sans le montage de la capacité, la route n'existe pas.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/port"
)

const calageVue3DRequete = "?meters_per_pixel=0.092&origin_x=-57.3&origin_y=78.87&width_px=1633&height_px=1627"

// newReplayRouterVue3D monte les routes du rejeu avec, ou sans, le dépôt de l'image « Vue 3D » (la capacité du bureau).
func newReplayRouterVue3D(mock *mockReplayService, capable bool) *chi.Mux {
	factory := func(_ context.Context, _ string) (port.ReplayService, error) { return mock, nil }
	r := chi.NewRouter()
	h := handlers.NewReplayHandler(factory, nil)
	r.Route("/players/{player_slug}", func(r chi.Router) {
		h.Mount(r)
		if capable {
			h.MountVue3D(r)
		}
	})
	return r
}

func putVue3D(r *chi.Mux, query, contentType, corps string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPut,
		"/players/"+testPlayerSlug+"/matches/000d5950/replay/background.vue3d"+query, strings.NewReader(corps))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestFondParMatch_VarianteVue3DServieEtRevalidee(t *testing.T) {
	r := newReplayRouterVue3D(fondMock(), true)
	w := doReplayPath(r, testPlayerSlug, "000d5950", "/background.png?variante=vue3d")
	if w.Code != http.StatusOK || w.Body.String() != "vue3d-match" {
		t.Fatalf("variante=vue3d : %d %q, attendu 200 \"vue3d-match\"", w.Code, w.Body.String())
	}
	if w.Header().Get("ETag") == "" || w.Header().Get("Cache-Control") != "private, no-cache" {
		t.Errorf("l'image Vue 3D se revalide (ETag, no-cache) : %v", w.Header())
	}
	if w = doReplayPath(r, testPlayerSlug, "000d5950", "/background.png?variante=relief"); w.Body.String() != "relief-match" {
		t.Errorf("variante=relief : %q, la Vue 3D ne doit pas la remplacer", w.Body.String())
	}
}

func TestFondParMatch_Vue3DAbsenteEstUnFondAbsent(t *testing.T) {
	mock := fondMock()
	mock.vue3dErr = port.ErrMapBackgroundNotAvailable
	r := newReplayRouterVue3D(mock, true)
	w := doReplayPath(r, testPlayerSlug, "000d5950", "/background.png?variante=vue3d")
	if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "map_background_not_available") {
		t.Errorf("%d %s, attendu 404 map_background_not_available", w.Code, w.Body.String())
	}
}

// La route de l'onglet Tactique sert la même variante, avec le même cache de revalidation, sans le montage du dépôt
// (profil hébergé : lecture partout, écriture au bureau).
func TestFondParCarte_VarianteVue3DServieEtRevalidee(t *testing.T) {
	mock := fondMock()
	w := appel(t, routeurFond(mock), "/players/JGtm/tactical/streets/background.png?variante=vue3d")
	if w.Code != http.StatusOK || w.Body.String() != "vue3d-carte" {
		t.Fatalf("tactique variante=vue3d : %d %q, attendu 200 \"vue3d-carte\"", w.Code, w.Body.String())
	}
	if mock.vuMapID != "streets" {
		t.Errorf("map_id transmis = %q, attendu streets", mock.vuMapID)
	}
	if w.Header().Get("ETag") == "" || w.Header().Get("Cache-Control") != "private, no-cache" {
		t.Errorf("l'image Vue 3D se revalide (ETag, no-cache) : %v", w.Header())
	}
	// Les autres variantes gardent le cache d'une heure et leur propre image.
	w = appel(t, routeurFond(fondMock()), "/players/JGtm/tactical/streets/background.png?variante=relief")
	if w.Body.String() != "relief-carte" || w.Header().Get("Cache-Control") != "private, max-age=3600" {
		t.Errorf("variante=relief : %q %v", w.Body.String(), w.Header())
	}
}

func TestFondParCarte_Vue3DAbsenteEstUnFondAbsent(t *testing.T) {
	mock := fondMock()
	mock.vue3dErr = port.ErrMapBackgroundNotAvailable
	w := appel(t, routeurFond(mock), "/players/JGtm/tactical/streets/background.png?variante=vue3d")
	if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "map_background_not_available") {
		t.Errorf("%d %s, attendu 404 map_background_not_available", w.Code, w.Body.String())
	}
}

// Une variante inconnue reste refusée sur la route de la carte.
func TestFondParCarte_VarianteInconnueRefusee(t *testing.T) {
	w := appel(t, routeurFond(fondMock()), "/players/JGtm/tactical/streets/background.png?variante=3d")
	if w.Code != http.StatusBadRequest {
		t.Errorf("tactique variante=3d : %d %s, attendu 400", w.Code, w.Body.String())
	}
}

func TestPutVue3D_RangeLImage(t *testing.T) {
	mock := fondMock()
	r := newReplayRouterVue3D(mock, true)
	w := putVue3D(r, calageVue3DRequete, "image/webp", "RIFFimage")
	if w.Code != http.StatusNoContent {
		t.Fatalf("dépôt : %d %s, attendu 204", w.Code, w.Body.String())
	}
	up := mock.vue3dPut
	if up == nil || string(up.Data) != "RIFFimage" || up.ContentType != "image/webp" {
		t.Fatalf("transmis au service : %+v", up)
	}
	want := port.MapVue3DCalibration{MetersPerPixel: 0.092, OriginX: -57.3, OriginY: 78.87, WidthPx: 1633, HeightPx: 1627}
	if up.Calibration != want {
		t.Errorf("calage transmis = %+v, attendu %+v", up.Calibration, want)
	}
}

func TestPutVue3D_Refus(t *testing.T) {
	grand := strings.Repeat("x", 24<<20+1)
	cas := []struct {
		nom, query, ct, corps string
		putErr                error
		code                  int
		codeErreur            string
	}{
		{"calage absent", "", "image/webp", "x", nil, http.StatusBadRequest, "invalid_request"},
		{"calage non numérique", "?meters_per_pixel=a&origin_x=0&origin_y=0&width_px=1&height_px=1", "image/webp", "x", nil, http.StatusBadRequest, "invalid_request"},
		{"dimension nulle", "?meters_per_pixel=1&origin_x=0&origin_y=0&width_px=0&height_px=1", "image/webp", "x", nil, http.StatusBadRequest, "invalid_request"},
		{"sans type de contenu", calageVue3DRequete, "", "x", nil, http.StatusUnsupportedMediaType, "unsupported_media_type"},
		{"corps trop grand", calageVue3DRequete, "image/png", grand, nil, http.StatusRequestEntityTooLarge, "payload_too_large"},
		{"fond absent", calageVue3DRequete, "image/png", "x", port.ErrMapBackgroundNotAvailable, http.StatusNotFound, "map_background_not_available"},
		{"calage périmé", calageVue3DRequete, "image/png", "x", port.ErrMapVue3DStale, http.StatusConflict, "map_vue3d_stale_calibration"},
		{"image invalide", calageVue3DRequete, "image/png", "x", port.ErrMapVue3DInvalid, http.StatusUnprocessableEntity, "map_vue3d_invalid_image"},
	}
	for _, c := range cas {
		mock := fondMock()
		mock.vue3dPutErr = c.putErr
		w := putVue3D(newReplayRouterVue3D(mock, true), c.query, c.ct, c.corps)
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.codeErreur) {
			t.Errorf("%s : %d %s, attendu %d %s", c.nom, w.Code, w.Body.String(), c.code, c.codeErreur)
		}
		if c.putErr == nil && mock.vue3dPut != nil {
			t.Errorf("%s : le service ne doit pas être appelé", c.nom)
		}
	}
}

// Hors du bureau, la route de dépôt n'est pas montée : ni 204 ni refus du service, une route inconnue.
func TestPutVue3D_SansLaCapaciteLaRouteNExistePas(t *testing.T) {
	mock := fondMock()
	w := putVue3D(newReplayRouterVue3D(mock, false), calageVue3DRequete, "image/webp", "RIFFimage")
	if w.Code != http.StatusNotFound && w.Code != http.StatusMethodNotAllowed {
		t.Errorf("sans capacité : %d, attendu 404 ou 405", w.Code)
	}
	if mock.vue3dPut != nil {
		t.Error("le service ne doit pas être atteint sans la capacité")
	}
}
