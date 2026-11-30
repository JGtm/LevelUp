//go:build scene3d

package scene3d

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAvecEtiquetteLHoteSOuvreEtSeFerme(t *testing.T) {
	if !Compiled {
		t.Fatal("Compiled doit être vrai avec l'étiquette scene3d")
	}
	ctx := context.Background()
	dir := t.TempDir()
	h, err := Open(ctx, Config{DataDir: dir})
	if err != nil {
		t.Fatalf("Open : %v", err)
	}
	if _, err := Open(ctx, Config{DataDir: dir}); !errors.Is(err, ErrAlreadyOpen) {
		t.Errorf("second Open : attendu ErrAlreadyOpen, obtenu %v", err)
	}
	h.Close(time.Second)

	h, err = Open(ctx, Config{DataDir: dir})
	if err != nil {
		t.Fatalf("Open après Close : %v", err)
	}
	h.Close(time.Second)
}

// L'hôte réel monte les routes que la page lit et seulement elles : une route d'état répond, la connexion de
// l'application autonome de la scène répond 404,.
func TestAvecEtiquetteLeGestionnaireNeSertQueLesRoutesDeLaPage(t *testing.T) {
	h, err := Open(context.Background(), Config{DataDir: t.TempDir(), BuildRevision: "test"})
	if err != nil {
		t.Fatalf("Open : %v", err)
	}
	defer h.Close(time.Second)
	handler := h.Handler()

	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/api/auth/login"},
		{http.MethodGet, "/api/auth/state"},
		{http.MethodPost, "/api/auth/logout"},
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != http.StatusNotFound {
			t.Errorf("%s %s = %d, attendu 404 (route de l'application autonome)", tc.method, tc.path, w.Code)
		}
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/matches/inconnu/mesh/state", nil))
	if w.Code == http.StatusNotFound {
		t.Errorf("la route d'état d'un match doit exister (obtenu 404)")
	}
	h.PrepareLibraries() // sans jeu : ne fait rien, ne bloque pas
}
