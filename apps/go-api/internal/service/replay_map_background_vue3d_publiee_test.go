package service

// replay_map_background_vue3d_publiee_test.go — L'image « Vue 3D » PUBLIÉE avec le fond : servie partout, par match et
// par carte, avant l'image locale du bureau ; périmée dès que son calage copié n'est plus celui du fond.

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/port"
)

const nomImagePubliee = "ridgeline.vue3d.webp"

// octetsPublies sont les octets de l'image publiée de test : ils diffèrent de ceux d'une image locale.
var octetsPublies = []byte("RIFF-publie-webp")

// publieVue3D ajoute au sidecar du fond « ridgeline » le champ `vue3d` (nom + copie du calage) et, si `avecFichier`,
// l'image sous le dossier des fonds publiés.
func publieVue3D(t *testing.T, root, nom, calageJSON string, avecFichier bool) {
	t.Helper()
	res := title.NewPathResolver(root)
	chemin := res.MapBackgroundMetaPath(title.DefaultSlug, "ridgeline")
	blob, err := os.ReadFile(chemin)
	if err != nil {
		t.Fatal(err)
	}
	champ := `"schemaVersion":1,"vue3d":{"image":"` + nom + `","calibration":` + calageJSON + `},`
	ecrireBrut(t, chemin, strings.Replace(string(blob), `"schemaVersion":1,`, champ, 1))
	if avecFichier {
		ecrireBrut(t, res.MapBackgroundImageFilePath(title.DefaultSlug, nom), string(octetsPublies))
	}
}

func lecturesVue3D(t *testing.T, svc *replayService) (parMatch, parCarte []byte, errMatch, errCarte error) {
	t.Helper()
	ctx := context.Background()
	parMatch, _, errMatch = svc.MapBackgroundVue3DImage(ctx, "match-1")
	parCarte, _, errCarte = svc.MapBackgroundVue3DImageForMap(ctx, "asset-cliffhanger")
	return parMatch, parCarte, errMatch, errCarte
}

func TestVue3DPubliee_FraicheServiePartoutHorsCapacite(t *testing.T) {
	root, _, heberge := fondVue3D(t)
	publieVue3D(t, root, nomImagePubliee, calageJSONDeTest, true)
	ctx := context.Background()

	m, c, errM, errC := lecturesVue3D(t, heberge)
	if errM != nil || errC != nil || !bytes.Equal(m, octetsPublies) || !bytes.Equal(c, octetsPublies) {
		t.Fatalf("lecture hébergée : %q %q, %v %v", m, c, errM, errC)
	}
	_, mime, _ := heberge.MapBackgroundVue3DImage(ctx, "match-1")
	if mime != mimeImageWebP {
		t.Errorf("type = %q, attendu %q", mime, mimeImageWebP)
	}
	if bg, err := heberge.MapBackground(ctx, "match-1"); err != nil || bg.Vue3DImage != nomImagePubliee {
		t.Errorf("calage par match : %+v, %v", bg, err)
	}
	if bg, err := heberge.MapBackgroundForMap(ctx, "asset-cliffhanger"); err != nil || bg.Vue3DImage != nomImagePubliee {
		t.Errorf("calage par carte : %+v, %v", bg, err)
	}
	// L'image publiée ne fait jamais écrire le serveur : le dossier local n'est pas créé.
	if _, err := os.Stat(title.NewPathResolver(root).MapVue3DDir(title.DefaultSlug)); !os.IsNotExist(err) {
		t.Errorf("le dossier local ne doit pas exister : %v", err)
	}
}

func TestVue3DPubliee_PerimeeOuAbimeeTenueePourAbsente(t *testing.T) {
	calageAutre := strings.Replace(calageJSONDeTest, `"originX":-57.3`, `"originX":-57.4`, 1)
	cas := map[string]func(t *testing.T, root string){
		"calage copié différent": func(t *testing.T, root string) { publieVue3D(t, root, nomImagePubliee, calageAutre, true) },
		"fichier absent":         func(t *testing.T, root string) { publieVue3D(t, root, nomImagePubliee, calageJSONDeTest, false) },
		"nom qui remonte": func(t *testing.T, root string) {
			publieVue3D(t, root, "../ridgeline.vue3d.webp", calageJSONDeTest, true)
		},
		"nom d'une autre clé":  func(t *testing.T, root string) { publieVue3D(t, root, "autre.vue3d.webp", calageJSONDeTest, true) },
		"extension hors liste": func(t *testing.T, root string) { publieVue3D(t, root, "ridgeline.vue3d.exe", calageJSONDeTest, true) },
		"aucun champ":          func(t *testing.T, root string) {},
	}
	for nom, prepare := range cas {
		t.Run(nom, func(t *testing.T) {
			root, _, heberge := fondVue3D(t)
			prepare(t, root)
			_, _, errM, errC := lecturesVue3D(t, heberge)
			if !errors.Is(errM, port.ErrMapBackgroundNotAvailable) || !errors.Is(errC, port.ErrMapBackgroundNotAvailable) {
				t.Errorf("lectures : %v %v, attendu ErrMapBackgroundNotAvailable", errM, errC)
			}
			if bg, err := heberge.MapBackground(context.Background(), "match-1"); err != nil || bg.Vue3DImage != "" {
				t.Errorf("calage servi : %+v, %v, attendu sans vue3dImage", bg, err)
			}
		})
	}
}

// L'image publiée passe avant l'image locale du bureau.
func TestVue3DPubliee_PasseAvantLImageLocale(t *testing.T) {
	root, bureau, _ := fondVue3D(t)
	if err := bureau.StoreMapBackgroundVue3D(context.Background(), "match-1", envoiDeTest(t)); err != nil {
		t.Fatal(err)
	}
	publieVue3D(t, root, nomImagePubliee, calageJSONDeTest, true)
	m, c, errM, errC := lecturesVue3D(t, bureau)
	if errM != nil || errC != nil || !bytes.Equal(m, octetsPublies) || !bytes.Equal(c, octetsPublies) {
		t.Fatalf("lecture au bureau : %q %q, %v %v", m, c, errM, errC)
	}
	if bg, _ := bureau.MapBackground(context.Background(), "match-1"); bg.Vue3DImage != nomImagePubliee {
		t.Errorf("calage servi : %q, attendu %q", bg.Vue3DImage, nomImagePubliee)
	}
}

// Une image publiée périmée laisse la place à l'image locale fraîche, au bureau seulement.
func TestVue3DPubliee_PerimeeLaisseLaPlaceALImageLocaleAuBureau(t *testing.T) {
	root, bureau, heberge := fondVue3D(t)
	envoi := envoiDeTest(t)
	if err := bureau.StoreMapBackgroundVue3D(context.Background(), "match-1", envoi); err != nil {
		t.Fatal(err)
	}
	calageAutre := strings.Replace(calageJSONDeTest, `"originX":-57.3`, `"originX":-57.4`, 1)
	publieVue3D(t, root, nomImagePubliee, calageAutre, true)

	m, c, errM, errC := lecturesVue3D(t, bureau)
	if errM != nil || errC != nil || !bytes.Equal(m, envoi.Data) || !bytes.Equal(c, envoi.Data) {
		t.Fatalf("bureau : %d %d octets, %v %v", len(m), len(c), errM, errC)
	}
	if bg, _ := bureau.MapBackgroundForMap(context.Background(), "asset-cliffhanger"); bg.Vue3DImage != "ridgeline.png" {
		t.Errorf("calage par carte au bureau : %q", bg.Vue3DImage)
	}
	_, _, errM, errC = lecturesVue3D(t, heberge)
	if !errors.Is(errM, port.ErrMapBackgroundNotAvailable) || !errors.Is(errC, port.ErrMapBackgroundNotAvailable) {
		t.Errorf("hébergé : %v %v, attendu ErrMapBackgroundNotAvailable (rien de local sans l'option)", errM, errC)
	}
}

// Sans image publiée, l'image locale du bureau se sert aussi par carte.
func TestVue3DPubliee_ImageLocaleServieParCarteAuBureauSeulement(t *testing.T) {
	_, bureau, heberge := fondVue3D(t)
	envoi := envoiDeTest(t)
	if err := bureau.StoreMapBackgroundVue3D(context.Background(), "match-1", envoi); err != nil {
		t.Fatal(err)
	}
	blob, mime, err := bureau.MapBackgroundVue3DImageForMap(context.Background(), "asset-cliffhanger")
	if err != nil || mime != mimeImagePNG || !bytes.Equal(blob, envoi.Data) {
		t.Fatalf("bureau par carte : %d octets, %q, %v", len(blob), mime, err)
	}
	if _, _, err := heberge.MapBackgroundVue3DImageForMap(context.Background(), "asset-cliffhanger"); !errors.Is(err, port.ErrMapBackgroundNotAvailable) {
		t.Errorf("hébergé par carte : %v", err)
	}
}
