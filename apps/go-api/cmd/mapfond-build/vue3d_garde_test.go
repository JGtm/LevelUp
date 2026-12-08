package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"levelup/go-api/internal/mapfondsidecar"

	"github.com/JGtm/halo-infinite-map-images/himap"
)

// poseUneImageVue3DPublieeEssai publie dans `dir` l'image « Vue 3D » de la clé "carte" (des octets sans
// importance pour ces essais) et la nomme dans son sidecar, au calage `cal`.
func poseUneImageVue3DPublieeEssai(t *testing.T, dir string, cal mapfondsidecar.CalageDeFond) mapfondsidecar.MapBackgroundVue3D {
	t.Helper()
	v := mapfondsidecar.MapBackgroundVue3D{Image: mapfondsidecar.NomImageVue3D("carte"), Calibration: cal}
	if err := os.WriteFile(filepath.Join(dir, v.Image), []byte("image vue 3d"), 0o644); err != nil {
		t.Fatal(err)
	}
	chemin := filepath.Join(dir, "carte.json")
	s, err := mapfondsidecar.Load(chemin)
	if err != nil {
		t.Fatal(err)
	}
	s.Vue3D = &v
	if err := mapfondsidecar.Write(chemin, *s); err != nil {
		t.Fatal(err)
	}
	return v
}

func calageDuFondEssai() mapfondsidecar.CalageDeFond {
	return mapfondsidecar.CalageDeFond{MetersPerPixel: pasEssai, OriginX: origineXEss, OriginY: origineYEss, WidthPx: coteEssai, HeightPx: coteEssai}
}

// exige que le sidecar de la carte porte encore `attendu` et que l'image soit encore là.
func exigeLaVue3DGardee(t *testing.T, dir, geste string, attendu mapfondsidecar.MapBackgroundVue3D) {
	t.Helper()
	s, err := mapfondsidecar.Load(filepath.Join(dir, "carte.json"))
	if err != nil {
		t.Fatal(err)
	}
	if s.Vue3D == nil || *s.Vue3D != attendu {
		t.Errorf("%s : champ vue3d = %+v, attendu %+v", geste, s.Vue3D, attendu)
	}
	if _, err := os.Stat(filepath.Join(dir, attendu.Image)); err != nil {
		t.Errorf("%s : l'image Vue 3D a disparu : %v", geste, err)
	}
}

// Les trois gestes « seul » relisent le sidecar publié et le réécrivent : le champ vue3d et son image leur survivent.
func TestLesGestesSeulsGardentLImageVue3D(t *testing.T) {
	ctx := context.Background()
	t.Run("plan seul", func(t *testing.T) {
		dir := t.TempDir()
		publieUnFondEssai(t, dir)
		v := poseUneImageVue3DPublieeEssai(t, dir, calageDuFondEssai())
		e := &environnement{sortieDir: dir}
		var b bilanSeul
		err := e.refaitLePlan(ctx, carteDuPlan{cle: "carte", noms: []string{"Carte"}, source: "t", ancres: [][3]float64{{0.5, 0.5, 0}}, maillage: deuxCarres()}, &b)
		if err != nil {
			t.Fatal(err)
		}
		exigeLaVue3DGardee(t, dir, "plan seul", v)
	})
	t.Run("relief seul", func(t *testing.T) {
		dir := t.TempDir()
		publieUnFondEssai(t, dir)
		v := poseUneImageVue3DPublieeEssai(t, dir, calageDuFondEssai())
		e := &environnement{sortieDir: dir}
		var b bilanSeul
		err := e.refaitLeRelief(ctx, "carte", []string{"Carte"}, &b, cuisEssai(renduEssai(pasEssai), carresDeTest([][2]float64{{0, 0}})))
		if err != nil {
			t.Fatal(err)
		}
		exigeLaVue3DGardee(t, dir, "relief seul", v)
	})
	t.Run("apparitions seules", func(t *testing.T) {
		dir := t.TempDir()
		publieUnFondEssai(t, dir)
		v := poseUneImageVue3DPublieeEssai(t, dir, calageDuFondEssai())
		e := &environnement{sortieDir: dir}
		var b bilanSeul
		if err := e.refaitLesApparitions(ctx, cible{cle: "carte", apparitions: apparitionsEssai()}, &b); err != nil {
			t.Fatal(err)
		}
		exigeLaVue3DGardee(t, dir, "apparitions seules", v)
	})
}

// ecritUnSidecarDeCuissonEssai rejoue l'écriture du sidecar d'une cuisson de la clé "carte" au calage `cal`.
func ecritUnSidecarDeCuissonEssai(t *testing.T, dir string, cal himap.CalageFond) {
	t.Helper()
	e := &environnement{sortieDir: dir, style: himap.StyleFondParDefaut, reglages: &reglagesFond{Cartes: map[string]reglageCarte{}}}
	if err := e.ecritSidecar(context.Background(), cible{cle: "carte"}, himap.BilanCuisson{}, cal, annexesFond{}); err != nil {
		t.Fatal(err)
	}
}

// Une cuisson dont le calage ne change pas garde le champ vue3d et son image.
func TestEcritSidecarGardeLImageVue3DAuMemeCalage(t *testing.T) {
	dir := t.TempDir()
	cal := himap.CalageFond{OrigineX: -1, OrigineY: 12, MetresParPixel: 0.1, Largeur: 30, Hauteur: 20}
	ecritUnSidecarDeCuissonEssai(t, dir, cal)
	v := poseUneImageVue3DPublieeEssai(t, dir, mapfondsidecar.CalageDeFond{MetersPerPixel: 0.1, OriginX: -1, OriginY: 12, WidthPx: 30, HeightPx: 20})
	ecritUnSidecarDeCuissonEssai(t, dir, cal)
	exigeLaVue3DGardee(t, dir, "cuisson au même calage", v)
}

// Une cuisson qui change le calage retire le champ vue3d ET son fichier : une image rendue à un autre cadre ne
// se superpose plus au fond.
func TestEcritSidecarRetireLImageVue3DPerimee(t *testing.T) {
	for nom, cal := range map[string]himap.CalageFond{
		"origine":    {OrigineX: -0.9, OrigineY: 12, MetresParPixel: 0.1, Largeur: 30, Hauteur: 20},
		"échelle":    {OrigineX: -1, OrigineY: 12, MetresParPixel: 0.09, Largeur: 30, Hauteur: 20},
		"dimensions": {OrigineX: -1, OrigineY: 12, MetresParPixel: 0.1, Largeur: 31, Hauteur: 20},
	} {
		dir := t.TempDir()
		ecritUnSidecarDeCuissonEssai(t, dir, himap.CalageFond{OrigineX: -1, OrigineY: 12, MetresParPixel: 0.1, Largeur: 30, Hauteur: 20})
		v := poseUneImageVue3DPublieeEssai(t, dir, mapfondsidecar.CalageDeFond{MetersPerPixel: 0.1, OriginX: -1, OriginY: 12, WidthPx: 30, HeightPx: 20})
		ecritUnSidecarDeCuissonEssai(t, dir, cal)
		s, err := mapfondsidecar.Load(filepath.Join(dir, "carte.json"))
		if err != nil {
			t.Fatal(err)
		}
		if s.Vue3D != nil {
			t.Errorf("%s : champ vue3d = %+v, attendu retiré", nom, s.Vue3D)
		}
		if _, err := os.Stat(filepath.Join(dir, v.Image)); !os.IsNotExist(err) {
			t.Errorf("%s : l'image périmée n'est pas supprimée (%v)", nom, err)
		}
	}
}

// Sans ancien sidecar, ou sans image dans l'ancien, la cuisson n'invente rien.
func TestEcritSidecarSansImageVue3DAvant(t *testing.T) {
	dir := t.TempDir()
	cal := himap.CalageFond{OrigineX: -1, OrigineY: 12, MetresParPixel: 0.1, Largeur: 30, Hauteur: 20}
	ecritUnSidecarDeCuissonEssai(t, dir, cal)
	ecritUnSidecarDeCuissonEssai(t, dir, cal)
	s, err := mapfondsidecar.Load(filepath.Join(dir, "carte.json"))
	if err != nil {
		t.Fatal(err)
	}
	if s.Vue3D != nil {
		t.Errorf("champ vue3d = %+v, attendu absent", s.Vue3D)
	}
}
