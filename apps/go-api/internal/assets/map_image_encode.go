package assets

// map_image_encode.go — réduction et encodage des images de carte dérivées (KindMapHero,
// KindMapThumb). Les octets reçus de Discovery sont des PNG ou des JPEG (parfois du WebP) de
// 1516 px de large ; le cache en garde un JPEG, au plus mapHeroMaxWidth (grande image) ou
// mapThumbWidth (vignette) de large. Aucune dépendance au-delà de la bibliothèque standard et de
// golang.org/x/image.

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png" // décodeur PNG, enregistré par effet de bord

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // décodeur WebP (sans perte), enregistré par effet de bord
)

// mapImageProfile est la cible d'un kind dérivé : largeur maximale de sortie et qualité JPEG.
type mapImageProfile struct {
	maxWidth int
	quality  int
}

var (
	// mapHeroProfile : la grande image passe telle quelle jusqu'à 1600 px (les 1516 px mesurés ne
	// sont pas réduits), qualité 82.
	mapHeroProfile = mapImageProfile{maxWidth: 1600, quality: 82}
	// mapThumbProfile : la vignette des tableaux, 320 px de large, qualité 80.
	mapThumbProfile = mapImageProfile{maxWidth: 320, quality: 80}
)

// mapImageMaxDimension refuse, avant tout décodage, une image dont un côté dépasse cette taille : le
// décodage alloue largeur x hauteur x 4 octets.
const mapImageMaxDimension = 4096

// errMapImageTooLarge signale une image au-delà de mapImageMaxDimension.
var errMapImageTooLarge = errors.New("assets: image de carte trop grande")

// encodeMapImage décode raw, la réduit à p.maxWidth si elle est plus large (hauteur au prorata,
// jamais d'agrandissement) et la rend encodée en JPEG de qualité p.quality, avec son type MIME.
// Une image illisible, vide ou plus grande que mapImageMaxDimension est une erreur.
func encodeMapImage(raw []byte, p mapImageProfile) (out []byte, mime string, err error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, "", fmt.Errorf("assets: image de carte illisible : %w", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, "", fmt.Errorf("assets: image de carte vide (%dx%d)", cfg.Width, cfg.Height)
	}
	if cfg.Width > mapImageMaxDimension || cfg.Height > mapImageMaxDimension {
		return nil, "", fmt.Errorf("%w : %dx%d", errMapImageTooLarge, cfg.Width, cfg.Height)
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, "", fmt.Errorf("assets: décodage de l'image de carte : %w", err)
	}
	if cfg.Width > p.maxWidth {
		h := max(1, cfg.Height*p.maxWidth/cfg.Width)
		dst := image.NewRGBA(image.Rect(0, 0, p.maxWidth, h))
		draw.CatmullRom.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Src, nil)
		img = dst
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: p.quality}); err != nil {
		return nil, "", fmt.Errorf("assets: encodage JPEG de l'image de carte : %w", err)
	}
	return buf.Bytes(), MimeImageJPEG, nil
}
