// Package handlers_test — replay_3d_test.go : les routes de la préparation du rejeu 3D (état, demande, annulation,
// document complet) et celles de l'application de bureau (état d'ensemble, libération de la place).
package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

const match3D = "d3b0c0de-0000-4000-8000-000000000001"

// controle3D est la préparation 3D simulée : il note ce qu'on lui demande et rend ce qu'on lui donne.
type controle3D struct {
	state    domain.Replay3DMatchState
	err      error
	ref      port.Replay3DRef
	quality  string
	desktop  domain.Replay3DDesktopState
	purged   domain.Replay3DPurgeRequest
	purgeRes domain.Replay3DPurgeResult
}

func (c *controle3D) MatchState(_ context.Context, ref port.Replay3DRef) (domain.Replay3DMatchState, error) {
	c.ref = ref
	return c.state, c.err
}

func (c *controle3D) Prepare(_ context.Context, ref port.Replay3DRef, q string) (domain.Replay3DMatchState, error) {
	c.ref, c.quality = ref, q
	return c.state, c.err
}

func (c *controle3D) Cancel(_ context.Context, ref port.Replay3DRef, q string) (domain.Replay3DMatchState, error) {
	c.ref, c.quality = ref, q
	return c.state, c.err
}

func (c *controle3D) DesktopState(context.Context) (domain.Replay3DDesktopState, error) {
	return c.desktop, c.err
}

func (c *controle3D) Purge(_ context.Context, req domain.Replay3DPurgeRequest) (domain.Replay3DPurgeResult, error) {
	c.purged = req
	return c.purgeRes, c.err
}

type documentFixe struct {
	raw []byte
	err error
}

func (d documentFixe) GetFullReplay(context.Context, string) ([]byte, error) { return d.raw, d.err }

func routeur3D(c *controle3D, doc documentFixe, supports bool, xuid string) http.Handler {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			next.ServeHTTP(w, req.WithContext(ctxkeys.WithTitleSlug(req.Context(), "halo_infinite")))
		})
	})
	r.Route("/players/{player_slug}", func(r chi.Router) {
		handlers.NewReplay3DHandler(c,
			func(context.Context, string) (string, bool) { return xuid, xuid != "" },
			func(context.Context, string) (port.ReplayFullDocument, error) { return doc, nil },
			func(string) bool { return supports },
		).Mount(r)
	})
	handlers.NewDesktopReplay3DHandler(c).Mount(r)
	return r
}

func call(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func state3D() domain.Replay3DMatchState {
	return domain.Replay3DMatchState{
		Standard: domain.Replay3DQualityState{State: domain.Replay3DBuildQueued, Position: 3, Message: "file"},
		High:     domain.Replay3DQualityState{State: domain.Replay3DBuildAbsent},
	}
}

func TestReplay3D_EtatDuMatch(t *testing.T) {
	c := &controle3D{state: state3D()}
	w := call(routeur3D(c, documentFixe{}, true, "2533"), http.MethodGet, "/players/jgtm/matches/"+match3D+"/replay/3d/state", "")
	if w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	var got domain.Replay3DMatchState
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.Standard.Position != 3 || got.High.State != domain.Replay3DBuildAbsent {
		t.Errorf("corps = %s (%v)", w.Body.String(), err)
	}
	if c.ref != (port.Replay3DRef{TitleSlug: "halo_infinite", MatchID: match3D, XUID: "2533"}) {
		t.Errorf("référence transmise = %+v", c.ref)
	}
}

func TestReplay3D_DemandeEtAnnulationTransmettentLaQualite(t *testing.T) {
	c := &controle3D{state: state3D()}
	h := routeur3D(c, documentFixe{}, true, "2533")
	for _, route := range []string{"prepare", "cancel"} {
		c.quality = ""
		w := call(h, http.MethodPost, "/players/jgtm/matches/"+match3D+"/replay/3d/"+route, `{"quality":"high"}`)
		if w.Code != http.StatusOK || c.quality != "high" {
			t.Errorf("%s : %d %s, qualité %q", route, w.Code, w.Body.String(), c.quality)
		}
	}
}

// Un refus d'espace est un état rendu en 200, jamais une erreur.
func TestReplay3D_PlaceInsuffisanteRendue200(t *testing.T) {
	c := &controle3D{state: domain.Replay3DMatchState{
		Standard: domain.Replay3DQualityState{State: domain.Replay3DBuildNoSpace, MissingBytes: 2 << 30, Message: "Place insuffisante"},
	}}
	w := call(routeur3D(c, documentFixe{}, true, "2533"), http.MethodPost, "/players/jgtm/matches/"+match3D+"/replay/3d/prepare", `{"quality":"standard"}`)
	if w.Code != http.StatusOK || !bytes.Contains(w.Body.Bytes(), []byte(`"missing_bytes":2147483648`)) {
		t.Errorf("%d %s", w.Code, w.Body.String())
	}
}

func TestReplay3D_Refus(t *testing.T) {
	for _, tc := range []struct {
		nom      string
		err      error
		supports bool
		xuid     string
		status   int
		code     string
	}{
		{"qualité inconnue", domain.ErrReplay3DInvalidQuality, true, "2533", http.StatusBadRequest, "replay_3d_invalid_quality"},
		{"match inconnu", domain.ErrReplay3DUnknownMatch, true, "2533", http.StatusNotFound, "replay_3d_unknown_match"},
		{"sans rejeu 2D", domain.ErrReplay3DNoReplay, true, "2533", http.StatusConflict, "replay_3d_needs_replay"},
		{"scène fermée", domain.ErrReplay3DUnavailable, true, "2533", http.StatusServiceUnavailable, "replay_3d_unavailable_scene"},
		{"titre sans la capacité", nil, false, "2533", http.StatusNotFound, "replay_3d_unavailable_scene"},
		{"joueur sans xuid", nil, true, "", http.StatusNotFound, "replay_3d_player_unknown"},
		{"panne", errors.New("disque illisible"), true, "2533", http.StatusInternalServerError, "replay_3d_error"},
	} {
		t.Run(tc.nom, func(t *testing.T) {
			c := &controle3D{err: tc.err}
			w := call(routeur3D(c, documentFixe{}, tc.supports, tc.xuid), http.MethodGet, "/players/jgtm/matches/"+match3D+"/replay/3d/state", "")
			if w.Code != tc.status || dataErrCode(t, w.Body.String()) != tc.code {
				t.Errorf("%d %s, attendu %d %s", w.Code, w.Body.String(), tc.status, tc.code)
			}
			if tc.err != nil && bytes.Contains(w.Body.Bytes(), []byte(tc.err.Error())) {
				t.Errorf("le texte de l'erreur ne part jamais au client : %s", w.Body.String())
			}
		})
	}
}

func TestReplay3D_MatchMalForme400(t *testing.T) {
	w := call(routeur3D(&controle3D{}, documentFixe{}, true, "2533"), http.MethodGet, "/players/jgtm/matches/pas-un-match/replay/3d/state", "")
	if w.Code != http.StatusBadRequest {
		t.Errorf("%d %s", w.Code, w.Body.String())
	}
}

func TestReplay3D_Document(t *testing.T) {
	doc := `{"schemaVersion":128,"reloads":[1],"killCauses":[]}`
	path := "/players/jgtm/matches/" + match3D + "/replay/3d/document"
	w := call(routeur3D(&controle3D{}, documentFixe{raw: []byte(doc)}, true, "2533"), http.MethodGet, path, "")
	if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != doc {
		t.Errorf("%d %s", w.Code, w.Body.String())
	}
	absent := call(routeur3D(&controle3D{}, documentFixe{err: port.ErrReplayNotAvailable}, true, "2533"), http.MethodGet, path, "")
	if absent.Code != http.StatusNotFound || dataErrCode(t, absent.Body.String()) != "replay_not_available" {
		t.Errorf("sans rejeu : %d %s", absent.Code, absent.Body.String())
	}
	off := call(routeur3D(&controle3D{}, documentFixe{raw: []byte(doc)}, false, "2533"), http.MethodGet, path, "")
	if off.Code != http.StatusNotFound {
		t.Errorf("titre sans la capacité : %d %s", off.Code, off.Body.String())
	}
}

func TestDesktopReplay3D_EtatEtLiberation(t *testing.T) {
	c := &controle3D{
		desktop:  domain.Replay3DDesktopState{Enabled: true, CapBytes: 20 << 30, Queue: []domain.Replay3DQueueItem{}, Maps: []domain.Replay3DMapEntry{}},
		purgeRes: domain.Replay3DPurgeResult{FreedBytes: 1 << 30, RemovedMaps: 1, Satisfied: true, Message: "1,0 Go libérés."},
	}
	h := routeur3D(c, documentFixe{}, true, "2533")
	w := call(h, http.MethodGet, "/desktop/replay-3d/state", "")
	if w.Code != http.StatusOK || !bytes.Contains(w.Body.Bytes(), []byte(`"cap_bytes":21474836480`)) || !bytes.Contains(w.Body.Bytes(), []byte(`"queue":[]`)) {
		t.Errorf("état : %d %s", w.Code, w.Body.String())
	}
	w = call(h, http.MethodPost, "/desktop/replay-3d/purge", `{"map_key":"streets"}`)
	if w.Code != http.StatusOK || c.purged.MapKey != "streets" || !bytes.Contains(w.Body.Bytes(), []byte(`"removed_maps":1`)) {
		t.Errorf("libération : %d %s (%+v)", w.Code, w.Body.String(), c.purged)
	}
	c.err = domain.ErrReplay3DBuilding
	if w := call(h, http.MethodPost, "/desktop/replay-3d/purge", `{}`); w.Code != http.StatusConflict || dataErrCode(t, w.Body.String()) != "replay_3d_building" {
		t.Errorf("pendant une construction : %d %s", w.Code, w.Body.String())
	}
}
