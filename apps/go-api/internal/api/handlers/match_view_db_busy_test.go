// Package handlers — match_view_db_busy_test.go : une base momentanément occupée pendant la
// lecture d'un match répond 503 `db_busy` + `Retry-After`, jamais 500 ni une vue vide ; toute
// autre panne reste un 500, les refus 404 sont inchangés.
package handlers_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/platform/dblease"
	"levelup/go-api/internal/platform/duckdb/sharedprovider"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service"
)

// errBaseOccupee : la bascule du fournisseur partagé n'a pas abouti dans le budget de lecture,
// telle que les lectures de page la reçoivent pendant une rafale d'écriture.
func errBaseOccupee() error {
	return fmt.Errorf("lecture partagée: %w", sharedprovider.ErrSwapTimeout)
}

func codeDeLaReponse(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("corps illisible (%v) : %s", err, w.Body.String())
	}
	return body.Code
}

func getMatchView(svc port.MatchViewService) *httptest.ResponseRecorder {
	factory := func(context.Context, string) (port.MatchViewService, error) { return svc, nil }
	w := httptest.NewRecorder()
	newMatchViewRouter(factory).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/players/test-player/matches/m1", nil))
	return w
}

// La vue du match et le contexte du rejeu classent la panne de la même façon : la base
// occupée se réessaie (503, Retry-After 5), la panne quelconque reste un 500 sous le code de
// la page, et les deux 404 ne bougent pas.
func TestMatchViewEtContexteRejeu_ClassementDesPannes(t *testing.T) {
	cas := []struct {
		nom        string
		err        error
		statut     int
		code       string
		retryAfter string
	}{
		{"base occupee (bascule)", errBaseOccupee(), http.StatusServiceUnavailable, "db_busy", "5"},
		{"base occupee (verrou d'ecriture)", fmt.Errorf("meta: %w", dblease.ErrDBLocked), http.StatusServiceUnavailable, "db_busy", "5"},
		{"panne quelconque", errors.New("disque HS"), http.StatusInternalServerError, "", ""},
		{"match introuvable", domain.ErrNotFound("match", "abc123"), http.StatusNotFound, "match_not_found", ""},
		{"non participant", &domain.APIError{Code: "match_not_participant", Message: "non"}, http.StatusNotFound, "match_not_participant", ""},
	}
	routes := []struct {
		nom      string
		appeler  func(t *testing.T, svc *mockMatchViewService) *httptest.ResponseRecorder
		codePage string
	}{
		{"vue du match", func(_ *testing.T, svc *mockMatchViewService) *httptest.ResponseRecorder {
			return getMatchView(svc)
		}, "match_view_error"},
		{"contexte du rejeu", getReplayContext, "replay_context_error"},
	}
	for _, r := range routes {
		for _, c := range cas {
			t.Run(r.nom+"/"+c.nom, func(t *testing.T) {
				w := r.appeler(t, &mockMatchViewService{err: c.err})
				if w.Code != c.statut {
					t.Fatalf("statut %d, attendu %d : %s", w.Code, c.statut, w.Body.String())
				}
				want := c.code
				if c.statut == http.StatusInternalServerError {
					want = r.codePage
				}
				if got := codeDeLaReponse(t, w); got != want {
					t.Errorf("code %q, attendu %q", got, want)
				}
				if got := w.Header().Get("Retry-After"); got != c.retryAfter {
					t.Errorf("Retry-After %q, attendu %q", got, c.retryAfter)
				}
			})
		}
	}
}

// repoQuatreSources : la vue pleine de repoDuelsEnPanne dont les quatre sources principales
// (tableau des scores, événements, stats du joueur, médailles) et les métadonnées répondent par
// l'erreur pilotée (nil = elles réussissent).
type repoQuatreSources struct {
	repoDuelsEnPanne
	sources error
	meta    error
}

func (r *repoQuatreSources) GetMatchMeta(ctx context.Context, id string) (*domain.MatchMetaRaw, error) {
	if r.meta != nil {
		return nil, r.meta
	}
	return r.repoDuelsEnPanne.GetMatchMeta(ctx, id)
}
func (r *repoQuatreSources) GetPlayerMatchStats(ctx context.Context, x, id string) (*domain.PlayerMatchStatsRaw, error) {
	if r.sources != nil {
		return nil, r.sources
	}
	return r.repoDuelsEnPanne.GetPlayerMatchStats(ctx, x, id)
}
func (r *repoQuatreSources) GetMatchScoreboard(ctx context.Context, id string) ([]domain.ScoreboardRaw, error) {
	if r.sources != nil {
		return nil, r.sources
	}
	return r.repoDuelsEnPanne.GetMatchScoreboard(ctx, id)
}
func (r *repoQuatreSources) GetMatchMedals(ctx context.Context, x, id string) ([]domain.MedalRaw, error) {
	if r.sources != nil {
		return nil, r.sources
	}
	return r.repoDuelsEnPanne.GetMatchMedals(ctx, x, id)
}
func (r *repoQuatreSources) GetMatchEvents(ctx context.Context, id string) ([]domain.EventRaw, error) {
	if r.sources != nil {
		return nil, r.sources
	}
	return r.repoDuelsEnPanne.GetMatchEvents(ctx, id)
}

// De bout en bout (vrai service, vrai handler) : métadonnées ou quatre sources en échec « base
// occupée » = 503 db_busy avec Retry-After ; une panne quelconque sur les quatre sources = 500 ;
// la base rétablie, la réponse suivante est une 200 complète.
func TestMatchViewHandler_BaseOccupee_503PuisVueCompleteQuandRetablie(t *testing.T) {
	repo := &repoQuatreSources{}
	get := func() *httptest.ResponseRecorder {
		return getMatchView(service.NewMatchViewService(repo, "xuid1"))
	}
	attendre503 := func(quoi string) {
		t.Helper()
		w := get()
		if w.Code != http.StatusServiceUnavailable || codeDeLaReponse(t, w) != "db_busy" {
			t.Fatalf("%s : statut %d corps %s, 503 db_busy attendu", quoi, w.Code, w.Body.String())
		}
		if w.Header().Get("Retry-After") != "5" {
			t.Errorf("%s : Retry-After %q, 5 attendu", quoi, w.Header().Get("Retry-After"))
		}
	}

	repo.meta = errBaseOccupee()
	attendre503("métadonnées en échec")
	repo.meta = nil

	repo.sources = errBaseOccupee()
	attendre503("quatre sources en échec")

	repo.sources = errors.New("disque HS")
	if w := get(); w.Code != http.StatusInternalServerError || codeDeLaReponse(t, w) != "match_view_error" {
		t.Fatalf("panne quelconque : statut %d corps %s, 500 match_view_error attendu", w.Code, w.Body.String())
	}

	repo.sources = nil // la base est rétablie
	w := get()
	if w.Code != http.StatusOK {
		t.Fatalf("200 attendu après rétablissement, obtenu %d : %s", w.Code, w.Body.String())
	}
	var resp domain.MatchViewResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal : %v", err)
	}
	if resp.IsPartial || len(resp.PartialReasons) != 0 {
		t.Errorf("vue complète attendue, raisons %v", resp.PartialReasons)
	}
	if got := w.Header().Get("Cache-Control"); got != "" {
		t.Errorf("aucun en-tête de cache attendu sur la vue complète, obtenu %q", got)
	}
}

// repoTroisSources : le tableau des scores répond, les trois autres sources principales échouent.
type repoTroisSources struct{ repoDuelsEnPanne }

func (r *repoTroisSources) GetPlayerMatchStats(context.Context, string, string) (*domain.PlayerMatchStatsRaw, error) {
	return nil, errBaseOccupee()
}
func (r *repoTroisSources) GetMatchMedals(context.Context, string, string) ([]domain.MedalRaw, error) {
	return nil, errBaseOccupee()
}
func (r *repoTroisSources) GetMatchEvents(context.Context, string) ([]domain.EventRaw, error) {
	return nil, errBaseOccupee()
}

// Trois sources sur quatre en échec : la vue reste servie (200) et dit lesquelles.
func TestMatchViewHandler_TroisSourcesEnEchec_200Partiel(t *testing.T) {
	w := getMatchView(service.NewMatchViewService(&repoTroisSources{}, "xuid1"))
	if w.Code != http.StatusOK {
		t.Fatalf("200 partiel attendu, obtenu %d : %s", w.Code, w.Body.String())
	}
	var resp domain.MatchViewResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal : %v", err)
	}
	if len(resp.PartialReasons) != 3 || !resp.HasUnavailableSource() {
		t.Errorf("trois raisons « indisponible » attendues, obtenu %v", resp.PartialReasons)
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("no-store attendu sur une vue en panne partielle")
	}
}
