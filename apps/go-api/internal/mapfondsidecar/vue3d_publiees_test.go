package mapfondsidecar

// vue3d_publiees_test.go — LES IMAGES « VUE 3D » PUBLIEES.
//
// Une image « Vue 3D » morte est muette par construction : le service ne la sert pas et le web retombe sur le
// Plan sans rien dire. Ce test lit les fonds PUBLIES (donnee versionnee) et refuse une image absente, illisible,
// aux mauvaises dimensions, au mauvais nom, rendue a un autre calage que celui du sidecar, et tout fichier
// `*.vue3d.*` que le champ `vue3d` d'aucun sidecar ne nomme.
//
// Il ne demande PAS que chaque fond ait une image : le parc se verse par lots, et aucun fond n'en porte tant
// que le versement n'a pas eu lieu.

import (
	"image"
	"image/png" // ecrivain des essais : le controle lit le PNG avant sa conversion comme le WebP
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"levelup/go-api/internal/testutil"
)

// controleUneImageVue3D rend les manquements de l'image « Vue 3D » du sidecar `s` de la clé `cle`, dans `dir`.
func controleUneImageVue3D(dir, cle string, s *MapBackground) (manquements []string) {
	v := s.Vue3D
	if v == nil {
		return nil
	}
	if v.Image != NomImageVue3D(cle) {
		return []string{"nom hors convention : " + v.Image + ", attendu " + NomImageVue3D(cle)}
	}
	if !v.Calibration.EstCelui(s.Calibration) {
		manquements = append(manquements, "calage copié différent de celui du sidecar : image périmée")
	}
	w, h, err := dimensionsImage(filepath.Join(dir, v.Image))
	switch {
	case err != nil:
		manquements = append(manquements, "image illisible ou absente : "+err.Error())
	case w != s.Calibration.WidthPx || h != s.Calibration.HeightPx:
		manquements = append(manquements, "image de "+strconv.Itoa(w)+"x"+strconv.Itoa(h)+", calage de "+
			strconv.Itoa(s.Calibration.WidthPx)+"x"+strconv.Itoa(s.Calibration.HeightPx))
	}
	return manquements
}

// orphelinesVue3D rend les fichiers `*.vue3d.*` de `dir` qu'aucun nom de `nommes` ne désigne.
func orphelinesVue3D(dir string, nommes map[string]bool) ([]string, error) {
	entrees, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var orphelines []string
	for _, e := range entrees {
		if strings.Contains(e.Name(), suffixeVue3D+".") && !nommes[e.Name()] {
			orphelines = append(orphelines, e.Name())
		}
	}
	sort.Strings(orphelines)
	return orphelines, nil
}

func TestChaqueImageVue3DPublieeEstServable(t *testing.T) {
	racine, err := testutil.RepoRoot()
	if err != nil {
		t.Fatalf("racine du depot introuvable : %v", err)
	}
	dir := filepath.Join(racine, "data", "titles", "halo_infinite", "reference", "map_backgrounds")
	sidecars, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil || len(sidecars) == 0 {
		t.Skipf("aucun fond publie (%v)", err)
	}
	nommes := map[string]bool{}
	avecImage := 0
	for _, chemin := range sidecars {
		cle := strings.TrimSuffix(filepath.Base(chemin), ".json")
		s, err := Load(chemin)
		if err != nil {
			t.Errorf("%s : %v", cle, err)
			continue
		}
		if s.Vue3D == nil {
			continue
		}
		avecImage++
		nommes[s.Vue3D.Image] = true
		for _, m := range controleUneImageVue3D(dir, cle, s) {
			t.Errorf("%s : %s", cle, m)
		}
	}
	orphelines, err := orphelinesVue3D(dir, nommes)
	if err != nil {
		t.Fatal(err)
	}
	for _, nom := range orphelines {
		t.Errorf("%s : image « Vue 3D » que le champ vue3d d'aucun sidecar ne nomme", nom)
	}
	t.Logf("%d fonds sur %d portent une image Vue 3D", avecImage, len(sidecars))
}

// ecritUneImageVue3DEssai écrit dans `dir` l'image « Vue 3D » de la clé "carte" (PNG de `largeur` x `hauteur`,
// que `dimensionsImage` lit comme un WebP) ; rend le sidecar qui la nomme, au calage de 30 x 20.
func ecritUneImageVue3DEssai(t *testing.T, dir string, largeur, hauteur int) *MapBackground {
	t.Helper()
	nom := NomImageVue3D("carte")
	f, err := os.Create(filepath.Join(dir, nom))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, image.NewNRGBA(image.Rect(0, 0, largeur, hauteur))); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	s := &MapBackground{}
	s.Calibration.MetersPerPixel, s.Calibration.OriginX, s.Calibration.OriginY = 0.1, -1, 12
	s.Calibration.WidthPx, s.Calibration.HeightPx = 30, 20
	s.Vue3D = &MapBackgroundVue3D{Image: nom, Calibration: CalageDe(s.Calibration)}
	return s
}

// Le contrôle voit chacun des manquements qu'il annonce : sans lui, le test des fonds publiés passerait sur un
// dossier qui ne le mérite pas.
func TestControleUneImageVue3DVoitLesManquements(t *testing.T) {
	cas := map[string]struct {
		prepare func(t *testing.T, dir string, s *MapBackground)
		attendu bool
	}{
		"image juste": {func(*testing.T, string, *MapBackground) {}, false},
		"image absente": {func(t *testing.T, dir string, s *MapBackground) {
			if err := os.Remove(filepath.Join(dir, s.Vue3D.Image)); err != nil {
				t.Fatal(err)
			}
		}, true},
		"image illisible": {func(t *testing.T, dir string, s *MapBackground) {
			if err := os.WriteFile(filepath.Join(dir, s.Vue3D.Image), []byte("pas une image"), 0o644); err != nil {
				t.Fatal(err)
			}
		}, true},
		"mauvaises dimensions": {func(t *testing.T, dir string, s *MapBackground) {
			ecritUneImageVue3DEssai(t, dir, 30, 21)
		}, true},
		"calage périmé": {func(_ *testing.T, _ string, s *MapBackground) {
			s.Vue3D.Calibration.OriginX += 0.5
		}, true},
		"nom hors convention": {func(_ *testing.T, _ string, s *MapBackground) {
			s.Vue3D.Image = "autre.vue3d.webp"
		}, true},
	}
	for nom, c := range cas {
		dir := t.TempDir()
		s := ecritUneImageVue3DEssai(t, dir, 30, 20)
		c.prepare(t, dir, s)
		manquements := controleUneImageVue3D(dir, "carte", s)
		if (len(manquements) > 0) != c.attendu {
			t.Errorf("%s : manquements = %v, attendu un manquement : %v", nom, manquements, c.attendu)
		}
	}
}

// Un fichier `*.vue3d.*` que rien ne nomme est vu ; un fond, un plan, un relief ou un sidecar, jamais.
func TestOrphelinesVue3DVoitLOrpheline(t *testing.T) {
	dir := t.TempDir()
	for _, nom := range []string{"a.vue3d.webp", "b.vue3d.webp", "a.webp", "a.plan.webp", "a.relief.webp", "a.json"} {
		if err := os.WriteFile(filepath.Join(dir, nom), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	orphelines, err := orphelinesVue3D(dir, map[string]bool{"a.vue3d.webp": true})
	if err != nil {
		t.Fatal(err)
	}
	if len(orphelines) != 1 || orphelines[0] != "b.vue3d.webp" {
		t.Errorf("orphelines = %v, attendu [b.vue3d.webp]", orphelines)
	}
	orphelines, err = orphelinesVue3D(dir, map[string]bool{"a.vue3d.webp": true, "b.vue3d.webp": true})
	if err != nil || len(orphelines) != 0 {
		t.Errorf("tout est nommé : orphelines = %v, err = %v", orphelines, err)
	}
}
