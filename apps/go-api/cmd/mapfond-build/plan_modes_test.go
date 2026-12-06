package main

import (
	"context"
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	"levelup/go-api/internal/mapfondsidecar"

	"github.com/JGtm/halo-infinite-film-decoder/replay"

	"github.com/JGtm/halo-infinite-map-images/himap"

	"github.com/JGtm/halo-infinite-files-reader/hinavmesh"
	"github.com/JGtm/halo-infinite-files-reader/mapvar"
)

// Types Forge des fermants des essais (table des fermants de mapvar).
const typeBloqueur16Cube int32 = 2065109822 // Player Blocker 16x16x16

// cellulesEssai rend les cellules entières du rectangle [x0, x1[ x [y0, y1[.
func cellulesEssai(x0, y0, x1, y1 int) [][2]int {
	var out [][2]int
	for x := x0; x < x1; x++ {
		for y := y0; y < y1; y++ {
			out = append(out, [2]int{x, y})
		}
	}
	return out
}

// maillageDeCellulesEssai rend un maillage plat à l'altitude 0 : une face carrée de côté 1 par cellule.
func maillageDeCellulesEssai(groupes ...[][2]int) *hinavmesh.Maillage {
	m := &hinavmesh.Maillage{}
	index := map[[2]int]int32{}
	sommet := func(x, y int) int32 {
		if i, ok := index[[2]int{x, y}]; ok {
			return i
		}
		i := int32(len(m.Sommets))
		m.Sommets = append(m.Sommets, hinavmesh.Point{X: float64(x), Y: float64(y)})
		index[[2]int{x, y}] = i
		return i
	}
	vues := map[[2]int]bool{}
	for _, g := range groupes {
		for _, c := range g {
			if vues[c] {
				continue
			}
			vues[c] = true
			x, y := c[0], c[1]
			m.Faces = append(m.Faces, hinavmesh.Face{Sommets: []int32{sommet(x, y), sommet(x+1, y), sommet(x+1, y+1), sommet(x, y+1)}})
		}
	}
	return m
}

// carteCouloirEssai : une salle A de 10 x 10, un couloir d'une cellule de large en y = 1 de x = 10 à 14, une
// salle B de 4 x 4 au bout. Aire du plan : 100 + 4 + 16 = 120.
func carteCouloirEssai() *hinavmesh.Maillage {
	return maillageDeCellulesEssai(cellulesEssai(0, 0, 10, 10), cellulesEssai(10, 1, 14, 2), cellulesEssai(14, 0, 18, 4))
}

// calageCouloirEssai couvre la carte du couloir : 18 x 10 m au pas de 0,1 m.
func calageCouloirEssai() himap.CalageFond {
	return himap.CalageFond{OrigineX: -1, OrigineY: 11, MetresParPixel: 0.1, Largeur: 200, Hauteur: 120}
}

func objetModeEssai(index int, typeID int32, x, y, z float64, etiquettes ...string) mapvar.Object {
	o := mapvar.Object{Index: index, TypeID: typeID, Pos: mapvar.Vec3{X: x, Y: y, Z: z},
		Up: mapvar.Vec3{Z: 1}, Forward: mapvar.Vec3{X: 1}, Flags: uint8(mapvar.ObjectTypeDefault), TeamIndex: mapvar.TeamUnset}
	if typeID == 0 {
		o.Flags = uint8(mapvar.ObjectTypeSpawnPoint)
	}
	for _, e := range etiquettes {
		o.Labels = append(o.Labels, mapvar.LabelHash(e))
	}
	return o
}

// varianteCouloirEssai : un point d'apparition dans la salle A et un bloqueur de joueur qui coupe le couloir
// hors Infection. Hors Infection, le couloir et la salle B (18 m2) sont fermés.
func varianteCouloirEssai() *mapvar.Variant {
	return &mapvar.Variant{Objects: []mapvar.Object{
		objetModeEssai(0, 0, 2, 2, 0),
		objetModeEssai(1, typeBloqueur16Cube, 12, 1.5, 0.4, "infection_exclude"),
	}}
}

func pixelsOpaques(img *image.RGBA) int {
	n := 0
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] != 0 {
			n++
		}
	}
	return n
}

func familleDe(t *testing.T, pm *planModesFond, nom string) mapfondsidecar.MapBackgroundPlanFamily {
	t.Helper()
	for _, f := range pm.Modes.Families {
		if f.Family == nom {
			return f
		}
	}
	t.Fatalf("famille %q absente : %+v", nom, pm.Modes.Families)
	return mapfondsidecar.MapBackgroundPlanFamily{}
}

// Un fermant étiqueté « pas en Infection » ferme le couloir hors Infection : la famille des autres modes
// retire 18 m2 et a son image plan, qui porte moins de pixels que le plan commun ; l'Infection garde le plan
// commun.
func TestCalculePlanParMode_CouloirFermeHorsInfection(t *testing.T) {
	m := carteCouloirEssai()
	pm, err := calculePlanParMode(context.Background(), m, nil, varianteCouloirEssai(), calageCouloirEssai(), nil, 0)
	if err != nil || pm == nil {
		t.Fatalf("calculePlanParMode = %+v, %v", pm, err)
	}
	if pm.Modes.Degradation != "" {
		t.Fatalf("degradation inattendue : %q", pm.Modes.Degradation)
	}
	autres := familleDe(t, pm, mapfondsidecar.FamilleAutresModes)
	if autres.Status != mapfondsidecar.StatutFamilleDifferente {
		t.Fatalf("autres modes : statut %q", autres.Status)
	}
	if autres.AreaM2 != 18 || autres.Share != 0.15 || len(autres.Regions) != 1 {
		t.Errorf("autres modes : aire %v, part %v, %d regions ; attendu 18 m2, 15 %%, 1 region", autres.AreaM2, autres.Share, len(autres.Regions))
	}
	raisons := autres.Regions[0].Reasons
	if len(raisons) != 1 || raisons[0].Name != "Player Blocker 16x16x16" || raisons[0].Object != 1 ||
		len(raisons[0].Tags) != 1 || raisons[0].Tags[0] != "infection_exclude" {
		t.Errorf("raisons = %+v", raisons)
	}
	if inf := familleDe(t, pm, "infection"); inf.Status != mapfondsidecar.StatutFamilleIdentique || inf.Image != "" {
		t.Errorf("infection = %+v, attendu identique sans image", inf)
	}
	img := pm.Images[mapfondsidecar.FamilleAutresModes]
	if img == nil {
		t.Fatal("pas d'image plan pour les autres modes")
	}
	commun, err := himap.PlanPNG(m, nil, calageCouloirEssai())
	if err != nil {
		t.Fatal(err)
	}
	if pixelsOpaques(img) >= pixelsOpaques(commun) {
		t.Errorf("l'image des autres modes (%d px) devrait porter moins que le plan commun (%d px)", pixelsOpaques(img), pixelsOpaques(commun))
	}
	if len(pm.Images) != 1 {
		t.Errorf("%d images, attendu une seule (la famille qui differe)", len(pm.Images))
	}
}

// Le garde-fou de la carte : une famille qui retire plus que la part permise est refusée, sans image, et dit
// ce qu'elle aurait retiré.
func TestCalculePlanParMode_GardeFouRefuseUnRetraitTropGrand(t *testing.T) {
	pm, err := calculePlanParMode(context.Background(), carteCouloirEssai(), nil, varianteCouloirEssai(), calageCouloirEssai(), nil, 0.05)
	if err != nil || pm == nil {
		t.Fatalf("calculePlanParMode = %+v, %v", pm, err)
	}
	f := familleDe(t, pm, mapfondsidecar.FamilleAutresModes)
	if f.Status != mapfondsidecar.StatutFamilleRefusee || f.Image != "" || len(pm.Images) != 0 {
		t.Errorf("famille refusee attendue sans image : %+v, %d images", f, len(pm.Images))
	}
	if f.AreaM2 != 18 {
		t.Errorf("une famille refusee dit ce qu'elle aurait retire : %v m2", f.AreaM2)
	}
}

// Sans variante de carte, la carte n'a que le plan commun : rien n'est calculé, sans erreur.
func TestCalculePlanParMode_SansVarianteRienNEstCalcule(t *testing.T) {
	pm, err := calculePlanParMode(context.Background(), carteCouloirEssai(), nil, nil, calageCouloirEssai(), nil, 0)
	if err != nil || pm != nil {
		t.Errorf("calculePlanParMode(sans variante) = %+v, %v ; attendu nil, nil", pm, err)
	}
}

// Une variante sans fermant étiqueté par mode donne la dégradation nommée de la brique et aucune image.
func TestCalculePlanParMode_SansFermantEtiquete(t *testing.T) {
	v := &mapvar.Variant{Objects: []mapvar.Object{objetModeEssai(0, 0, 2, 2, 0)}}
	pm, err := calculePlanParMode(context.Background(), carteCouloirEssai(), nil, v, calageCouloirEssai(), nil, 0)
	if err != nil || pm == nil {
		t.Fatalf("calculePlanParMode = %+v, %v", pm, err)
	}
	if pm.Modes.Degradation != himap.DegradationPlanParModeSansFermantEtiquete || len(pm.Images) != 0 {
		t.Errorf("degradation %q, %d images", pm.Modes.Degradation, len(pm.Images))
	}
}

// Les valeurs de texte que le sidecar reprend de la brique (le serveur ne lie pas la brique) lui sont égales.
func TestPlanModes_ConstantesAlignees(t *testing.T) {
	for nom, paire := range map[string][2]string{
		"autres modes": {himap.FamilleAutresModes, mapfondsidecar.FamilleAutresModes},
		"differente":   {himap.StatutFamilleDifferente, mapfondsidecar.StatutFamilleDifferente},
		"identique":    {himap.StatutFamilleIdentique, mapfondsidecar.StatutFamilleIdentique},
		"refusee":      {himap.StatutFamilleRefusee, mapfondsidecar.StatutFamilleRefusee},
		"sans appar.":  {himap.StatutFamilleSansApparition, mapfondsidecar.StatutFamilleSansApparition},
	} {
		if paire[0] != paire[1] {
			t.Errorf("%s : brique %q, sidecar %q", nom, paire[0], paire[1])
		}
	}
}

// Le garde-fou se règle par carte dans le fichier des réglages ; une carte sans entrée prend celui de la brique.
func TestLevierPartRetraitMax(t *testing.T) {
	e := &environnement{reglages: &reglagesFond{Cartes: map[string]reglageCarte{
		"large": {PartRetraitMax: 0.4, Raison: "aile fermee derriere une porte", GateLe: "2026-12-06"},
	}}}
	if got := valeurDe(e, "large", levierPartRetraitMax); got != 0.4 {
		t.Errorf("part permise de la carte large = %v, attendu 0,4", got)
	}
	if got := valeurDe(e, "autre", levierPartRetraitMax); got != 0 {
		t.Errorf("une carte sans reglage doit rendre 0 (defaut de la brique) : %v", got)
	}
}

// publieUnFondPleinEssai écrit dans `dir` un fond publié opaque (tout le cadre) et son sidecar sans plan.
func publieUnFondPleinEssai(t *testing.T, dir, cle string, cal himap.CalageFond) {
	t.Helper()
	fond := image.NewRGBA(image.Rect(0, 0, cal.Largeur, cal.Hauteur))
	for i := 0; i < len(fond.Pix); i += 4 {
		fond.Pix[i], fond.Pix[i+1], fond.Pix[i+2], fond.Pix[i+3] = 50, 50, 50, 255
	}
	if _, err := ecritPNG(filepath.Join(dir, cle+".png"), fond); err != nil {
		t.Fatal(err)
	}
	s := mapfondsidecar.MapBackground{MapBackground: replay.MapBackground{
		SchemaVersion: replay.MapBackgroundSchemaVersion, Module: cle, Image: cle + ".png", Source: "t",
		GeneratedAt: time.Date(2026, 8, 12, 0, 0, 0, 0, time.UTC), Style: "encre", MapNames: []string{"Carte"},
		Calibration: replay.MapBackgroundCalibration{MetersPerPixel: cal.MetresParPixel, OriginX: cal.OrigineX, OriginY: cal.OrigineY,
			WidthPx: cal.Largeur, HeightPx: cal.Hauteur, Convention: himap.ConventionCalage},
	}}
	if err := mapfondsidecar.Write(filepath.Join(dir, cle+".json"), s); err != nil {
		t.Fatal(err)
	}
}

// `-plan-seul` écrit, avec le plan commun, le plan par mode : l'image de chaque famille qui diffère à côté de
// `<cle>.plan.png`, les familles et leurs raisons au sidecar ; une famille qui ne diffère plus voit son image
// d'avant retirée, et le reste du dossier n'est pas touché.
func TestRefaitLePlanEcritLePlanParMode(t *testing.T) {
	dir := t.TempDir()
	cal := calageCouloirEssai()
	publieUnFondPleinEssai(t, dir, "carte", cal)
	perimee := filepath.Join(dir, "carte.plan.infection.png")
	voisine := filepath.Join(dir, "autre.plan.other_modes.png")
	for _, f := range []string{perimee, voisine} {
		if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	e := &environnement{sortieDir: dir, reglages: &reglagesFond{}}
	var b bilanSeul
	entree := carteDuPlan{cle: "carte", noms: []string{"Carte"}, source: sourcePlanNatif, maillage: carteCouloirEssai(),
		variante: varianteCouloirEssai()}
	if err := e.refaitLePlan(context.Background(), entree, &b); err != nil {
		t.Fatalf("refaitLePlan : %v", err)
	}
	s, err := mapfondsidecar.Load(filepath.Join(dir, "carte.json"))
	if err != nil {
		t.Fatal(err)
	}
	if s.PlanImage != "carte.plan.png" || s.Plan == nil {
		t.Errorf("le plan commun n'est plus ecrit : %q %v", s.PlanImage, s.Plan)
	}
	if s.PlanModes == nil {
		t.Fatal("le sidecar ne porte pas le plan par mode")
	}
	var nomImage string
	for _, f := range s.PlanModes.Families {
		if f.Family == mapfondsidecar.FamilleAutresModes {
			nomImage = f.Image
		}
	}
	if nomImage != "carte.plan.other_modes.png" {
		t.Fatalf("image de la famille = %q", nomImage)
	}
	if _, err := os.Stat(filepath.Join(dir, nomImage)); err != nil {
		t.Errorf("image de la famille absente : %v", err)
	}
	if _, err := os.Stat(perimee); !os.IsNotExist(err) {
		t.Errorf("l'image d'une famille qui ne differe plus doit etre retiree : %v", err)
	}
	if _, err := os.Stat(voisine); err != nil {
		t.Errorf("l'image d'une autre carte ne doit pas etre touchee : %v", err)
	}
}

// Sans variante lisible, `-plan-seul` laisse le plan par mode d'avant tel qu'il est (le refaire sans variante
// l'effacerait) ; la carte garde son plan commun refait.
func TestRefaitLePlanSansVarianteLaisseLePlanParMode(t *testing.T) {
	dir := t.TempDir()
	cal := calageCouloirEssai()
	publieUnFondPleinEssai(t, dir, "carte", cal)
	s, err := mapfondsidecar.Load(filepath.Join(dir, "carte.json"))
	if err != nil {
		t.Fatal(err)
	}
	s.PlanModes = &mapfondsidecar.MapBackgroundPlanModes{Families: []mapfondsidecar.MapBackgroundPlanFamily{
		{Family: "other_modes", Status: mapfondsidecar.StatutFamilleDifferente, Image: "carte.plan.other_modes.webp"}}}
	if err := mapfondsidecar.Write(filepath.Join(dir, "carte.json"), *s); err != nil {
		t.Fatal(err)
	}
	e := &environnement{sortieDir: dir, reglages: &reglagesFond{}}
	var b bilanSeul
	entree := carteDuPlan{cle: "carte", noms: []string{"Carte"}, source: sourcePlanNatif, maillage: carteCouloirEssai()}
	if err := e.refaitLePlan(context.Background(), entree, &b); err != nil {
		t.Fatalf("refaitLePlan : %v", err)
	}
	relu, err := mapfondsidecar.Load(filepath.Join(dir, "carte.json"))
	if err != nil {
		t.Fatal(err)
	}
	if relu.PlanModes == nil || len(relu.PlanModes.Families) != 1 || relu.PlanModes.Families[0].Image != "carte.plan.other_modes.webp" {
		t.Errorf("plan par mode d'avant perdu : %+v", relu.PlanModes)
	}
}
