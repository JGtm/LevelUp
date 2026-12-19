package service

// replay_map_background_vue3d_test.go — L'IMAGE « VUE 3D » : rangée à part des fonds publiés, servie seulement au bureau,
// et périmée dès que le calage du fond change (règle de l'ADR 0049 D-15).

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/port"
)

// calageDeTest est le calage du fond posé par fondDeCarte (Cliffhanger).
var calageDeTest = port.MapVue3DCalibration{MetersPerPixel: 0.092, OriginX: -57.3, OriginY: 78.87, WidthPx: 1633, HeightPx: 1627}

// calageJSONDeTest est le même calage tel que le fichier de calage de l'image le recopie.
const calageJSONDeTest = `{"metersPerPixel":0.092,"originX":-57.3,"originY":78.87,"widthPx":1633,"heightPx":1627}`

// pngDeTest encode une image unie de la taille demandée : quelques centaines d'octets.
func pngDeTest(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func envoiDeTest(t *testing.T) port.MapVue3DUpload {
	t.Helper()
	return port.MapVue3DUpload{Calibration: calageDeTest, ContentType: mimeImagePNG, Data: pngDeTest(t, 1633, 1627)}
}

// fondVue3D pose le fond de Cliffhanger et rend sa racine et deux services : l'un du bureau, l'autre sans la capacité.
func fondVue3D(t *testing.T) (string, *replayService, *replayService) {
	t.Helper()
	root := fondDeCarte(t, title.DefaultSlug, "cliffhanger", "ridgeline", true)
	repo := &mapNamesStub{mapID: "asset-cliffhanger", names: []string{"Cliffhanger"}}
	bureau := NewReplayService(title.DefaultSlug, root, repo, nil, WithReplayMapVue3D()).(*replayService)
	heberge := NewReplayService(title.DefaultSlug, root, repo, nil).(*replayService)
	return root, bureau, heberge
}

func TestVue3D_RangeePuisServieAuBureau(t *testing.T) {
	root, svc, _ := fondVue3D(t)
	ctx := context.Background()
	envoi := envoiDeTest(t)

	if err := svc.StoreMapBackgroundVue3D(ctx, "match-1", envoi); err != nil {
		t.Fatalf("dépôt : %v", err)
	}
	blob, mime, err := svc.MapBackgroundVue3DImage(ctx, "match-1")
	if err != nil || mime != mimeImagePNG || !bytes.Equal(blob, envoi.Data) {
		t.Fatalf("lecture : %d octets, %q, %v", len(blob), mime, err)
	}
	bg, err := svc.MapBackground(ctx, "match-1")
	if err != nil || bg.Vue3DImage != "ridgeline.png" {
		t.Errorf("calage servi : %+v, %v", bg, err)
	}
	// RANGÉE sous les données du titre, JAMAIS dans l'arbre des fonds publiés.
	res := title.NewPathResolver(root)
	if _, err := os.Stat(filepath.Join(res.MapVue3DDir(title.DefaultSlug), "ridgeline.png")); err != nil {
		t.Errorf("image absente du dossier Vue 3D : %v", err)
	}
	if !strings.HasPrefix(res.MapVue3DDir(title.DefaultSlug), res.TitleDataDir(title.DefaultSlug)) {
		t.Errorf("le dossier Vue 3D %q doit être sous les données du titre", res.MapVue3DDir(title.DefaultSlug))
	}
	entrees, err := os.ReadDir(res.MapBackgroundDir(title.DefaultSlug))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entrees {
		if strings.Contains(e.Name(), "vue3d") || strings.HasSuffix(e.Name(), ".calage.json") {
			t.Errorf("fichier Vue 3D %q dans l'arbre des fonds publiés", e.Name())
		}
	}
}

func TestVue3D_SansLaCapaciteDuBureauRienNeSeRangeNiNeSeSert(t *testing.T) {
	_, bureau, heberge := fondVue3D(t)
	ctx := context.Background()
	if err := heberge.StoreMapBackgroundVue3D(ctx, "match-1", envoiDeTest(t)); !errors.Is(err, port.ErrMapBackgroundNotAvailable) {
		t.Errorf("dépôt hébergé : %v, attendu ErrMapBackgroundNotAvailable", err)
	}
	// Une image rangée par le bureau sur le même dossier n'est ni servie ni annoncée par l'hébergé.
	if err := bureau.StoreMapBackgroundVue3D(ctx, "match-1", envoiDeTest(t)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := heberge.MapBackgroundVue3DImage(ctx, "match-1"); !errors.Is(err, port.ErrMapBackgroundNotAvailable) {
		t.Errorf("lecture hébergée : %v, attendu ErrMapBackgroundNotAvailable", err)
	}
	if bg, err := heberge.MapBackground(ctx, "match-1"); err != nil || bg.Vue3DImage != "" {
		t.Errorf("calage hébergé : %+v, %v, attendu sans vue3dImage", bg, err)
	}
}

func TestVue3D_AbsenteTantQuePersonneNeLAPosee(t *testing.T) {
	_, svc, _ := fondVue3D(t)
	if _, _, err := svc.MapBackgroundVue3DImage(context.Background(), "match-1"); !errors.Is(err, port.ErrMapBackgroundNotAvailable) {
		t.Errorf("image jamais posée : %v, attendu ErrMapBackgroundNotAvailable", err)
	}
	if bg, err := svc.MapBackground(context.Background(), "match-1"); err != nil || bg.Vue3DImage != "" {
		t.Errorf("calage servi : %+v, %v, attendu sans vue3dImage", bg, err)
	}
}

func TestVue3D_DepotRefuse(t *testing.T) {
	root, svc, _ := fondVue3D(t)
	ctx := context.Background()
	calageAutre := calageDeTest
	calageAutre.OriginX += 0.001
	cas := map[string]struct {
		mod func(*port.MapVue3DUpload)
		err error
	}{
		"calage différent de celui du fond": {func(u *port.MapVue3DUpload) { u.Calibration = calageAutre }, port.ErrMapVue3DStale},
		"dimensions fausses":                {func(u *port.MapVue3DUpload) { u.Data = pngDeTest(t, 10, 10) }, port.ErrMapVue3DInvalid},
		"octets qui ne sont pas une image":  {func(u *port.MapVue3DUpload) { u.Data = []byte("pas une image") }, port.ErrMapVue3DInvalid},
		"type hors liste blanche":           {func(u *port.MapVue3DUpload) { u.ContentType = "image/gif" }, port.ErrMapVue3DInvalid},
		"png annoncé en webp":               {func(u *port.MapVue3DUpload) { u.ContentType = mimeImageWebP }, port.ErrMapVue3DInvalid},
	}
	for nom, c := range cas {
		up := envoiDeTest(t)
		c.mod(&up)
		if err := svc.StoreMapBackgroundVue3D(ctx, "match-1", up); !errors.Is(err, c.err) {
			t.Errorf("%s : %v, attendu %v", nom, err, c.err)
		}
	}
	if _, err := os.Stat(title.NewPathResolver(root).MapVue3DDir(title.DefaultSlug)); !os.IsNotExist(err) {
		t.Errorf("un dépôt refusé ne doit rien ranger : %v", err)
	}
}

// Un fond recuit (calage changé) périme l'image : absente de la route et du calage servi, sans rien retirer du disque.
func TestVue3D_PerimeeQuandLeCalageDuFondChange(t *testing.T) {
	root, svc, _ := fondVue3D(t)
	ctx := context.Background()
	if err := svc.StoreMapBackgroundVue3D(ctx, "match-1", envoiDeTest(t)); err != nil {
		t.Fatal(err)
	}
	chemin := title.NewPathResolver(root).MapBackgroundMetaPath(title.DefaultSlug, "ridgeline")
	blob, err := os.ReadFile(chemin)
	if err != nil {
		t.Fatal(err)
	}
	ecrire(t, chemin, strings.Replace(string(blob), `"originX":-57.3`, `"originX":-57.4`, 1))

	if _, _, err := svc.MapBackgroundVue3DImage(ctx, "match-1"); !errors.Is(err, port.ErrMapBackgroundNotAvailable) {
		t.Errorf("image périmée servie : %v", err)
	}
	if bg, err := svc.MapBackground(ctx, "match-1"); err != nil || bg.Vue3DImage != "" {
		t.Errorf("calage servi : %+v, %v, attendu sans vue3dImage", bg, err)
	}
}

func TestVue3D_FichiersRangesAbimesTenusPourAbsents(t *testing.T) {
	root, svc, _ := fondVue3D(t)
	ctx := context.Background()
	if err := svc.StoreMapBackgroundVue3D(ctx, "match-1", envoiDeTest(t)); err != nil {
		t.Fatal(err)
	}
	dir := title.NewPathResolver(root).MapVue3DDir(title.DefaultSlug)
	calage := filepath.Join(dir, "ridgeline.calage.json")
	avecImage := func(nom string) string {
		return `{"schemaVersion":1,"image":"` + nom + `","calibration":` + calageJSONDeTest + `}`
	}
	cas := map[string]string{
		"JSON illisible":       `{`,
		"version inconnue":     strings.Replace(avecImage("ridgeline.png"), `"schemaVersion":1`, `"schemaVersion":2`, 1),
		"nom qui remonte":      avecImage("../ridgeline.png"),
		"nom d une autre clé":  avecImage("autre.png"),
		"extension hors liste": avecImage("ridgeline.exe"),
	}
	for nom, contenu := range cas {
		ecrireBrut(t, calage, contenu)
		if _, _, err := svc.MapBackgroundVue3DImage(ctx, "match-1"); !errors.Is(err, port.ErrMapBackgroundNotAvailable) {
			t.Errorf("%s : %v, attendu ErrMapBackgroundNotAvailable", nom, err)
		}
	}
	// Le calage est bon mais le fichier image a disparu.
	ecrireBrut(t, calage, avecImage("ridgeline.png"))
	if err := os.Remove(filepath.Join(dir, "ridgeline.png")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.MapBackgroundVue3DImage(ctx, "match-1"); !errors.Is(err, port.ErrMapBackgroundNotAvailable) {
		t.Errorf("image disparue : %v", err)
	}
}

// Une carte sans fond n'a pas d'image Vue 3D, et le dépôt l'annonce comme un fond absent.
func TestVue3D_CarteSansFond(t *testing.T) {
	root := t.TempDir()
	repo := &mapNamesStub{mapID: "asset-x", names: []string{"Inconnue"}}
	svc := NewReplayService(title.DefaultSlug, root, repo, nil, WithReplayMapVue3D())
	if err := svc.StoreMapBackgroundVue3D(context.Background(), "match-1", envoiDeTest(t)); !errors.Is(err, port.ErrMapBackgroundNotAvailable) {
		t.Errorf("dépôt sans fond : %v", err)
	}
}

// Le contrôle de l'image lit bien un WebP : un fichier 1 x 1 sans perte, au calage 1 x 1.
func TestControleImageVue3D_WebP(t *testing.T) {
	webp, err := base64.StdEncoding.DecodeString("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==")
	if err != nil {
		t.Fatal(err)
	}
	if err := controleImageVue3D(webp, mimeImageWebP, calageDeFond{WidthPx: 1, HeightPx: 1}); err != nil {
		t.Errorf("webp 1x1 : %v", err)
	}
	if err := controleImageVue3D(webp, mimeImageWebP, calageDeFond{WidthPx: 2, HeightPx: 1}); err == nil {
		t.Error("webp 1x1 accepté pour un calage 2x1")
	}
}
