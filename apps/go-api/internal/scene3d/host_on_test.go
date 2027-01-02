//go:build scene3d

package scene3d

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/llampwall/infinite-theater-3d/theater"

	"levelup/go-api/internal/domain"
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
	h, err := Open(context.Background(), Config{DataDir: t.TempDir()})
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

// Sur un dossier neuf et sans jeu, les commandes de préparation de l'hôte réel rendent des états de domaine :
// rien n'est construit, rien n'occupe de place, une carte ou un match absents se retirent sans erreur, et une
// qualité inconnue est un échec.
func TestAvecEtiquetteLesCommandesDePreparationRendentDesEtatsDeDomaine(t *testing.T) {
	h, err := Open(context.Background(), Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("Open : %v", err)
	}
	defer h.Close(time.Second)

	if st := h.Status("00000000-0000-4000-8000-000000000001", domain.Replay3DQualityStandard); st.State != domain.Replay3DBuildAbsent && st.State != domain.Replay3DBuildUnavailable {
		t.Errorf("Status d'un match inconnu = %+v", st)
	}
	if st := h.Status("m", "ultra"); st.State != domain.Replay3DBuildFailed {
		t.Errorf("qualité inconnue = %+v", st)
	}
	if st := h.LibrariesStatus(); st.State == "" {
		t.Errorf("LibrariesStatus = %+v", st)
	}
	u, err := h.Usage()
	if err != nil || len(u.Maps) != 0 || u.Libraries != 0 {
		t.Errorf("Usage d'un dossier neuf = %+v, %v", u, err)
	}
	if freed, err := h.RemoveMap("inconnue"); err != nil || freed != 0 {
		t.Errorf("RemoveMap inconnue = %d, %v", freed, err)
	}
	if freed, err := h.RemoveMatch("00000000-0000-4000-8000-000000000001"); err != nil || freed != 0 {
		t.Errorf("RemoveMatch inconnu = %d, %v", freed, err)
	}
	if st := h.Cancel("00000000-0000-4000-8000-000000000001", domain.Replay3DQualityHigh); st.State == "" {
		t.Errorf("Cancel = %+v", st)
	}
	if err := h.Register(context.Background(), "2533274800000001", domain.Replay3DMatch{ID: "pas-un-match"}); err == nil {
		t.Error("Register d'un identifiant invalide doit échouer")
	}
}

// Le refus d'une carte inconnue, typé par la scène, devient l'erreur de domaine que le service lit ; un autre
// échec passe tel quel, et le message de la scène reste dans l'erreur pour le journal.
func TestAvecEtiquetteRegisterRangeLaCarteInconnueSousLErreurDeDomaine(t *testing.T) {
	refus := fmt.Errorf("register m00: %w", theater.ErrMapUnknown)
	got := registerError(refus)
	if !errors.Is(got, domain.ErrReplay3DMapUnknown) || !errors.Is(got, theater.ErrMapUnknown) {
		t.Errorf("carte inconnue = %v : attendu l'erreur de domaine et la cause de la scène", got)
	}
	autre := errors.New("register m00: match data: timeout")
	if got := registerError(autre); got != autre || errors.Is(got, domain.ErrReplay3DMapUnknown) {
		t.Errorf("un autre échec doit passer tel quel : %v", got)
	}
	if registerError(nil) != nil {
		t.Error("registerError(nil) doit rendre nil")
	}
}

// Le jeu introuvable, typé par la scène (LibrariesStatus après PrepareLibraries), devient l'erreur de domaine que le
// service lit pour choisir son texte ; sans cause typée, rien ne change.
func TestAvecEtiquetteBuildStatusRangeLeJeuIntrouvableSousLErreurDeDomaine(t *testing.T) {
	got := buildStatus(theater.Status{State: theater.StateFailed, Error: "host: game install not found", Err: theater.ErrGameNotFound})
	if got.State != domain.Replay3DBuildFailed || !errors.Is(got.Err, domain.ErrReplay3DGameNotFound) {
		t.Errorf("état = %+v : attendu failed et l'erreur de domaine", got)
	}
	if got := buildStatus(theater.Status{State: theater.StateReady}); got.Err != nil {
		t.Errorf("sans cause typée, Err = %v", got.Err)
	}
}

// Le jeu que Steam télécharge encore, typé par la scène, devient l'erreur de domaine que le service lit pour choisir
// son texte et reprendre la préparation.
func TestAvecEtiquetteBuildStatusRangeLeJeuEnTelechargementSousLErreurDeDomaine(t *testing.T) {
	got := buildStatus(theater.Status{State: theater.StateFailed, Error: "host: game still downloading", Err: theater.ErrGameDownloading})
	if got.State != domain.Replay3DBuildFailed || !errors.Is(got.Err, domain.ErrReplay3DGameDownloading) {
		t.Errorf("état = %+v : attendu failed et l'erreur de domaine", got)
	}
}

// Un dossier de jeu qui n'est pas un dossier : les bibliothèques échouent avec la cause typée.
func TestAvecEtiquetteLesBibliothequesSansJeuRendentLaCauseTypee(t *testing.T) {
	dir := t.TempDir()
	h, err := Open(context.Background(), Config{DataDir: dir, GameRoot: filepath.Join(dir, "absent")})
	if err != nil {
		t.Fatalf("Open : %v", err)
	}
	defer h.Close(time.Second)
	h.PrepareLibraries()
	deadline := time.Now().Add(10 * time.Second)
	for {
		st := h.LibrariesStatus()
		if st.State == domain.Replay3DBuildFailed {
			if !errors.Is(st.Err, domain.ErrReplay3DGameNotFound) {
				t.Fatalf("état = %+v : attendu la cause typée", st)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("les bibliothèques n'ont pas échoué : %+v", st)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// Le filet d'authentification ne se déclenche que sur le refus TYPÉ de la scène : rouge si `estRefusAuth` ne le
// reconnaît plus, et aucune comparaison de texte ne le remplace.
func TestEstRefusAuth_SeulLeRefusTypeDeLaScene(t *testing.T) {
	if !estRefusAuth(fmt.Errorf("register m: match data: %w", theater.ErrAuthRejected)) {
		t.Error("le refus typé de la scène doit déclencher le filet")
	}
	for _, err := range []error{nil, errors.New("Halo service returned HTTP 401"), theater.ErrMapUnknown} {
		if estRefusAuth(err) {
			t.Errorf("estRefusAuth(%v) = true : seul theater.ErrAuthRejected déclenche le filet", err)
		}
	}
}
