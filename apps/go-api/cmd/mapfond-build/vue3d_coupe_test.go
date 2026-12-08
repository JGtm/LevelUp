package main

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"levelup/go-api/internal/mapfondsidecar"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// Le calage des essais de coupe : 40 x 30 pixels à 0,5 m par pixel, donc une marge d'un mètre de 2 pixels.
const (
	largeurCoupeEssai = 40
	hauteurCoupeEssai = 30
)

func calageCoupeEssai() replay.MapBackgroundCalibration {
	return replay.MapBackgroundCalibration{MetersPerPixel: 0.5, OriginX: 0, OriginY: 15,
		WidthPx: largeurCoupeEssai, HeightPx: hauteurCoupeEssai, Convention: "c"}
}

// silhouetteCoupeEssai : la zone jouable des fonds de ces essais, 10 x 10 pixels.
var silhouetteCoupeEssai = image.Rect(15, 10, 25, 20)

// satelliteOpaqueEssai rend un Satellite entièrement opaque ; `trou` le rend transparent sur ce rectangle.
func satelliteOpaqueEssai(trou image.Rectangle) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, largeurCoupeEssai, hauteurCoupeEssai))
	for y := 0; y < hauteurCoupeEssai; y++ {
		for x := 0; x < largeurCoupeEssai; x++ {
			if !image.Pt(x, y).In(trou) {
				img.SetNRGBA(x, y, color.NRGBA{R: 200, G: 100, B: 50, A: 255})
			}
		}
	}
	return img
}

// versePourLaCoupeEssai publie le fond de `cle`, pose le Satellite `sat` au poste, lance le versement et rend le bilan,
// le dossier des fonds et les octets du Satellite posés au poste.
func versePourLaCoupeEssai(t *testing.T, rendu, plan, sat image.Image) (bilanVue3D, string, []byte) {
	t.Helper()
	source, fonds := t.TempDir(), t.TempDir()
	cal := calageCoupeEssai()
	publieUnFondVue3DEssai(t, fonds, "carte", cal, rendu, plan)
	octets := encodeWebPEssai(t, sat)
	poseUnCalageLocalEssai(t, source, "carte", "carte.webp", mapfondsidecar.CalageDe(cal), octets)
	b, err := verseLesImagesVue3D(context.Background(), source, fonds, nil)
	if err != nil {
		t.Fatal(err)
	}
	return b, fonds, octets
}

// satelliteDansEssai rend un Satellite opaque seulement dans `zone` : un Satellite déjà coupé.
func satelliteDansEssai(zone image.Rectangle) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, largeurCoupeEssai, hauteurCoupeEssai))
	for y := zone.Min.Y; y < zone.Max.Y; y++ {
		for x := zone.Min.X; x < zone.Max.X; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 200, G: 100, B: 50, A: 255})
		}
	}
	return img
}

// La silhouette de 10 x 10 pixels élargie de la marge d'un mètre (2 pixels) : la zone où un Satellite coupé peut être opaque.
var margeCoupeEssai = silhouetteCoupeEssai.Inset(-2)

// Un Satellite déjà coupé (opaque jusqu'au bord de la marge d'un mètre) est versé octet pour octet.
func TestVerseVue3D_ImageCoupeVerseeTelleQuelle(t *testing.T) {
	fond := fondAvecSilhouetteEssai(largeurCoupeEssai, hauteurCoupeEssai, silhouetteCoupeEssai)
	sat := satelliteDansEssai(margeCoupeEssai)
	sat.SetNRGBA(20, 15, color.NRGBA{R: 9, G: 9, B: 9, A: 100})
	b, fonds, octets := versePourLaCoupeEssai(t, fondOpaqueEssai(), fond, sat)
	if len(b.Versees) != 1 {
		t.Fatalf("bilan = %+v, attendu 1 versée", b)
	}
	verse, err := os.ReadFile(filepath.Join(fonds, mapfondsidecar.NomImageVue3D("carte")))
	if err != nil || !bytes.Equal(verse, octets) {
		t.Errorf("l'image versée n'est pas la copie octet pour octet de celle du poste (%v)", err)
	}
}

// Un pixel opaque juste au-delà de la marge, dans chacune des quatre directions et dans un coin, fait écarter l'image,
// et le motif dit combien de pixels sont hors de la zone jouable ; un pixel peu opaque (alpha 127) n'y compte pas.
func TestVerseVue3D_ImageNonCoupeeEcartee(t *testing.T) {
	fond := fondAvecSilhouetteEssai(largeurCoupeEssai, hauteurCoupeEssai, silhouetteCoupeEssai)
	cas := []struct {
		nom  string
		x, y int
	}{{"à gauche", 12, 15}, {"en haut", 20, 7}, {"à droite", 27, 15}, {"en bas", 20, 22}, {"dans le coin", 0, 0}}
	for _, c := range cas {
		sat := satelliteDansEssai(margeCoupeEssai)
		sat.SetNRGBA(c.x, c.y, color.NRGBA{R: 1, A: 255})
		b, fonds, _ := versePourLaCoupeEssai(t, fondOpaqueEssai(), fond, sat)
		if len(b.Versees) != 0 || len(b.Ecartees) != 1 || !strings.Contains(b.Ecartees[0].Motif, "image non coupée : 1 pixels opaques hors de la zone jouable") {
			t.Errorf("%s : bilan = %+v, attendu 1 écartée « image non coupée : 1 pixels opaques hors de la zone jouable »", c.nom, b)
		}
		if _, err := os.Stat(filepath.Join(fonds, mapfondsidecar.NomImageVue3D("carte"))); !os.IsNotExist(err) {
			t.Errorf("%s : une image non coupée a été versée", c.nom)
		}
	}
	sat := satelliteDansEssai(margeCoupeEssai)
	sat.SetNRGBA(0, 0, color.NRGBA{R: 1, A: 127})
	if b, _, _ := versePourLaCoupeEssai(t, fondOpaqueEssai(), fond, sat); len(b.Versees) != 1 {
		t.Errorf("alpha 127 hors silhouette : bilan = %+v, attendu 1 versée (seuil : alpha > 127)", b)
	}
}

// fondOpaqueEssai rend une image de fond entièrement opaque : sans plan, elle ne peut pas servir de silhouette.
func fondOpaqueEssai() *image.NRGBA {
	return satelliteDansEssai(image.Rect(0, 0, largeurCoupeEssai, hauteurCoupeEssai))
}

// Sans image plan, la coupe est contrôlée contre la silhouette de l'image rendu du fond.
func TestVerseVue3D_FondSansPlanControleParLeRendu(t *testing.T) {
	rendu := fondAvecSilhouetteEssai(largeurCoupeEssai, hauteurCoupeEssai, silhouetteCoupeEssai)
	b, _, _ := versePourLaCoupeEssai(t, rendu, nil, satelliteDansEssai(margeCoupeEssai))
	if len(b.Versees) != 1 {
		t.Fatalf("bilan = %+v, attendu 1 versée", b)
	}
	sat := satelliteDansEssai(margeCoupeEssai)
	sat.SetNRGBA(12, 15, color.NRGBA{R: 1, A: 255})
	b, _, _ = versePourLaCoupeEssai(t, rendu, nil, sat)
	if len(b.Versees) != 0 || len(b.Ecartees) != 1 || !strings.Contains(b.Ecartees[0].Motif, "image non coupée") {
		t.Errorf("pixel hors de la silhouette du rendu : bilan = %+v, attendu 1 écartée non coupée", b)
	}
}

// Une image dont la zone jouable est vide, ou presque, est écartée : le seuil est 5 % de la silhouette, atteint = versé.
func TestVerseVue3D_ImageVideEcartee(t *testing.T) {
	fond := fondAvecSilhouetteEssai(largeurCoupeEssai, hauteurCoupeEssai, silhouetteCoupeEssai)
	cas := []struct {
		nom       string
		couverts  int
		versee    bool
		fragments []string
	}{
		{"rien de dessiné", 0, false, []string{"image vide", "la scène n'a rien dessiné dans la zone jouable", "(0 % couvert)"}},
		{"4 % couvert", 4, false, []string{"image vide", "(4 % couvert)"}},
		{"5 % couvert", 5, true, nil},
	}
	for _, c := range cas {
		sat := image.NewNRGBA(image.Rect(0, 0, largeurCoupeEssai, hauteurCoupeEssai))
		for i := 0; i < c.couverts; i++ {
			sat.SetNRGBA(silhouetteCoupeEssai.Min.X+i, silhouetteCoupeEssai.Min.Y, color.NRGBA{R: 1, A: 255})
		}
		b, fonds, _ := versePourLaCoupeEssai(t, fondOpaqueEssai(), fond, sat)
		if c.versee {
			if len(b.Versees) != 1 {
				t.Errorf("%s : bilan = %+v, attendu 1 versée", c.nom, b)
			}
			continue
		}
		if len(b.Versees) != 0 || len(b.Ecartees) != 1 {
			t.Errorf("%s : bilan = %+v, attendu 1 écartée", c.nom, b)
			continue
		}
		for _, f := range c.fragments {
			if !strings.Contains(b.Ecartees[0].Motif, f) {
				t.Errorf("%s : motif %q, attendu %q", c.nom, b.Ecartees[0].Motif, f)
			}
		}
		if _, err := os.Stat(filepath.Join(fonds, mapfondsidecar.NomImageVue3D("carte"))); !os.IsNotExist(err) {
			t.Errorf("%s : une image a été versée malgré l'écart", c.nom)
		}
		s, err := mapfondsidecar.Load(filepath.Join(fonds, "carte.json"))
		if err != nil || s.Vue3D != nil {
			t.Errorf("%s : le sidecar porte le champ vue3d d'une image écartée (%v)", c.nom, err)
		}
	}
}

// Un fond sans silhouette lisible (sans alpha, transparent, image absente ou illisible) écarte l'image avec un motif
// explicite : jamais de versement non coupé.
func TestVerseVue3D_FondSansSilhouetteLisible(t *testing.T) {
	sat := satelliteOpaqueEssai(image.Rectangle{})
	dimensions := fondAvecSilhouetteEssai(largeurCoupeEssai+1, hauteurCoupeEssai, silhouetteCoupeEssai)
	cas := []struct {
		nom       string
		rendu     image.Image
		plan      image.Image
		abime     bool
		fragment  string
		sansRendu bool
	}{
		{nom: "fond sans alpha", rendu: fondOpaqueEssai(), fragment: "sans silhouette lisible"},
		{nom: "fond entièrement transparent", rendu: image.NewNRGBA(image.Rect(0, 0, largeurCoupeEssai, hauteurCoupeEssai)), fragment: "sans silhouette lisible"},
		{nom: "autres dimensions", rendu: dimensions, fragment: "dimensions"},
		{nom: "image du fond absente", sansRendu: true, fragment: "absente"},
		{nom: "image du fond illisible", rendu: fondOpaqueEssai(), abime: true, fragment: "illisible"},
		{nom: "plan sans alpha malgré un rendu à alpha", rendu: fondAvecSilhouetteEssai(largeurCoupeEssai, hauteurCoupeEssai, silhouetteCoupeEssai), plan: fondOpaqueEssai(), fragment: "sans silhouette lisible"},
	}
	for _, c := range cas {
		source, fonds := t.TempDir(), t.TempDir()
		cal := calageCoupeEssai()
		rendu := c.rendu
		if c.sansRendu {
			rendu = nil
		}
		publieUnFondVue3DEssai(t, fonds, "carte", cal, rendu, c.plan)
		if c.abime {
			if err := os.WriteFile(filepath.Join(fonds, "carte.webp"), []byte("pas une image"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		poseUnCalageLocalEssai(t, source, "carte", "carte.webp", mapfondsidecar.CalageDe(cal), encodeWebPEssai(t, sat))
		b, err := verseLesImagesVue3D(context.Background(), source, fonds, nil)
		if err != nil {
			t.Errorf("%s : %v", c.nom, err)
			continue
		}
		if len(b.Versees) != 0 || len(b.Echecs) != 0 || len(b.Ecartees) != 1 || !strings.Contains(b.Ecartees[0].Motif, c.fragment) {
			t.Errorf("%s : bilan = %+v, attendu 1 écartée dont le motif contient %q", c.nom, b, c.fragment)
		}
		if _, err := os.Stat(filepath.Join(fonds, mapfondsidecar.NomImageVue3D("carte"))); !os.IsNotExist(err) {
			t.Errorf("%s : une image non coupée a été versée", c.nom)
		}
	}
}
