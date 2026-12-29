//go:build scene3d

package scene3d

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Les routes du fichier de carte partagé et des modèles d'armes d'un match sont montées par l'hôte réel ; celles
// que la page de la scène ne lit pas (outils et écrans de l'application autonome) ne le sont pas. Une route montée
// répond elle-même, même par un 404 ; une route absente rend le 404 du routeur.
func TestAvecEtiquetteLHoteMonteLeFichierDeCarteEtRienDeSesEcrans(t *testing.T) {
	h, err := Open(context.Background(), Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("Open : %v", err)
	}
	defer h.Close(time.Second)
	handler := h.Handler()

	const match = "00000000-0000-4000-8000-000000000001"
	bound := func(path string) bool {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		return !strings.HasPrefix(w.Body.String(), "404 page not found")
	}
	for _, path := range []string{
		"/api/matches/" + match + "/mesh/file",
		"/api/maps/carte/mesh.glb",
		"/api/matches/" + match + "/weapon-model-builds",
	} {
		if !bound(path) {
			t.Errorf("GET %s : route absente de l'hôte", path)
		}
	}
	for _, path := range []string{
		"/api/matches/" + match + "/intro-cameras",
		"/api/matches/" + match + "/decode",
		"/api/matches/details",
		"/api/find",
		"/api/maps/carte",
	} {
		if bound(path) {
			t.Errorf("GET %s : route montée, attendue absente", path)
		}
	}
}
