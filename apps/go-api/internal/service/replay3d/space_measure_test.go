package replay3d

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// sceneParcours : une scène dont chaque mesure du dossier attend d'être libérée, pour tenir un parcours ouvert.
type sceneParcours struct {
	port.Scene3D
	entrees chan struct{} // un jeton par parcours commencé
	liberer chan struct{} // un jeton libère un parcours
	rendu   domain.Replay3DUsage
	appels  atomic.Int32
}

func (s *sceneParcours) Usage() (domain.Replay3DUsage, error) {
	s.appels.Add(1)
	s.entrees <- struct{}{}
	<-s.liberer
	return s.rendu, nil
}

func nouvelHote(sc port.Scene3D) (*Service, *hosted) {
	return &Service{}, &hosted{scene: sc}
}

func attendre(t *testing.T, ch <-chan struct{}, quoi string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(3 * time.Second):
		t.Fatalf("délai dépassé : %s", quoi)
	}
}

// Une re-mesure forcée pendant un parcours en cours ne l'attend pas : elle parcourt à son tour.
func TestMeasure_ReMesureForceePendantUnParcoursNeBloquePas(t *testing.T) {
	sc := &sceneParcours{entrees: make(chan struct{}, 4), liberer: make(chan struct{}, 4),
		rendu: domain.Replay3DUsage{Maps: []domain.Replay3DMapUsage{{MapKey: "k", Bytes: 5}}}}
	s, h := nouvelHote(sc)

	premier := make(chan bool, 1)
	go func() { _, ok := s.measure(context.Background(), h, false); premier <- ok }()
	attendre(t, sc.entrees, "le premier parcours ne démarre pas")

	force := make(chan bool, 1)
	go func() { _, ok := s.measure(context.Background(), h, true); force <- ok }()
	attendre(t, sc.entrees, "la re-mesure forcée attend le parcours en cours au lieu de parcourir")

	sc.liberer <- struct{}{}
	sc.liberer <- struct{}{}
	if !<-premier || !<-force {
		t.Fatal("une mesure a échoué")
	}
}

// Le verrou de la mesure n'est pas tenu pendant le parcours : l'invalidation, qui le prend, passe.
func TestMeasure_VerrouLibrePendantLeParcours(t *testing.T) {
	sc := &sceneParcours{entrees: make(chan struct{}, 1), liberer: make(chan struct{}, 1)}
	s, h := nouvelHote(sc)

	fini := make(chan struct{})
	go func() { s.measure(context.Background(), h, false); close(fini) }()
	attendre(t, sc.entrees, "le parcours ne démarre pas")

	invalide := make(chan struct{})
	go func() { h.invalidateUsage(); close(invalide) }()
	attendre(t, invalide, "invalidateUsage attend la fin du parcours")

	sc.liberer <- struct{}{}
	attendre(t, fini, "le parcours ne finit pas")
}

// Les lectures non forcées simultanées partagent un seul parcours.
func TestMeasure_LecturesSimultaneesPartagentUnParcours(t *testing.T) {
	sc := &sceneParcours{entrees: make(chan struct{}, 4), liberer: make(chan struct{}, 4)}
	s, h := nouvelHote(sc)

	done := make(chan struct{}, 2)
	for range 2 {
		go func() { s.measure(context.Background(), h, false); done <- struct{}{} }()
	}
	attendre(t, sc.entrees, "le parcours ne démarre pas")
	time.Sleep(100 * time.Millisecond) // laisse la seconde lecture rejoindre le parcours
	sc.liberer <- struct{}{}
	attendre(t, done, "première lecture")
	attendre(t, done, "seconde lecture")
	if n := sc.appels.Load(); n != 1 {
		t.Fatalf("%d parcours, attendu 1", n)
	}
}

// Un parcours dépassé par une invalidation rend sa mesure sans la publier : la lecture suivante reparcourt.
func TestMeasure_ParcoursPerimeNEstPasPublie(t *testing.T) {
	sc := &sceneParcours{entrees: make(chan struct{}, 4), liberer: make(chan struct{}, 4)}
	s, h := nouvelHote(sc)

	fini := make(chan struct{})
	go func() { s.measure(context.Background(), h, false); close(fini) }()
	attendre(t, sc.entrees, "le parcours ne démarre pas")
	h.invalidateUsage() // une construction se termine pendant la marche
	sc.liberer <- struct{}{}
	attendre(t, fini, "le parcours ne finit pas")

	sc.liberer <- struct{}{}
	s.measure(context.Background(), h, false)
	if n := sc.appels.Load(); n != 2 {
		t.Fatalf("%d parcours, attendu 2 (le résultat périmé ne doit pas servir de cache)", n)
	}
}
