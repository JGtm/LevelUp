// Package handlers_test — replay_test.go : tests unitaires ReplayHandler.
package handlers_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/api/middleware"
	"levelup/go-api/internal/domain/replaydoc"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// mockReplayService implémente port.ReplayService.
type mockReplayService struct {
	doc replaydoc.ReplayDocument
	err error
	// cadenceStale : le verdict de fraîcheur de cadence que le SERVICE rend avec le document.
	cadenceStale bool
	// bg / image / bgErr : le fond de carte, indépendant de l'artefact — un rejeu peut
	// exister sans fond, et le contraire n'a pas de sens.
	bg    *replaydoc.MapBackground
	image []byte
	// imageContentType : type MIME rendu par MapBackgroundImage. Vide == "image/png", le
	// défaut historique — un mock existant qui ne le fixe pas continue de décrire un PNG.
	imageContentType string
	bgErr            error
	// callouts / calloutsErr : les zones nommées, indépendantes du fond ET de l'artefact.
	callouts    *replaydoc.MapCalloutsEntry
	calloutsErr error
	// forecast / forecastErr : la prevision de reapparition, independante du document.
	forecast    replaydoc.SpawnForecast
	forecastErr error
	// bgMap / imageMap / bgMapErr : le fond servi PAR CARTE (grille de l'onglet Tactique).
	// Champs DISTINCTS de ceux par match, et c'est le point : si les deux entrées
	// partageaient leur double, rien ne prouverait que le handler appelle la bonne.
	// `vuMapID` retient ce que le handler a transmis au service.
	bgMap    *replaydoc.MapBackground
	imageMap []byte
	// imageMapContentType : jumeau de imageContentType, pour le fond servi par carte.
	imageMapContentType string
	bgMapErr            error
	vuMapID             string
	// planErr : l'erreur des deux images plan (par match et par carte).
	planErr error
	// reliefErr : l'erreur des quatre lectures du relief (images et données, par match et par carte).
	reliefErr error
	// vue3dErr : l'erreur de la lecture de l'image « Vue 3D » ; vue3dPutErr : celle du dépôt, dont `vue3dPut` retient
	// ce que le handler a transmis au service.
	vue3dErr    error
	vue3dPutErr error
	vue3dPut    *port.MapVue3DUpload
}

// contentTypeOuDefaut rend "image/png" quand aucun type n'a été fixé explicitement — le
// défaut historique du mock, pour ne pas réécrire tous ses appelants existants.
func contentTypeOuDefaut(ct string) string {
	if ct == "" {
		return "image/png"
	}
	return ct
}

func (m *mockReplayService) GetReplay(_ context.Context, _ string) (port.ServedReplay, error) {
	return port.ServedReplay{ReplayDocument: m.doc, CadenceStale: m.cadenceStale}, m.err
}

func (m *mockReplayService) MapBackground(_ context.Context, _ string) (*replaydoc.MapBackground, error) {
	return m.bg, m.bgErr
}

func (m *mockReplayService) MapBackgroundImage(_ context.Context, _ string) ([]byte, string, error) {
	return m.image, contentTypeOuDefaut(m.imageContentType), m.bgErr
}

func (m *mockReplayService) MapBackgroundForMap(_ context.Context, mapID string) (*replaydoc.MapBackground, error) {
	m.vuMapID = mapID
	return m.bgMap, m.bgMapErr
}

func (m *mockReplayService) MapBackgroundImageForMap(_ context.Context, mapID string) ([]byte, string, error) {
	m.vuMapID = mapID
	return m.imageMap, contentTypeOuDefaut(m.imageMapContentType), m.bgMapErr
}

// MapBackgroundPlanImage et sa jumelle par carte rendent des octets distincts de ceux du fond : un
// handler qui servirait le fond à la place du plan se verrait.
func (m *mockReplayService) MapBackgroundPlanImage(_ context.Context, _ string) ([]byte, string, error) {
	return []byte("plan-match"), "image/webp", m.planErr
}

func (m *mockReplayService) MapBackgroundPlanImageForMap(_ context.Context, mapID string) ([]byte, string, error) {
	m.vuMapID = mapID
	return []byte("plan-carte"), "image/webp", m.planErr
}

// Les quatre lectures du relief rendent des octets distincts de ceux du fond et du plan : un handler
// qui servirait le fond ou le plan à la place du relief se verrait.
func (m *mockReplayService) MapBackgroundReliefImage(_ context.Context, _ string) ([]byte, string, error) {
	return []byte("relief-match"), "image/webp", m.reliefErr
}

func (m *mockReplayService) MapBackgroundReliefImageForMap(_ context.Context, mapID string) ([]byte, string, error) {
	m.vuMapID = mapID
	return []byte("relief-carte"), "image/webp", m.reliefErr
}

func (m *mockReplayService) MapBackgroundReliefData(_ context.Context, _ string) ([]byte, error) {
	return []byte(`{"donnees":"match"}`), m.reliefErr
}

func (m *mockReplayService) MapBackgroundReliefDataForMap(_ context.Context, mapID string) ([]byte, error) {
	m.vuMapID = mapID
	return []byte(`{"donnees":"carte"}`), m.reliefErr
}

// MapBackgroundVue3DImage rend des octets distincts de ceux des autres fonds.
func (m *mockReplayService) MapBackgroundVue3DImage(_ context.Context, _ string) ([]byte, string, error) {
	return []byte("vue3d-match"), "image/webp", m.vue3dErr
}

// MapBackgroundVue3DImageForMap rend des octets distincts de ceux de la route du match.
func (m *mockReplayService) MapBackgroundVue3DImageForMap(_ context.Context, mapID string) ([]byte, string, error) {
	m.vuMapID = mapID
	return []byte("vue3d-carte"), "image/webp", m.vue3dErr
}

func (m *mockReplayService) StoreMapBackgroundVue3D(_ context.Context, _ string, up port.MapVue3DUpload) error {
	m.vue3dPut = &up
	return m.vue3dPutErr
}

func (m *mockReplayService) SpawnForecast(_ context.Context, _ string) (replaydoc.SpawnForecast, error) {
	return m.forecast, m.forecastErr
}

func (m *mockReplayService) MapCallouts(_ context.Context, _ string) (*replaydoc.MapCalloutsEntry, error) {
	return m.callouts, m.calloutsErr
}

// IsAvailable : le mock rend « disponible » exactement quand GetReplay rendrait un
// document — la présence et la lecture ne peuvent pas diverger dans un test.
func (m *mockReplayService) IsAvailable(_ context.Context, _ string) bool {
	return m.err == nil
}

// AvailableSet : même règle que IsAvailable — le mock ne connaît qu'un match, il
// rend l'ensemble vide (aucun tableau de matchs n'est servi par ce handler).
func (m *mockReplayService) AvailableSet(_ context.Context) (port.ReplayAvailability, error) {
	return port.ReplayAvailability{}, nil
}

func newReplayRouter(factory handlers.ServiceFactory[port.ReplayService]) *chi.Mux {
	r := chi.NewRouter()
	h := handlers.NewReplayHandler(factory, nil)
	r.Route("/players/{player_slug}", func(r chi.Router) {
		h.Mount(r)
	})
	return r
}

// doReplayGet émet un GET sur la route du rejeu d'un match.
func doReplayGet(r *chi.Mux, slug, matchID string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/players/"+slug+"/matches/"+matchID+"/replay", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestReplayHandler_OK(t *testing.T) {
	mock := &mockReplayService{doc: replaydoc.ReplayDocument{
		SchemaVersion: replay.SchemaVersion, MatchID: "000d5950", TitleSlug: "halo_infinite",
		FrameCount: 2,
		Tracks:     []replaydoc.Track{{Slot: 665, Team: -1, Points: []replaydoc.Point{{T: 0, X: 1, Y: 2}}}},
	}}
	factory := func(_ context.Context, slug string) (port.ReplayService, error) {
		if slug != testPlayerSlug {
			return nil, errors.New("player_not_found")
		}
		return mock, nil
	}
	w := doReplayGet(newReplayRouter(factory), testPlayerSlug, "000d5950")
	if w.Code != http.StatusOK {
		t.Fatalf("attendu 200, obtenu %d: %s", w.Code, w.Body.String())
	}
	var got replaydoc.ReplayDocument
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("réponse illisible: %v", err)
	}
	if got.MatchID != "000d5950" || len(got.Tracks) != 1 || got.Tracks[0].Slot != 665 {
		t.Errorf("document inattendu: %+v", got)
	}
}

// TestReplayHandler_LatestSchemaVersionHeader — la réponse porte la version COURANTE du
// producteur (`games/halo_infinite/film/replay.SchemaVersion`) en en-tête, DISTINCTE du `schemaVersion` du
// corps (celui de l'ARTEFACT LU). Un artefact cuit sous une version ancienne (42 ici) doit
// laisser les deux nombres diverger : c'est exactement ce que le badge admin lit pour dire
// « à jour » ou « à recuire » (lot A, 2026-09-11).
func TestReplayHandler_LatestSchemaVersionHeader(t *testing.T) {
	const artefactAncien = 42
	mock := &mockReplayService{doc: replaydoc.ReplayDocument{
		SchemaVersion: artefactAncien, MatchID: "000d5950", TitleSlug: "halo_infinite",
	}}
	factory := func(_ context.Context, slug string) (port.ReplayService, error) {
		if slug != testPlayerSlug {
			return nil, errors.New("player_not_found")
		}
		return mock, nil
	}
	w := doReplayGet(newReplayRouter(factory), testPlayerSlug, "000d5950")
	if w.Code != http.StatusOK {
		t.Fatalf("attendu 200, obtenu %d: %s", w.Code, w.Body.String())
	}
	got := w.Header().Get(middleware.ReplayLatestSchemaHeader)
	want := strconv.Itoa(replay.SchemaVersion)
	if got != want {
		t.Errorf("X-Replay-Latest-Schema-Version = %q, attendu %q (libs/film/replay.SchemaVersion)",
			got, want)
	}
	var body replaydoc.ReplayDocument
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("réponse illisible: %v", err)
	}
	if body.SchemaVersion != artefactAncien {
		t.Errorf("schemaVersion du corps = %d, attendu %d (version de l'ARTEFACT LU, "+
			"jamais remplacée par la version courante)", body.SchemaVersion, artefactAncien)
	}
}

func TestReplayHandler_NotAvailable(t *testing.T) {
	mock := &mockReplayService{err: port.ErrReplayNotAvailable}
	factory := func(_ context.Context, _ string) (port.ReplayService, error) { return mock, nil }
	w := doReplayGet(newReplayRouter(factory), testPlayerSlug, "sans-artefact")
	if w.Code != http.StatusNotFound {
		t.Fatalf("attendu 404, obtenu %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "replay_not_available") {
		t.Errorf("code d'erreur attendu replay_not_available, body=%s", w.Body.String())
	}
}

func TestReplayHandler_PlayerNotFound(t *testing.T) {
	factory := func(_ context.Context, _ string) (port.ReplayService, error) {
		return nil, errors.New("player_not_found")
	}
	w := doReplayGet(newReplayRouter(factory), "inconnu", "000d5950")
	if w.Code != http.StatusNotFound {
		t.Fatalf("attendu 404, obtenu %d", w.Code)
	}
}

func TestReplayHandler_ServiceError(t *testing.T) {
	mock := &mockReplayService{err: errors.New("boom")}
	factory := func(_ context.Context, _ string) (port.ReplayService, error) { return mock, nil }
	w := doReplayGet(newReplayRouter(factory), testPlayerSlug, "000d5950")
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("attendu 500, obtenu %d", w.Code)
	}
}

// doReplayPath émet un GET sur un sous-chemin du rejeu.
func doReplayPath(r *chi.Mux, slug, matchID, suffixe string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet,
		"/players/"+slug+"/matches/"+matchID+"/replay"+suffixe, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// fondMock rend un service dont le fond de carte est celui de Cliffhanger.
func fondMock() *mockReplayService {
	return &mockReplayService{
		bg: &replaydoc.MapBackground{
			SchemaVersion: replay.MapBackgroundSchemaVersion,
			Module:        "ridgeline",
			Image:         "ridgeline.png",
			Calibration: replaydoc.MapBackgroundCalibration{
				MetersPerPixel: 0.092, OriginX: -57.3, OriginY: 78.87,
				WidthPx: 1633, HeightPx: 1627,
			},
		},
		image:            []byte("\x89PNG\r\n\x1a\nfaux"),
		imageContentType: "image/png",
	}
}

// TestReplayBackground_OK — le calage voyage entier : sans lui l'image ne se pose nulle part.
func TestReplayBackground_OK(t *testing.T) {
	factory := func(_ context.Context, _ string) (port.ReplayService, error) { return fondMock(), nil }
	w := doReplayPath(newReplayRouter(factory), testPlayerSlug, "000d5950", "/background")
	if w.Code != http.StatusOK {
		t.Fatalf("attendu 200, obtenu %d: %s", w.Code, w.Body.String())
	}
	var got replaydoc.MapBackground
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("réponse illisible: %v", err)
	}
	if got.Module != "ridgeline" || got.Calibration.WidthPx != 1633 || got.Calibration.MetersPerPixel != 0.092 {
		t.Errorf("calage incomplet: %+v", got)
	}
}

// TestReplayBackgroundImage_OK — les octets sortent tels quels, avec le Content-Type
// RENDU PAR LE SERVICE (étape 2 : le client web ne doit pas avoir à connaître le format,
// D4, et la route reste `background.png` quel que soit le format réellement servi).
//
// PNG et WebP en table : ce test ne suppose plus un format, il lit celui que le service
// déclare et vérifie que le handler le répercute tel quel, sans jamais le remplacer par
// une valeur en dur.
func TestReplayBackgroundImage_OK(t *testing.T) {
	cas := []struct {
		nom         string
		octets      []byte
		contentType string
	}{
		{"PNG", []byte("\x89PNG\r\n\x1a\nfaux"), "image/png"},
		{"WebP", []byte("RIFF\x00\x00\x00\x00WEBPVP8Lfaux"), "image/webp"},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			mock := fondMock()
			mock.image = c.octets
			mock.imageContentType = c.contentType
			factory := func(_ context.Context, _ string) (port.ReplayService, error) { return mock, nil }
			w := doReplayPath(newReplayRouter(factory), testPlayerSlug, "000d5950", "/background.png")
			if w.Code != http.StatusOK {
				t.Fatalf("attendu 200, obtenu %d: %s", w.Code, w.Body.String())
			}
			if ct := w.Header().Get("Content-Type"); ct != c.contentType {
				t.Errorf("Content-Type = %q, attendu %q", ct, c.contentType)
			}
			if w.Body.String() != string(c.octets) {
				t.Errorf("les octets servis ne sont pas ceux du service: %q", w.Body.String())
			}
		})
	}
}

// TestReplayBackground_NotAvailable — une carte sans fond figé est un cas NORMAL : 404
// nommé, sur les deux routes, jamais un 500.
func TestReplayBackground_NotAvailable(t *testing.T) {
	mock := &mockReplayService{bgErr: port.ErrMapBackgroundNotAvailable}
	factory := func(_ context.Context, _ string) (port.ReplayService, error) { return mock, nil }
	for _, suffixe := range []string{"/background", "/background.png"} {
		w := doReplayPath(newReplayRouter(factory), testPlayerSlug, "000d5950", suffixe)
		if w.Code != http.StatusNotFound {
			t.Errorf("%s: attendu 404, obtenu %d", suffixe, w.Code)
		}
		if !strings.Contains(w.Body.String(), "map_background_not_available") {
			t.Errorf("%s: code attendu map_background_not_available, body=%s", suffixe, w.Body.String())
		}
	}
}

// calloutsMock rend un service dont les zones nommées sont celles de Cliffhanger.
func calloutsMock() *mockReplayService {
	return &mockReplayService{
		callouts: &replaydoc.MapCalloutsEntry{
			Module:     "ridgeline",
			Provenance: replay.CalloutsProvenanceDecoupe,
			Zones: []replaydoc.CalloutZone{{
				VolumeIndex: 10, Name: "ridgeline horses", Text: i18n.Text{i18n.LocaleEN: "Horseshoe", i18n.LocaleFR: "Fer à cheval"},
				X: 19, Y: 10, Z: 1, ZBottom: -0.2, ZTop: 11,
				Polygon: [][2]float64{{14.8, 7.5}, {23.8, 7.5}, {23.8, 15.3}},
			}},
		},
	}
}

// TestReplayCallouts_OK — l'entrée voyage entière : polygones monde + libellés FR/EN.
func TestReplayCallouts_OK(t *testing.T) {
	factory := func(_ context.Context, _ string) (port.ReplayService, error) { return calloutsMock(), nil }
	w := doReplayPath(newReplayRouter(factory), testPlayerSlug, "000d5950", "/callouts")
	if w.Code != http.StatusOK {
		t.Fatalf("attendu 200, obtenu %d: %s", w.Code, w.Body.String())
	}
	var got replaydoc.MapCalloutsEntry
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("réponse illisible: %v", err)
	}
	if got.Module != "ridgeline" || len(got.Zones) != 1 || got.Zones[0].Text[i18n.LocaleFR] != "Fer à cheval" ||
		len(got.Zones[0].Polygon) != 3 {
		t.Errorf("entrée incomplète: %+v", got)
	}
}

// TestReplayCallouts_NotAvailable — une carte sans zones nommées (Forge) est un cas
// NORMAL : 404 nommé, jamais un 500.
func TestReplayCallouts_NotAvailable(t *testing.T) {
	mock := &mockReplayService{calloutsErr: port.ErrMapCalloutsNotAvailable}
	factory := func(_ context.Context, _ string) (port.ReplayService, error) { return mock, nil }
	w := doReplayPath(newReplayRouter(factory), testPlayerSlug, "000d5950", "/callouts")
	if w.Code != http.StatusNotFound {
		t.Fatalf("attendu 404, obtenu %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "map_callouts_not_available") {
		t.Errorf("code attendu map_callouts_not_available, body=%s", w.Body.String())
	}
}

// TestReplayBackground_PlayerNotFound — la résolution du joueur précède tout le reste.
func TestReplayBackground_PlayerNotFound(t *testing.T) {
	factory := func(_ context.Context, _ string) (port.ReplayService, error) {
		return nil, errors.New("player_not_found")
	}
	for _, suffixe := range []string{"/background", "/background.png"} {
		w := doReplayPath(newReplayRouter(factory), "inconnu", "000d5950", suffixe)
		if w.Code != http.StatusNotFound {
			t.Errorf("%s: attendu 404, obtenu %d", suffixe, w.Code)
		}
	}
}

// TestReplayHandler_CadenceStaleHeader — le SERVEUR dit si le pas du document servi n'est plus le pas de
// cuisson courant ; le badge admin recopie ce verdict. Le service le décide et le rend avec le document
// (la règle se teste dans le service) : le handler ne fait que l'encoder en en-tête, sans le recalculer
// du pas du document.
func TestReplayHandler_CadenceStaleHeader(t *testing.T) {
	cas := []struct {
		nom     string
		verdict bool
		pas     int
		veut    string
	}{
		{"verdict périmé", true, 33, "true"},
		{"verdict à jour", false, 100, "false"},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			mock := &mockReplayService{cadenceStale: c.verdict, doc: replaydoc.ReplayDocument{
				SchemaVersion: replay.SchemaVersion, MatchID: "000d5950", TitleSlug: "halo_infinite", FrameIntervalMS: c.pas,
			}}
			factory := func(_ context.Context, _ string) (port.ReplayService, error) { return mock, nil }
			w := doReplayGet(newReplayRouter(factory), testPlayerSlug, "000d5950")
			if w.Code != http.StatusOK {
				t.Fatalf("attendu 200, obtenu %d: %s", w.Code, w.Body.String())
			}
			if got := w.Header().Get(middleware.ReplayCadenceStaleHeader); got != c.veut {
				t.Errorf("%s = %q, attendu %q", middleware.ReplayCadenceStaleHeader, got, c.veut)
			}
		})
	}
}
