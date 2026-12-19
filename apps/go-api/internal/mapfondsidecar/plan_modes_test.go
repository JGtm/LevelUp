package mapfondsidecar

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func planModesDeTest() *MapBackgroundPlanModes {
	return &MapBackgroundPlanModes{Families: []MapBackgroundPlanFamily{
		{Family: "infection", Status: StatutFamilleIdentique},
		{
			Family: "other_modes", Status: StatutFamilleDifferente, Image: "sgh_interlock.plan.other_modes.webp",
			AreaM2: 38.7, Share: 0.0426,
			Regions: []MapBackgroundPlanRegion{{
				AreaM2: 34, Center: [2]float64{26.6, 25.6},
				Reasons: []MapBackgroundPlanReason{{Object: 13, Name: "UNSC Heavy Door", Kind: "door",
					Tags: []string{"infection_exclude"}, Position: [3]float64{23.7, 25.3, 0}}},
			}},
		},
	}}
}

// Le plan par mode survit a une relecture-reecriture (c'est ce que fait `mapfond-webp -convertir`) et sans
// lui le fichier n'a pas de champ `planModes`.
func TestSidecar_PlanModesAllerRetour(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "x.json")
	s := sidecarDeTest(&MapBackgroundPlan{Source: "navmesh module any", Vertices: 4, Faces: 2, Edges: [][4]float64{{0, 0, 1, 0}}})
	if err := Write(chemin, s); err != nil {
		t.Fatal(err)
	}
	blob, err := os.ReadFile(chemin)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(blob), "planModes") {
		t.Errorf("champ planModes ecrit sans plan par mode : %s", blob)
	}

	s.PlanModes = planModesDeTest()
	if err := Write(chemin, s); err != nil {
		t.Fatal(err)
	}
	relu, err := Load(chemin)
	if err != nil {
		t.Fatal(err)
	}
	if relu.Plan == nil || len(relu.Plan.Edges) != 1 {
		t.Fatalf("le plan commun est perdu : %+v", relu.Plan)
	}
	if relu.PlanModes == nil || len(relu.PlanModes.Families) != 2 {
		t.Fatalf("plan par mode perdu : %+v", relu.PlanModes)
	}
	f := relu.PlanModes.Families[1]
	if f.Family != "other_modes" || f.Image != "sgh_interlock.plan.other_modes.webp" || f.Share != 0.0426 ||
		len(f.Regions) != 1 || f.Regions[0].Reasons[0].Name != "UNSC Heavy Door" || f.Regions[0].Reasons[0].Position[0] != 23.7 {
		t.Errorf("famille relue = %+v", f)
	}
}

// Le fichier garde l'ordre des champs : `planModes` precede `plan`, que le plan a une arete par ligne
// suit en fin d'objet.
func TestSidecar_PlanModesPrecedeLePlan(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "x.json")
	s := sidecarDeTest(&MapBackgroundPlan{Source: "s", Edges: [][4]float64{{0, 0, 1, 0}}})
	s.PlanModes = planModesDeTest()
	if err := Write(chemin, s); err != nil {
		t.Fatal(err)
	}
	blob, err := os.ReadFile(chemin)
	if err != nil {
		t.Fatal(err)
	}
	texte := string(blob)
	if !(strings.Index(texte, `"planModes"`) < strings.Index(texte, `"plan":`)) {
		t.Errorf("planModes doit preceder plan : %s", texte)
	}
}

func TestNomImagePlanFamille(t *testing.T) {
	if got := NomImagePlanFamille("sgh_interlock", "other_modes", ".webp"); got != "sgh_interlock.plan.other_modes.webp" {
		t.Errorf("nom = %q", got)
	}
	cle, fam, ok := CleEtFamilleDeImagePlanFamille("sgh_interlock.plan.other_modes.png")
	if !ok || cle != "sgh_interlock" || fam != "other_modes" {
		t.Errorf("lecture = %q %q %v", cle, fam, ok)
	}
}

// Une image plan par mode n'est ni l'image plan commune, ni un relief, ni un sidecar : chaque lecteur de
// nom la distingue, et aucun nom n'a l'extension `.json`.
func TestImagePlanFamilleNEstPasUneAutreImage(t *testing.T) {
	nom := NomImagePlanFamille("k", "infection", ".webp")
	if cle, ok := CleDeImagePlan(nom); ok {
		t.Errorf("CleDeImagePlan(%q) = %q, attendu aucune cle", nom, cle)
	}
	if cle, ok := CleDeImageRelief(nom); ok {
		t.Errorf("CleDeImageRelief(%q) = %q, attendu aucune cle", nom, cle)
	}
	if EstDonneesRelief(nom) || strings.HasSuffix(nom, ".json") {
		t.Errorf("%q passe pour un fichier de donnees", nom)
	}
	if _, _, ok := CleEtFamilleDeImagePlanFamille(NomImagePlan("k", ".webp")); ok {
		t.Error("l'image plan commune passe pour une image de famille")
	}
	if _, _, ok := CleEtFamilleDeImagePlanFamille(NomImageRelief("k", ".webp")); ok {
		t.Error("l'image du relief passe pour une image de famille")
	}
	if _, _, ok := CleEtFamilleDeImagePlanFamille("k.plan..webp"); ok {
		t.Error("une famille vide est refusee")
	}
}

// Le nom d'une famille devient un nom de fichier : seules les minuscules, chiffres et `_` passent.
func TestFamilleSure(t *testing.T) {
	for _, bon := range []string{"infection", "other_modes", "totalcontrol", "ctf2"} {
		if !FamilleSure(bon) {
			t.Errorf("%q refusee", bon)
		}
	}
	for _, mauvais := range []string{"", "..", "a/b", `a\b`, "A", "a.b", "a b", "../x"} {
		if FamilleSure(mauvais) {
			t.Errorf("%q acceptee", mauvais)
		}
	}
}

// Le plan d'une famille se choisit par le radical du mode : le radical qu'une etiquette de la carte nomme,
// sinon « les autres modes » ; une famille qui ne differe pas du plan commun n'a pas d'image.
func TestPlanModes_ImageDuRadical(t *testing.T) {
	p := planModesDeTest()
	if got := p.ImageDuRadical("slayer"); got != "sgh_interlock.plan.other_modes.webp" {
		t.Errorf("slayer (aucune etiquette ne le nomme) = %q, attendu le plan des autres modes", got)
	}
	if got := p.ImageDuRadical("infection"); got != "" {
		t.Errorf("infection (identique au plan commun) = %q, attendu le plan commun", got)
	}
	var vide *MapBackgroundPlanModes
	if got := vide.ImageDuRadical("slayer"); got != "" {
		t.Errorf("sans plan par mode = %q, attendu le plan commun", got)
	}
	if fam := p.FamilleDuRadical("slayer"); fam != "other_modes" {
		t.Errorf("famille de slayer = %q", fam)
	}
	if fam := p.FamilleDuRadical("infection"); fam != "infection" {
		t.Errorf("famille d'infection = %q", fam)
	}
}
