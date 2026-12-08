package main

// La coupe d'une image « Satellite » à la silhouette du fond, au versement (`-vue3d-seul`).
//
// La scène rend aussi ce qui entoure la carte jouable. Le versement ne garde que les pixels que couvre la silhouette
// du fond par défaut (l'alpha opaque de l'image plan, sinon celui de l'image rendu), élargie d'un mètre pour ne pas
// couper les murs ; le reste devient entièrement transparent. Le calage ne change pas, donc les positions restent
// justes. Une image dont la zone jouable est presque vide est refusée : mieux vaut pas d'image qu'une image creuse.

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"io/fs"
	"math"
	"os"
	"path/filepath"

	"levelup/go-api/internal/mapfondsidecar"

	"github.com/HugoSmits86/nativewebp"
	"golang.org/x/image/webp"
)

const (
	// seuilOpaqueVue3D : un pixel est opaque quand son alpha dépasse cette valeur (comme `planMask.ts` côté web).
	seuilOpaqueVue3D = 127
	// margeSilhouetteVue3DMetres : l'élargissement de la silhouette avant la coupe.
	margeSilhouetteVue3DMetres = 1.0
	// seuilCouvertureVue3DPourcent : sous cette part (stricte) de la silhouette couverte par le Satellite, l'image est
	// refusée comme vide.
	seuilCouvertureVue3DPourcent = 5
)

// optionsWebPVue3D : l'encodage du Satellite coupé. Sans perte et déterministe : les mêmes pixels donnent les mêmes
// octets, ce qui fait tenir le contrôle « inchangée » du versement.
var optionsWebPVue3D = &nativewebp.Options{CompressionLevel: nativewebp.BestCompression}

// silhouetteVue3D : le masque des pixels opaques du fond par défaut, ligne après ligne (1 = opaque).
type silhouetteVue3D struct {
	pixels []uint8
	l, h   int
	// compte : le nombre de pixels opaques.
	compte int
}

// coupeLImageVue3D rend les octets WebP du Satellite `octets` coupé à la silhouette du fond `s` publié dans `fonds`.
// Un motif non vide dit pourquoi l'image est écartée (fond sans silhouette lisible, image vide) ; une erreur est un
// échec de lecture ou d'encodage.
func coupeLImageVue3D(fonds string, s *mapfondsidecar.MapBackground, octets []byte) ([]byte, string, error) {
	sil, motif, err := lisLaSilhouetteVue3D(fonds, s)
	if motif != "" || err != nil {
		return nil, motif, err
	}
	decode, err := webp.Decode(bytes.NewReader(octets))
	if err != nil {
		return nil, "image illisible (WebP attendu) : " + err.Error(), nil
	}
	sat := versNRGBAVue3D(decode)
	if sat.Bounds().Dx() != sil.l || sat.Bounds().Dy() != sil.h {
		return nil, fmt.Sprintf("dimensions de l'image %dx%d px, fond de %dx%d px", sat.Bounds().Dx(), sat.Bounds().Dy(), sil.l, sil.h), nil
	}
	couverts := 0
	for i, dedans := range sil.pixels {
		if dedans == 1 && sat.Pix[4*i+3] > seuilOpaqueVue3D {
			couverts++
		}
	}
	if couverts*100 < seuilCouvertureVue3DPourcent*sil.compte {
		return nil, fmt.Sprintf("image vide : la scène n'a rien dessiné dans la zone jouable (%d %% couvert)", couverts*100/sil.compte), nil
	}
	rayon := int(math.Ceil(margeSilhouetteVue3DMetres / s.Calibration.MetersPerPixel))
	elargie := dilateEnCarre(sil.pixels, sil.l, sil.h, rayon)
	for i, dedans := range elargie {
		if dedans == 0 {
			sat.Pix[4*i], sat.Pix[4*i+1], sat.Pix[4*i+2], sat.Pix[4*i+3] = 0, 0, 0, 0
		}
	}
	var buf bytes.Buffer
	if err := nativewebp.Encode(&buf, sat, optionsWebPVue3D); err != nil {
		return nil, "", fmt.Errorf("encodage du Satellite coupé : %w", err)
	}
	return buf.Bytes(), "", nil
}

// lisLaSilhouetteVue3D lit l'image du fond par défaut (le plan quand le sidecar en nomme un, sinon l'image rendu) et
// en tire la silhouette. Un fond absent, illisible, d'autres dimensions que le calage, sans alpha ou sans aucun pixel
// opaque n'a pas de silhouette lisible : motif d'écart, jamais un versement non coupé.
func lisLaSilhouetteVue3D(fonds string, s *mapfondsidecar.MapBackground) (silhouetteVue3D, string, error) {
	nom := s.PlanImage
	if nom == "" {
		nom = s.Image
	}
	if nom == "" || nom != filepath.Base(nom) {
		return silhouetteVue3D{}, fmt.Sprintf("fond sans silhouette lisible : nom d'image de fond %q hors convention", nom), nil
	}
	octets, err := os.ReadFile(filepath.Join(fonds, nom)) //nolint:gosec // nom de base contrôlé ci-dessus
	if errors.Is(err, fs.ErrNotExist) {
		return silhouetteVue3D{}, "fond sans silhouette lisible : image du fond absente : " + nom, nil
	}
	if err != nil {
		return silhouetteVue3D{}, "", err
	}
	img, _, err := image.Decode(bytes.NewReader(octets))
	if err != nil {
		return silhouetteVue3D{}, fmt.Sprintf("fond sans silhouette lisible : image du fond %s illisible : %v", nom, err), nil
	}
	cal := s.Calibration
	if b := img.Bounds(); b.Dx() != cal.WidthPx || b.Dy() != cal.HeightPx {
		return silhouetteVue3D{}, fmt.Sprintf("dimensions de l'image du fond %s : %dx%d px, calage de %dx%d px", nom, b.Dx(), b.Dy(), cal.WidthPx, cal.HeightPx), nil
	}
	if cal.MetersPerPixel <= 0 {
		return silhouetteVue3D{}, "calage sans échelle : la marge d'un mètre ne se convertit pas en pixels", nil
	}
	fond := versNRGBAVue3D(img)
	sil := silhouetteVue3D{pixels: make([]uint8, cal.WidthPx*cal.HeightPx), l: cal.WidthPx, h: cal.HeightPx}
	for i := range sil.pixels {
		if fond.Pix[4*i+3] > seuilOpaqueVue3D {
			sil.pixels[i] = 1
			sil.compte++
		}
	}
	if sil.compte == 0 || sil.compte == len(sil.pixels) {
		return silhouetteVue3D{}, fmt.Sprintf("fond sans silhouette lisible : l'image du fond %s n'a pas d'alpha qui découpe la carte", nom), nil
	}
	return sil, "", nil
}

// versNRGBAVue3D rend une copie de `img` en NRGBA aux bornes ramenées à l'origine.
func versNRGBAVue3D(img image.Image) *image.NRGBA {
	b := img.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)
	return out
}

// dilateEnCarre élargit le masque `m` (l x h, 1 = dedans) de `rayon` pixels : un pixel est dedans quand un pixel du
// masque l'est dans le carré de côté 2*rayon+1 centré sur lui. Le carré est séparable (une passe par ligne, une par
// colonne, chacune par sommes cumulées) : le coût est linéaire en nombre de pixels, indépendant du rayon. Il déborde
// du disque d'un mètre dans les diagonales (au plus racine de 2 fois la marge), ce qui ne peut que garder un peu plus de
// mur.
func dilateEnCarre(m []uint8, l, h, rayon int) []uint8 {
	horizontal := make([]uint8, len(m))
	cumul := make([]int32, max(l, h)+1)
	for y := 0; y < h; y++ {
		ligne := m[y*l : (y+1)*l]
		for x, v := range ligne {
			cumul[x+1] = cumul[x] + int32(v)
		}
		for x := 0; x < l; x++ {
			if cumul[min(x+rayon+1, l)]-cumul[max(x-rayon, 0)] > 0 {
				horizontal[y*l+x] = 1
			}
		}
	}
	out := make([]uint8, len(m))
	for x := 0; x < l; x++ {
		for y := 0; y < h; y++ {
			cumul[y+1] = cumul[y] + int32(horizontal[y*l+x])
		}
		for y := 0; y < h; y++ {
			if cumul[min(y+rayon+1, h)]-cumul[max(y-rayon, 0)] > 0 {
				out[y*l+x] = 1
			}
		}
	}
	return out
}
