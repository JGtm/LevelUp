package main

import (
	"testing"

	"github.com/JGtm/halo-infinite-files-reader/hinavmesh"
)

// maillageDeuxCarres : deux carrés de 2 m côte à côte, [0,2] et [4,6] en x, reliés par un sommet.
func maillageDeuxCarres() *hinavmesh.Maillage {
	return &hinavmesh.Maillage{
		Sommets: []hinavmesh.Point{
			{X: 0, Y: 0, Z: 75}, {X: 2, Y: 0, Z: 75}, {X: 2, Y: 2, Z: 75}, {X: 0, Y: 2, Z: 75},
			{X: 4, Y: 0, Z: 75}, {X: 6, Y: 0, Z: 75}, {X: 6, Y: 2, Z: 75}, {X: 4, Y: 2, Z: 75},
		},
		Faces: []hinavmesh.Face{{Sommets: []int32{0, 1, 2, 3}}, {Sommets: []int32{4, 5, 6, 7}}},
	}
}

func TestRetireFacesHorsJeuRetireLesFacesDeLaZoneEtRecalculeLEmprise(t *testing.T) {
	m := maillageDeuxCarres()
	zone := [][2]float64{{3, -1}, {7, -1}, {7, 3}, {3, 3}}
	got, retirees, aire := retireFacesHorsJeu(m, [][][2]float64{zone})
	if retirees != 1 || aire != 4 {
		t.Fatalf("retirees=%d aire=%v, attendu 1 face de 4 m2", retirees, aire)
	}
	if len(got.Faces) != 1 || got.Faces[0].Sommets[0] != 0 {
		t.Fatalf("la face hors zone doit rester seule : %+v", got.Faces)
	}
	if got.Max.X != 2 {
		t.Errorf("l'emprise doit suivre les faces restantes : Max.X = %v, attendu 2", got.Max.X)
	}
	if len(m.Faces) != 2 {
		t.Error("le maillage d'origine ne doit pas être modifié")
	}
}

func TestRetireFacesHorsJeuSansFaceDansLaZoneRendLeMemeMaillage(t *testing.T) {
	m := maillageDeuxCarres()
	got, retirees, _ := retireFacesHorsJeu(m, [][][2]float64{{{10, 10}, {11, 10}, {11, 11}}})
	if retirees != 0 || got != m {
		t.Errorf("rien à retirer : attendu le même maillage, retirées=%d", retirees)
	}
}

// Une face dont seul un sommet entre dans la zone reste : c'est le centroïde qui décide.
func TestRetireFacesHorsJeuDecideParLeCentroide(t *testing.T) {
	m := maillageDeuxCarres()
	zone := [][2]float64{{1.5, -1}, {5, -1}, {5, 3}, {1.5, 3}} // mord la face 0 par son bord, contient le centroïde de rien
	_, retirees, _ := retireFacesHorsJeu(m, [][][2]float64{zone})
	if retirees != 0 {
		t.Errorf("aucun centroïde dans la zone, %d face(s) retirée(s)", retirees)
	}
}

func TestSansZonesHorsJeuSansReglageRendLeMaillageTelQuel(t *testing.T) {
	e := &environnement{}
	m := maillageDeuxCarres()
	if got := e.sansZonesHorsJeu("carte-sans-reglage", m); got != m {
		t.Error("une carte sans zone doit garder son maillage")
	}
	if got := e.sansZonesHorsJeu("carte", nil); got != nil {
		t.Error("un maillage nil reste nil")
	}
}

func TestSansZonesHorsJeuLitLaZoneDuReglage(t *testing.T) {
	e := &environnement{reglages: &reglagesFond{Cartes: map[string]reglageCarte{
		"carte": {ZonesHorsJeu: [][][2]float64{{{3, -1}, {7, -1}, {7, 3}, {3, 3}}}},
	}}}
	if got := e.sansZonesHorsJeu("carte", maillageDeuxCarres()); len(got.Faces) != 1 {
		t.Errorf("la zone du réglage doit retirer une face, %d restante(s)", len(got.Faces))
	}
}
