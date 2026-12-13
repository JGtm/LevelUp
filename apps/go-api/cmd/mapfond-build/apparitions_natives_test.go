package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"levelup/go-api/internal/mapfondsidecar"
)

func pt(x, y, h float64) mapfondsidecar.MapBackgroundSpawn {
	return mapfondsidecar.MapBackgroundSpawn{X: x, Y: y, Z: 0, H: h}
}

// La variante qui sert de base est celle qui porte le plus de fermants étiquetés par mode (la même que le plan
// par mode) ; les points des autres variantes ne s'ajoutent que s'ils sont à 2 m ou plus de tout point gardé.
func TestChoisitApparitionsNativesBaseParFermantsPuisComplement(t *testing.T) {
	vs := []varianteNativeLue{
		{id: "a", fermants: 2, points: []mapfondsidecar.MapBackgroundSpawn{pt(0, 0, 10), pt(10, 0, 20), pt(20, 0, 30)}},
		{id: "b", fermants: 66, points: []mapfondsidecar.MapBackgroundSpawn{pt(0, 0, 90), pt(50, 0, 40)}},
	}
	got := choisitApparitionsNatives(vs)
	// base = b ; de a, seul (10, 0) et (20, 0) s'ajoutent, (0, 0) est le même point que celui de b, dont le cap reste.
	attendu := []mapfondsidecar.MapBackgroundSpawn{pt(0, 0, 90), pt(50, 0, 40), pt(10, 0, 20), pt(20, 0, 30)}
	if len(got) != len(attendu) {
		t.Fatalf("points = %+v, attendu %+v", got, attendu)
	}
	for i := range attendu {
		if got[i] != attendu[i] {
			t.Errorf("point %d = %+v, attendu %+v", i, got[i], attendu[i])
		}
	}
}

// À égalité de fermants, la base est la variante la plus fournie, puis le plus petit identifiant ; un point à moins
// de 2 m (hauteur comprise) d'un point gardé n'est pas ajouté, un point à la même place mais un autre étage l'est.
func TestChoisitApparitionsNativesEgalitesEtEtages(t *testing.T) {
	haut := mapfondsidecar.MapBackgroundSpawn{X: 0, Y: 0, Z: 5, H: 1}
	vs := []varianteNativeLue{
		{id: "z", points: []mapfondsidecar.MapBackgroundSpawn{pt(0, 0, 1), haut}},
		{id: "m", points: []mapfondsidecar.MapBackgroundSpawn{pt(0, 0, 3), pt(1.9, 0, 4), pt(5, 5, 7)}},
		{id: "a", points: []mapfondsidecar.MapBackgroundSpawn{pt(0, 0, 5), pt(2.1, 0, 6)}},
	}
	got := choisitApparitionsNatives(vs)
	// base = m (3 points). a n'apporte rien : (0, 0) est un point de m, (2.1, 0) est à 0,2 m de (1.9, 0).
	// z apporte le point du haut : même place, autre étage (5 m).
	attendu := []mapfondsidecar.MapBackgroundSpawn{pt(0, 0, 3), pt(1.9, 0, 4), pt(5, 5, 7), haut}
	if len(got) != len(attendu) {
		t.Fatalf("points = %+v, attendu %+v", got, attendu)
	}
	for i := range attendu {
		if got[i] != attendu[i] {
			t.Errorf("point %d = %+v, attendu %+v", i, got[i], attendu[i])
		}
	}
}

func TestChoisitApparitionsNativesSansVarianteOuSansPoint(t *testing.T) {
	if got := choisitApparitionsNatives(nil); got != nil {
		t.Errorf("points = %+v, attendu nil", got)
	}
	if got := choisitApparitionsNatives([]varianteNativeLue{{id: "a"}}); got != nil {
		t.Errorf("points = %+v, attendu nil", got)
	}
}

// Une carte native dont aucun asset n'a de fichier lisible reste intacte, et l'erreur nomme chaque asset et sa raison.
func TestApparitionsDeNativeSansFichierLisible(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "vide.mvar"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	e := &environnement{variantesNatives: dir}
	pts, err := e.apparitionsDeNative(context.Background(), cible{cle: "carte", idsCatalogue: []string{"vide", "absent"}})
	if pts != nil || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("points = %+v, erreur = %v ; attendu aucun point et os.ErrNotExist", pts, err)
	}
	for _, id := range []string{"vide", "absent"} {
		if !strings.Contains(err.Error(), id) {
			t.Errorf("l'erreur ne nomme pas l'asset %q : %v", id, err)
		}
	}
}

// Une carte dont les points ont été mesurés faux est refusée avec sa raison, sans lire de fichier.
func TestApparitionsDeNativeRefuseUneCarteMesureeFausse(t *testing.T) {
	e := &environnement{variantesNatives: t.TempDir()}
	pts, err := e.apparitionsDeNative(context.Background(), cible{cle: "forest", idsCatalogue: []string{"x"}})
	if pts != nil || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("points = %+v, erreur = %v", pts, err)
	}
	if !strings.Contains(err.Error(), "2026-12-13") {
		t.Errorf("la raison ne porte pas la date de la mesure : %v", err)
	}
}

// Une carte native sans point lisible est laissée intacte à l'octet, rapportée avec la raison (SansBlob).
func TestAjouteApparitionsNativeLaisseLeSidecarIntact(t *testing.T) {
	dir := t.TempDir()
	avant := publieUnFondEssai(t, dir)
	e := &environnement{sortieDir: dir, variantesNatives: t.TempDir()}
	var b bilanSeul
	e.ajouteApparitionsNative(context.Background(), cible{cle: "carte", noms: []string{"Carte"}, idsCatalogue: []string{"absent"}}, &b)
	if len(b.SansBlob) != 1 || b.Ajoutes != 0 || b.Echecs != 0 {
		t.Fatalf("bilan = %+v", b)
	}
	apres, err := os.ReadFile(filepath.Join(dir, "carte.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(apres, avant) {
		t.Error("le sidecar d'une carte native sans variante lisible a été réécrit")
	}
}

// La cuisson d'une carte native sans variante lisible n'écrit aucun point (et ne s'arrête pas).
func TestApparitionsDeCuissonSansVarianteLisible(t *testing.T) {
	e := &environnement{variantesNatives: t.TempDir()}
	if got := e.apparitionsDeCuisson(context.Background(), cible{cle: "carte", idsCatalogue: []string{"absent"}}); got != nil {
		t.Errorf("points = %+v, attendu nil", got)
	}
}
