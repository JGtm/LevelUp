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
	"golang.org/x/image/webp"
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
// le dossier des fonds et, quand l'image est versée, ses pixels.
func versePourLaCoupeEssai(t *testing.T, rendu, plan, sat image.Image) (bilanVue3D, string, *image.NRGBA) {
	t.Helper()
	source, fonds := t.TempDir(), t.TempDir()
	cal := calageCoupeEssai()
	publieUnFondVue3DEssai(t, fonds, "carte", cal, rendu, plan)
	poseUnCalageLocalEssai(t, source, "carte", "carte.webp", mapfondsidecar.CalageDe(cal), encodeWebPEssai(t, sat))
	b, err := verseLesImagesVue3D(context.Background(), source, fonds, nil)
	if err != nil {
		t.Fatal(err)
	}
	octets, err := os.ReadFile(filepath.Join(fonds, mapfondsidecar.NomImageVue3D("carte")))
	if err != nil {
		return b, fonds, nil
	}
	decode, err := webp.Decode(bytes.NewReader(octets))
	if err != nil {
		t.Fatalf("image versée illisible : %v", err)
	}
	if decode.Bounds() != image.Rect(0, 0, largeurCoupeEssai, hauteurCoupeEssai) {
		t.Fatalf("dimensions versées %v, attendu celles du calage", decode.Bounds())
	}
	nrgba := image.NewNRGBA(decode.Bounds())
	for y := 0; y < hauteurCoupeEssai; y++ {
		for x := 0; x < largeurCoupeEssai; x++ {
			nrgba.Set(x, y, decode.At(x, y))
		}
	}
	return b, fonds, nrgba
}

// Un pixel dans la silhouette est gardé tel quel, un pixel dans la marge d'un mètre (2 pixels) aussi, un pixel au-delà
// devient transparent ; l'alpha du Satellite n'est jamais relevé.
func TestVerseVue3D_CoupeALaSilhouette(t *testing.T) {
	fond := fondAvecSilhouetteEssai(largeurCoupeEssai, hauteurCoupeEssai, silhouetteCoupeEssai)
	sat := satelliteOpaqueEssai(image.Rectangle{})
	sat.SetNRGBA(20, 15, color.NRGBA{R: 9, G: 9, B: 9, A: 100})
	b, _, v := versePourLaCoupeEssai(t, fondOpaqueEssai(), fond, sat)
	if len(b.Versees) != 1 || v == nil {
		t.Fatalf("bilan = %+v, attendu 1 versée", b)
	}
	cas := []struct {
		nom   string
		x, y  int
		alpha uint8
	}{
		{"dans la silhouette", 17, 12, 255},
		{"alpha du Satellite conservé", 20, 15, 100},
		{"bord de la marge, à gauche", 13, 15, 255},
		{"bord de la marge, en haut", 20, 8, 255},
		{"bord de la marge, en bas", 20, 21, 255},
		{"bord de la marge, à droite", 26, 15, 255},
		{"au-delà de la marge, à gauche", 12, 15, 0},
		{"au-delà de la marge, en haut", 20, 7, 0},
		{"au-delà de la marge, à droite", 27, 15, 0},
		{"au-delà de la marge, en bas", 20, 22, 0},
		{"coin de l'image", 0, 0, 0},
	}
	for _, c := range cas {
		if got := v.NRGBAAt(c.x, c.y).A; got != c.alpha {
			t.Errorf("%s (%d,%d) : alpha %d, attendu %d", c.nom, c.x, c.y, got, c.alpha)
		}
	}
}

// fondOpaqueEssai rend une image de fond entièrement opaque : sans plan, elle ne peut pas servir de silhouette.
func fondOpaqueEssai() *image.NRGBA {
	return satelliteOpaqueEssai(image.Rectangle{})
}

// Sans image plan, la silhouette est celle de l'image rendu du fond.
func TestVerseVue3D_FondSansPlanCoupeParLeRendu(t *testing.T) {
	rendu := fondAvecSilhouetteEssai(largeurCoupeEssai, hauteurCoupeEssai, silhouetteCoupeEssai)
	b, _, v := versePourLaCoupeEssai(t, rendu, nil, satelliteOpaqueEssai(image.Rectangle{}))
	if len(b.Versees) != 1 || v == nil {
		t.Fatalf("bilan = %+v, attendu 1 versée", b)
	}
	if v.NRGBAAt(20, 15).A != 255 || v.NRGBAAt(12, 15).A != 0 || v.NRGBAAt(0, 0).A != 0 {
		t.Error("la coupe n'a pas suivi la silhouette de l'image rendu")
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
		// Des pixels opaques HORS silhouette ne comptent pas : ils ne rendent pas l'image non vide.
		sat.SetNRGBA(1, 1, color.NRGBA{A: 255})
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

// L'encodage est déterministe : deux versements de la même image donnent les mêmes octets, ce qui fait tenir le contrôle
// « inchangée ».
func TestVerseVue3D_EncodageDeterministe(t *testing.T) {
	fond := fondAvecSilhouetteEssai(largeurCoupeEssai, hauteurCoupeEssai, silhouetteCoupeEssai)
	sat := satelliteOpaqueEssai(image.Rect(0, 0, 3, 3))
	var octets [2][]byte
	for i := range octets {
		_, fonds, _ := versePourLaCoupeEssai(t, fondOpaqueEssai(), fond, sat)
		var err error
		if octets[i], err = os.ReadFile(filepath.Join(fonds, mapfondsidecar.NomImageVue3D("carte"))); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(octets[0], octets[1]) {
		t.Error("deux versements de la même image donnent des octets différents")
	}
}
