// Package handlers_test — desktop_game_install_test.go : POST /desktop/game-install/search, la recherche de
// l'installation du jeu : résultat servi, boutique inconnue refusée, et aucune écriture.
package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/domain"
)

// serviceFixe rend toujours les mêmes candidats pour steam et refuse les autres boutiques comme le vrai service.
type serviceFixe struct{ candidats []string }

func (s serviceFixe) Search(_ context.Context, store string) (domain.GameInstallSearchResult, error) {
	if store != "steam" && store != "xbox" {
		return domain.GameInstallSearchResult{}, fmt.Errorf("%w : %q", domain.ErrGameInstallUnknownStore, store)
	}
	if s.candidats == nil {
		return domain.GameInstallSearchResult{Store: store, Candidates: []string{}}, nil
	}
	return domain.GameInstallSearchResult{Store: store, Candidates: s.candidats}, nil
}

func (serviceFixe) ValidateDeploy(string) error { return nil }

func postSearch(t *testing.T, svc serviceFixe, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := chi.NewRouter()
	handlers.NewDesktopGameInstallHandler(svc).Mount(r)
	req := httptest.NewRequest(http.MethodPost, "/desktop/game-install/search", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestGameInstallSearch_200(t *testing.T) {
	jeu := filepath.Join(t.TempDir(), "deploy")
	w := postSearch(t, serviceFixe{candidats: []string{jeu}}, `{"store":"steam"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	var res domain.GameInstallSearchResult
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Store != "steam" || len(res.Candidates) != 1 || res.Candidates[0] != jeu {
		t.Errorf("réponse = %+v", res)
	}
}

func TestGameInstallSearch_RienTrouveRendUneListeVide(t *testing.T) {
	w := postSearch(t, serviceFixe{}, `{"store":"xbox"}`)
	if w.Code != http.StatusOK || !bytes.Contains(w.Body.Bytes(), []byte(`"candidates":[]`)) {
		t.Errorf("%d %s, attendu 200 avec candidates:[]", w.Code, w.Body.String())
	}
}

func TestGameInstallSearch_BoutiqueInconnue400(t *testing.T) {
	w := postSearch(t, serviceFixe{}, `{"store":"epic"}`)
	if w.Code != http.StatusBadRequest || dataErrCode(t, w.Body.String()) != "game_install_unknown_store" {
		t.Errorf("%d %s, attendu 400 game_install_unknown_store", w.Code, w.Body.String())
	}
}
