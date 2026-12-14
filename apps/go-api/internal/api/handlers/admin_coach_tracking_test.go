package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/domain"
)

type fakeCoachTrackingReader struct {
	period string
	title  string
	err    error
}

func (f *fakeCoachTrackingReader) CoachTracking(_ context.Context, title, period string) (domain.CoachTracking, error) {
	f.title, f.period = title, period
	if f.err != nil {
		return domain.CoachTracking{}, f.err
	}
	return domain.CoachTracking{
		TitleSlug: title, Period: period,
		Funnel:      domain.CoachFunnel{Proposed: 4, Accepted: 2, Succeeded: 1},
		ByMeasure:   []domain.CoachMeasureStat{{Key: "mvp_share", Kind: "measure", Label: "x", Proposed: 4}},
		ReachFilter: domain.CoachReachFilter{Candidates: 5, Kept: 4, TooHard: 1},
	}, nil
}

func serveCoachTracking(f *fakeCoachTrackingReader, url string) *httptest.ResponseRecorder {
	r := chi.NewRouter()
	r.Route("/admin", func(r chi.Router) { NewAdminCoachTrackingHandler(f).Mount(r) })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
	return rec
}

func TestAdminCoachTracking_PeriodeParDefautEtReponseTypee(t *testing.T) {
	f := &fakeCoachTrackingReader{}
	rec := serveCoachTracking(f, "/admin/monitoring/coach-tracking")
	if rec.Code != http.StatusOK {
		t.Fatalf("code %d: %s", rec.Code, rec.Body.String())
	}
	if f.period != "90d" {
		t.Errorf("période par défaut = %q, attendu 90d", f.period)
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"funnel", "by_measure", "reach_filter"} {
		if _, ok := got[k]; !ok {
			t.Errorf("clé %q absente de %s", k, rec.Body.String())
		}
	}
}

func TestAdminCoachTracking_PeriodeInconnueRefusee(t *testing.T) {
	rec := serveCoachTracking(&fakeCoachTrackingReader{}, "/admin/monitoring/coach-tracking?period=7d")
	if rec.Code < 400 || rec.Code >= 500 {
		t.Errorf("code %d, attendu 4xx", rec.Code)
	}
}

func TestAdminCoachTracking_PanneDeLecture(t *testing.T) {
	rec := serveCoachTracking(&fakeCoachTrackingReader{err: errors.New("boom")}, "/admin/monitoring/coach-tracking?period=30d")
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("code %d, attendu 500", rec.Code)
	}
}
