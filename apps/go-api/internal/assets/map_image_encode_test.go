package assets

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

// syntheticImage rend une image dégradée w x h, encodée par enc.
func syntheticImage(t *testing.T, w, h int, enc func(*bytes.Buffer, image.Image) error) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 255 / w), G: uint8(y * 255 / h), B: 120, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := enc(&buf, img); err != nil {
		t.Fatalf("encodage de la fixture : %v", err)
	}
	return buf.Bytes()
}

func pngFixture(t *testing.T, w, h int) []byte {
	return syntheticImage(t, w, h, func(b *bytes.Buffer, i image.Image) error { return png.Encode(b, i) })
}

func jpegFixture(t *testing.T, w, h int) []byte {
	return syntheticImage(t, w, h, func(b *bytes.Buffer, i image.Image) error { return jpeg.Encode(b, i, nil) })
}

func decodedSize(t *testing.T, data []byte) image.Point {
	t.Helper()
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("sortie illisible : %v", err)
	}
	if format != "jpeg" {
		t.Fatalf("format de sortie %q, attendu jpeg", format)
	}
	return image.Point{X: cfg.Width, Y: cfg.Height}
}

func TestEncodeMapImage_VignetteReduiteA320(t *testing.T) {
	out, mime, err := encodeMapImage(pngFixture(t, 1516, 852), mapThumbProfile)
	if err != nil {
		t.Fatal(err)
	}
	if mime != MimeImageJPEG {
		t.Errorf("MIME %q, attendu %q", mime, MimeImageJPEG)
	}
	size := decodedSize(t, out)
	if size.X != 320 {
		t.Errorf("largeur %d, attendu 320", size.X)
	}
	if want := 852 * 320 / 1516; size.Y != want {
		t.Errorf("hauteur %d, attendu %d (au prorata)", size.Y, want)
	}
}

func TestEncodeMapImage_GrandeImageInchangeeSousLePlafond(t *testing.T) {
	out, _, err := encodeMapImage(jpegFixture(t, 1516, 852), mapHeroProfile)
	if err != nil {
		t.Fatal(err)
	}
	if size := decodedSize(t, out); size != (image.Point{X: 1516, Y: 852}) {
		t.Errorf("taille %v, attendu 1516x852 (pas de réduction)", size)
	}
}

func TestEncodeMapImage_GrandeImageReduiteAuPlafond(t *testing.T) {
	out, _, err := encodeMapImage(pngFixture(t, 2000, 1000), mapHeroProfile)
	if err != nil {
		t.Fatal(err)
	}
	if size := decodedSize(t, out); size != (image.Point{X: 1600, Y: 800}) {
		t.Errorf("taille %v, attendu 1600x800", size)
	}
}

func TestEncodeMapImage_JamaisAgrandie(t *testing.T) {
	out, _, err := encodeMapImage(pngFixture(t, 200, 100), mapThumbProfile)
	if err != nil {
		t.Fatal(err)
	}
	if size := decodedSize(t, out); size != (image.Point{X: 200, Y: 100}) {
		t.Errorf("taille %v, attendu 200x100 (jamais d'agrandissement)", size)
	}
}

func TestEncodeMapImage_RefuseAuDela4096(t *testing.T) {
	// En-tête PNG déclarant 5000 x 10 : refusé par DecodeConfig avant tout décodage de pixels.
	_, _, err := encodeMapImage(pngFixture(t, 5000, 10), mapHeroProfile)
	if !errors.Is(err, errMapImageTooLarge) {
		t.Errorf("erreur %v, attendu errMapImageTooLarge", err)
	}
}

func TestEncodeMapImage_OctetsIllisibles(t *testing.T) {
	for name, raw := range map[string][]byte{"vide": nil, "texte": []byte("pas une image"), "tronque": pngFixture(t, 40, 40)[:30]} {
		if _, _, err := encodeMapImage(raw, mapHeroProfile); err == nil {
			t.Errorf("%s : erreur attendue", name)
		}
	}
}
