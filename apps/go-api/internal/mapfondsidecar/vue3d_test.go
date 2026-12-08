package mapfondsidecar

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"levelup/go-api/internal/testutil"
)

func TestNomImageVue3D_AllerRetour(t *testing.T) {
	nom := NomImageVue3D("ctf_bazaar")
	if nom != "ctf_bazaar.vue3d.webp" {
		t.Fatalf("nom = %q", nom)
	}
	cle, ok := CleDeImageVue3D(nom)
	if !ok || cle != "ctf_bazaar" {
		t.Errorf("CleDeImageVue3D(%q) = %q, %v", nom, cle, ok)
	}
	if cle, ok := CleDeImageVue3D("ctf_bazaar.vue3d.png"); !ok || cle != "ctf_bazaar" {
		t.Errorf("le PNG pas encore converti se reconnaît : %q, %v", cle, ok)
	}
	for _, autre := range []string{"ctf_bazaar.webp", "ctf_bazaar.plan.webp", "ctf_bazaar.relief.webp", ".vue3d.webp",
		"ctf_bazaar.vue3d.json", "ctf_bazaar.vue3d.json.gz", "ctf_bazaar.vue3d"} {
		if cle, ok := CleDeImageVue3D(autre); ok {
			t.Errorf("%q ne nomme pas une image Vue 3D, lu comme celle de %q", autre, cle)
		}
	}
}

func TestSidecar_Vue3DAllerRetour(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "ctf_bazaar.json")
	s := sidecarDeTest(&MapBackgroundPlan{Source: "n", Vertices: 1, Faces: 1, Edges: [][4]float64{{0, 0, 1, 1}}})
	s.PlanImage = "ctf_bazaar.plan.webp"
	s.Vue3D = &MapBackgroundVue3D{Image: NomImageVue3D("ctf_bazaar"),
		Calibration: CalageDeFond{MetersPerPixel: 0.034, OriginX: -3, OriginY: 4.5, WidthPx: 10, HeightPx: 12}}
	if err := Write(chemin, s); err != nil {
		t.Fatal(err)
	}
	relu, err := Load(chemin)
	if err != nil {
		t.Fatal(err)
	}
	if relu.Vue3D == nil || *relu.Vue3D != *s.Vue3D {
		t.Fatalf("vue3d relu = %+v, écrit %+v", relu.Vue3D, s.Vue3D)
	}
	if relu.Plan == nil || len(relu.Plan.Edges) != 1 {
		t.Errorf("le plan doit survivre : %+v", relu.Plan)
	}
	blob, err := os.ReadFile(chemin)
	if err != nil {
		t.Fatal(err)
	}
	if i, j := bytes.Index(blob, []byte(`"vue3d"`)), bytes.Index(blob, []byte(`"plan"`)); i < 0 || j < 0 || i > j {
		t.Errorf("le champ vue3d s'écrit avant le plan (vue3d à %d, plan à %d)", i, j)
	}
}

// Un sidecar publié sans le champ, relu puis réécrit, reste identique à l'octet près : le champ neuf n'altère
// aucun des fonds déjà publiés. Trois vrais sidecars publiés servent de témoins.
func TestSidecar_SansVue3DReecritIdentique(t *testing.T) {
	racine, err := testutil.RepoRoot()
	if err != nil {
		t.Fatalf("racine du depot introuvable : %v", err)
	}
	publies := filepath.Join(racine, "data", "titles", "halo_infinite", "reference", "map_backgrounds")
	sources, err := filepath.Glob(filepath.Join(publies, "*.json"))
	if err != nil || len(sources) < 3 {
		t.Skipf("moins de trois fonds publiés (%v)", err)
	}
	dir := t.TempDir()
	for _, src := range []string{sources[0], sources[len(sources)/2], sources[len(sources)-1]} {
		avant, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		copie := filepath.Join(dir, filepath.Base(src))
		if err := os.WriteFile(copie, avant, 0o644); err != nil {
			t.Fatal(err)
		}
		s, err := Load(copie)
		if err != nil {
			t.Fatalf("%s : %v", filepath.Base(src), err)
		}
		if s.Vue3D != nil {
			t.Fatalf("%s : un fond sans champ ne doit pas en lire un", filepath.Base(src))
		}
		if err := Write(copie, *s); err != nil {
			t.Fatal(err)
		}
		apres, err := os.ReadFile(copie)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(avant, apres) {
			t.Errorf("%s : relu puis réécrit, le fichier diffère (%d octets avant, %d après)", filepath.Base(src), len(avant), len(apres))
		}
	}
}

func TestNomImageLocaleVue3DSur(t *testing.T) {
	cas := map[string]bool{
		"carte.webp": true, "carte.png": true,
		"": false, "autre.webp": false, "carte.gif": false, "carte": false,
		"sous/carte.webp": false, `sous\carte.webp`: false, "../carte.webp": false, "carte.webp.png": false,
	}
	for nom, attendu := range cas {
		if got := NomImageLocaleVue3DSur("carte", nom); got != attendu {
			t.Errorf("NomImageLocaleVue3DSur(carte, %q) = %v, attendu %v", nom, got, attendu)
		}
	}
}
