// Package handlers_test — campaign_port_test.go : les routes /campaigns sur un faux
// port.CampaignService : correspondance des refus métier, paramètres transmis, projections.
package handlers_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/campaign"
	"levelup/go-api/internal/platform/dblease"
	"levelup/go-api/internal/port"
)

// fakeCampaignService rend l'erreur préparée à chaque appel et note le dernier appel.
type fakeCampaignService struct {
	err     error
	one     campaign.ImprovementCampaign
	list    []campaign.ImprovementCampaign
	called  string
	player  string
	title   string
	id      string
	started campaign.StartParams
}

func (f *fakeCampaignService) Start(_ context.Context, player string, p campaign.StartParams, _ time.Time) (campaign.ImprovementCampaign, error) {
	f.called, f.player, f.started = "start", player, p
	return f.one, f.err
}

func (f *fakeCampaignService) Ended(_ context.Context, player, title string) ([]campaign.ImprovementCampaign, error) {
	f.called, f.player, f.title = "ended", player, title
	return f.list, f.err
}

func (f *fakeCampaignService) Pause(_ context.Context, player, id string) error {
	f.called, f.player, f.id = "pause", player, id
	return f.err
}

func (f *fakeCampaignService) Resume(_ context.Context, player, id string) error {
	f.called, f.player, f.id = "resume", player, id
	return f.err
}

func (f *fakeCampaignService) Close(_ context.Context, player, id string, _ time.Time) error {
	f.called, f.player, f.id = "close", player, id
	return f.err
}

func campaignRouter(svc port.CampaignService) *chi.Mux {
	r := chi.NewRouter()
	h := handlers.NewCampaignHandler(svc, "")
	r.Route("/api/v1/players/{player_slug}", func(sub chi.Router) { h.Mount(sub) })
	return r
}

func doCampaign(r http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api/v1/players/jg"+path, bytes.NewBufferString(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestCampaignHandler_StartTransmetLeCorpsEtRepond201(t *testing.T) {
	fake := &fakeCampaignService{one: campaign.ImprovementCampaign{ID: "c1", Axis: "shooting"}}
	rec := doCampaign(campaignRouter(fake), http.MethodPost, "/campaigns", `{"axis":"shooting","playlist_group":"ranked"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d : %s", rec.Code, rec.Body.String())
	}
	if fake.player != "jg" || fake.started.Axis != "shooting" ||
		fake.started.PlaylistGroup != "ranked" || fake.started.TitleSlug != "halo_infinite" || fake.started.UserID != "" {
		t.Fatalf("appel = joueur %q, params %+v", fake.player, fake.started)
	}
}

func TestCampaignHandler_RefusMetierEnReponsesHTTP(t *testing.T) {
	cause := errors.New("boom")
	notFound := &port.ProgressionError{Kind: port.ProgErrPlayerNotFound, Err: cause}
	for _, c := range []struct {
		nom, method, path, body string
		err                     error
		status                  int
		code                    string
	}{
		{"démarrage : axe invalide", http.MethodPost, "/campaigns", `{"axis":"a"}`, campaign.ErrInvalidAxis, http.StatusBadRequest, "invalid_axis"},
		{"démarrage : périmètre invalide", http.MethodPost, "/campaigns", `{"axis":"duels","playlist_group":"btb"}`, campaign.ErrInvalidScope, http.StatusBadRequest, "invalid_playlist_group"},
		{"démarrage : dimension sans mesure", http.MethodPost, "/campaigns", `{"axis":"resources"}`, campaign.ErrNoMeasure, http.StatusConflict, "dimension_without_measure"},
		{"démarrage : base occupée", http.MethodPost, "/campaigns", `{"axis":"duels"}`, errors.Join(cause, dblease.ErrDBLocked), http.StatusServiceUnavailable, "db_busy"},
		{"pause : base occupée", http.MethodPost, "/campaigns/c1/pause", "", errors.Join(cause, dblease.ErrDBLocked), http.StatusServiceUnavailable, "db_busy"},
		{"reprise : base occupée", http.MethodPost, "/campaigns/c1/resume", "", errors.Join(cause, dblease.ErrDBLocked), http.StatusServiceUnavailable, "db_busy"},
		{"clôture : base occupée", http.MethodPost, "/campaigns/c1/close", "", errors.Join(cause, dblease.ErrDBLocked), http.StatusServiceUnavailable, "db_busy"},
		{"démarrage : panne", http.MethodPost, "/campaigns", `{"axis":"a"}`, cause, http.StatusInternalServerError, "start_campaign_error"},
		{"démarrage : joueur introuvable", http.MethodPost, "/campaigns", `{"axis":"a"}`, notFound, http.StatusNotFound, "player_not_found"},
		{"pause : campagne absente", http.MethodPost, "/campaigns/c1/pause", "", campaign.ErrNotFound, http.StatusNotFound, "campaign_not_found"},
		{"reprise : transition refusée", http.MethodPost, "/campaigns/c1/resume", "", campaign.ErrInvalidStatus, http.StatusConflict, "invalid_status_transition"},
		{"clôture : panne", http.MethodPost, "/campaigns/c1/close", "", cause, http.StatusInternalServerError, "campaign_transition_error"},
	} {
		rec := doCampaign(campaignRouter(&fakeCampaignService{err: c.err}), c.method, c.path, c.body)
		if rec.Code != c.status || !bytes.Contains(rec.Body.Bytes(), []byte(`"code":"`+c.code+`"`)) {
			t.Errorf("%s : %d %s ; attendu %d %s", c.nom, rec.Code, rec.Body.String(), c.status, c.code)
		}
	}
}

func TestCampaignHandler_TransitionsRepondent204(t *testing.T) {
	for _, c := range []struct{ path, called string }{
		{"/campaigns/c1/pause", "pause"}, {"/campaigns/c1/resume", "resume"},
		{"/campaigns/c1/close", "close"},
	} {
		fake := &fakeCampaignService{}
		rec := doCampaign(campaignRouter(fake), http.MethodPost, c.path, "")
		if rec.Code != http.StatusNoContent || fake.called != c.called || fake.player != "jg" || fake.id != "c1" {
			t.Errorf("%s : %d, appel %q joueur %q id %q", c.path, rec.Code, fake.called, fake.player, fake.id)
		}
	}
}
