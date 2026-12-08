package main

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"levelup/go-api/internal/mapfondsidecar"

	"github.com/HugoSmits86/nativewebp"
	"github.com/JGtm/halo-infinite-film-decoder/replay"
	"golang.org/x/image/webp"
)

// Le calage des fonds publiés des essais : 30 x 20 pixels.
const (
	largeurVue3DEssai = 30
	hauteurVue3DEssai = 20
)

func calageSidecarVue3DEssai() replay.MapBackgroundCalibration {
	return replay.MapBackgroundCalibration{MetersPerPixel: 0.1, OriginX: -1, OriginY: 12,
		WidthPx: largeurVue3DEssai, HeightPx: hauteurVue3DEssai, Convention: "c"}
}

// publieUnSidecarVue3DEssai écrit dans `fonds` le sidecar publié de `cle` et son image de fond (silhouette au centre) ;
// rend les octets du sidecar.
func publieUnSidecarVue3DEssai(t *testing.T, fonds, cle string) []byte {
	t.Helper()
	return publieUnFondVue3DEssai(t, fonds, cle, calageSidecarVue3DEssai(), fondAvecSilhouetteEssai(largeurVue3DEssai, hauteurVue3DEssai, image.Rect(10, 5, 20, 15)), nil)
}

// publieUnFondVue3DEssai écrit dans `fonds` le sidecar de `cle` au calage `cal`, l'image rendu `rendu` et, quand `plan`
// n'est pas nil, l'image plan que le sidecar nomme ; rend les octets du sidecar.
func publieUnFondVue3DEssai(t *testing.T, fonds, cle string, cal replay.MapBackgroundCalibration, rendu, plan image.Image) []byte {
	t.Helper()
	s := mapfondsidecar.MapBackground{MapBackground: replay.MapBackground{
		SchemaVersion: replay.MapBackgroundSchemaVersion, Module: cle, Image: cle + ".webp", Source: "t",
		GeneratedAt: time.Date(2026, 8, 12, 0, 0, 0, 0, time.UTC), Style: "encre", Calibration: cal,
	}}
	if rendu != nil {
		ecritUneImageWebPEssai(t, filepath.Join(fonds, s.Image), rendu)
	}
	if plan != nil {
		s.PlanImage = cle + ".plan.webp"
		ecritUneImageWebPEssai(t, filepath.Join(fonds, s.PlanImage), plan)
	}
	chemin := filepath.Join(fonds, cle+".json")
	if err := mapfondsidecar.Write(chemin, s); err != nil {
		t.Fatal(err)
	}
	octets, err := os.ReadFile(chemin)
	if err != nil {
		t.Fatal(err)
	}
	return octets
}

// octetsWebPEssai encode une image opaque de `l` x `h` pixels en WebP, `graine` rendant les octets distincts.
func octetsWebPEssai(t *testing.T, l, h int, graine uint8) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, l, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+3] = graine, 255
	}
	return encodeWebPEssai(t, img)
}

// encodeWebPEssai encode `img` en WebP comme le fait le versement.
func encodeWebPEssai(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := nativewebp.Encode(&buf, img, &nativewebp.Options{CompressionLevel: nativewebp.BestCompression}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func ecritUneImageWebPEssai(t *testing.T, chemin string, img image.Image) {
	t.Helper()
	if err := os.WriteFile(chemin, encodeWebPEssai(t, img), 0o644); err != nil {
		t.Fatal(err)
	}
}

// fondAvecSilhouetteEssai rend une image de fond de `l` x `h` pixels, opaque dans `silhouette` et transparente ailleurs.
func fondAvecSilhouetteEssai(l, h int, silhouette image.Rectangle) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, l, h))
	for y := silhouette.Min.Y; y < silhouette.Max.Y; y++ {
		for x := silhouette.Min.X; x < silhouette.Max.X; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 40, G: 40, B: 40, A: 255})
		}
	}
	return img
}

// octetsPNGEssai encode une image vide de `l` x `h` pixels en PNG.
func octetsPNGEssai(t *testing.T, l, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, l, h))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// poseUnCalageLocalEssai écrit dans `source` le fichier `<cle>.calage.json` du poste, et l'image `nomImage` si
// `octets` n'est pas nil.
func poseUnCalageLocalEssai(t *testing.T, source, cle, nomImage string, cal mapfondsidecar.CalageDeFond, octets []byte) {
	t.Helper()
	blob, err := json.Marshal(mapfondsidecar.CalageLocalVue3D{
		SchemaVersion: mapfondsidecar.VersionSchemaCalageLocalVue3D, Image: nomImage, Calibration: cal})
	if err != nil {
		t.Fatal(err)
	}
	poseUnCalageBrutEssai(t, source, cle, blob)
	if octets != nil {
		if err := os.WriteFile(filepath.Join(source, filepath.Base(nomImage)), octets, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func poseUnCalageBrutEssai(t *testing.T, source, cle string, blob []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(source, cle+mapfondsidecar.SuffixeCalageLocalVue3D), blob, 0o644); err != nil {
		t.Fatal(err)
	}
}

// empreinteDuDossierEssai rend « nom:octets » de chaque fichier du dossier, triés : deux empreintes égales
// disent que rien n'a bougé.
func empreinteDuDossierEssai(t *testing.T, dir string) []string {
	t.Helper()
	entrees, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entrees {
		octets, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, e.Name()+":"+string(octets))
	}
	sort.Strings(out)
	return out
}

func motifsDesEcartees(b bilanVue3D) map[string]string {
	out := map[string]string{}
	for _, e := range b.Ecartees {
		out[e.Cle] = e.Motif
	}
	return out
}

// preparePoste fabrique le dossier du poste et celui des fonds : une image fraîche, une périmée, une aux mauvaises
// dimensions et un PNG.
func preparePosteVue3DEssai(t *testing.T) (source, fonds string) {
	t.Helper()
	source, fonds = t.TempDir(), t.TempDir()
	juste := mapfondsidecar.CalageDe(calageSidecarVue3DEssai())
	perime := juste
	perime.OriginX += 0.5
	for _, cle := range []string{"fraiche", "perimee", "dimensions", "png"} {
		publieUnSidecarVue3DEssai(t, fonds, cle)
	}
	poseUnCalageLocalEssai(t, source, "fraiche", "fraiche.webp", juste, octetsWebPEssai(t, largeurVue3DEssai, hauteurVue3DEssai, 1))
	poseUnCalageLocalEssai(t, source, "perimee", "perimee.webp", perime, octetsWebPEssai(t, largeurVue3DEssai, hauteurVue3DEssai, 2))
	poseUnCalageLocalEssai(t, source, "dimensions", "dimensions.webp", juste, octetsWebPEssai(t, largeurVue3DEssai, hauteurVue3DEssai+1, 3))
	poseUnCalageLocalEssai(t, source, "png", "png.png", juste, octetsPNGEssai(t, largeurVue3DEssai, hauteurVue3DEssai))
	return source, fonds
}

// Le geste de bout en bout : une image fraîche est versée, la périmée, celle aux mauvaises dimensions et le PNG sont
// écartés avec leur motif, le dossier du poste ne bouge pas, les sidecars des écartées non plus.
func TestVerseLesImagesVue3D_UneVerseeTroisEcartees(t *testing.T) {
	source, fonds := preparePosteVue3DEssai(t)
	avantSource := empreinteDuDossierEssai(t, source)
	sidecarsAvant := map[string][]byte{}
	for _, cle := range []string{"perimee", "dimensions", "png"} {
		octets, err := os.ReadFile(filepath.Join(fonds, cle+".json"))
		if err != nil {
			t.Fatal(err)
		}
		sidecarsAvant[cle] = octets
	}

	b, err := verseLesImagesVue3D(context.Background(), source, fonds, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Versees) != 1 || b.Versees[0] != "fraiche" || len(b.Inchangees) != 0 || len(b.Ecartees) != 3 || len(b.Echecs) != 0 {
		t.Fatalf("bilan = %+v, attendu 1 versée (fraiche), 3 écartées", b)
	}
	motifs := motifsDesEcartees(b)
	for cle, fragment := range map[string]string{"perimee": "périmé", "dimensions": "dimensions", "png": "PNG, le dépôt ne publie que du WebP"} {
		if !strings.Contains(motifs[cle], fragment) {
			t.Errorf("motif de %s = %q, attendu un motif contenant %q", cle, motifs[cle], fragment)
		}
	}

	s, err := mapfondsidecar.Load(filepath.Join(fonds, "fraiche.json"))
	if err != nil {
		t.Fatal(err)
	}
	if s.Vue3D == nil || s.Vue3D.Image != mapfondsidecar.NomImageVue3D("fraiche") || s.Vue3D.Calibration != mapfondsidecar.CalageDe(s.Calibration) {
		t.Errorf("champ vue3d = %+v", s.Vue3D)
	}
	copie, err := os.ReadFile(filepath.Join(fonds, mapfondsidecar.NomImageVue3D("fraiche")))
	if err != nil {
		t.Fatal(err)
	}
	versee, err := webp.Decode(bytes.NewReader(copie))
	if err != nil || versee.Bounds().Dx() != largeurVue3DEssai || versee.Bounds().Dy() != hauteurVue3DEssai {
		t.Errorf("l'image versée ne se décode pas aux dimensions du calage : %v", err)
	}
	if _, _, _, a := versee.At(15, 10).RGBA(); a == 0 {
		t.Error("un pixel de la silhouette a été coupé")
	}
	for cle, avant := range sidecarsAvant {
		apres, err := os.ReadFile(filepath.Join(fonds, cle+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(avant, apres) {
			t.Errorf("le sidecar de %s, écartée, a été réécrit", cle)
		}
		if _, err := os.Stat(filepath.Join(fonds, mapfondsidecar.NomImageVue3D(cle))); !os.IsNotExist(err) {
			t.Errorf("une image a été versée pour %s, écartée", cle)
		}
	}
	if apres := empreinteDuDossierEssai(t, source); strings.Join(apres, "|") != strings.Join(avantSource, "|") {
		t.Error("le dossier du poste a été modifié")
	}
}

// Rejouer le versement sans rien changer ne réécrit rien : l'image est « inchangée » ; une image refaite (mêmes
// nom et calage, autres octets) est versée de nouveau.
func TestVerseLesImagesVue3D_Rejeu(t *testing.T) {
	source, fonds := preparePosteVue3DEssai(t)
	if _, err := verseLesImagesVue3D(context.Background(), source, fonds, nil); err != nil {
		t.Fatal(err)
	}
	sidecar, err := os.ReadFile(filepath.Join(fonds, "fraiche.json"))
	if err != nil {
		t.Fatal(err)
	}

	b, err := verseLesImagesVue3D(context.Background(), source, fonds, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Versees) != 0 || len(b.Inchangees) != 1 || b.Inchangees[0] != "fraiche" || len(b.Ecartees) != 3 {
		t.Fatalf("rejeu : bilan = %+v, attendu 1 inchangée et 3 écartées", b)
	}
	if apres, _ := os.ReadFile(filepath.Join(fonds, "fraiche.json")); !bytes.Equal(sidecar, apres) {
		t.Error("le rejeu a réécrit le sidecar")
	}

	poseUnCalageLocalEssai(t, source, "fraiche", "fraiche.webp", mapfondsidecar.CalageDe(calageSidecarVue3DEssai()),
		octetsWebPEssai(t, largeurVue3DEssai, hauteurVue3DEssai, 9))
	b, err = verseLesImagesVue3D(context.Background(), source, fonds, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Versees) != 1 || len(b.Inchangees) != 0 {
		t.Errorf("image refaite : bilan = %+v, attendu 1 versée", b)
	}
}

// Chaque raison d'écarter une image porte son motif, et rien n'est écrit dans le dossier des fonds.
func TestVerseLesImagesVue3D_MotifsDesEcartees(t *testing.T) {
	juste := mapfondsidecar.CalageDe(calageSidecarVue3DEssai())
	webp := octetsWebPEssai(t, largeurVue3DEssai, hauteurVue3DEssai, 1)
	cas := []struct {
		nom     string
		prepare func(t *testing.T, source string)
		motif   string
	}{
		{"fond publié absent", func(t *testing.T, s string) { poseUnCalageLocalEssai(t, s, "sans_fond", "sans_fond.webp", juste, webp) }, "fond publié"},
		{"calage illisible", func(t *testing.T, s string) { poseUnCalageBrutEssai(t, s, "carte", []byte("{pas du json")) }, "illisible"},
		{"version inconnue", func(t *testing.T, s string) {
			blob, _ := json.Marshal(mapfondsidecar.CalageLocalVue3D{SchemaVersion: 7, Image: "carte.webp", Calibration: juste})
			poseUnCalageBrutEssai(t, s, "carte", blob)
		}, "version"},
		{"nom hors convention", func(t *testing.T, s string) { poseUnCalageLocalEssai(t, s, "carte", "../carte.webp", juste, nil) }, "nom d'image"},
		{"image absente", func(t *testing.T, s string) { poseUnCalageLocalEssai(t, s, "carte", "carte.webp", juste, nil) }, "absente"},
		{"image illisible", func(t *testing.T, s string) {
			poseUnCalageLocalEssai(t, s, "carte", "carte.webp", juste, []byte("pas une image"))
		}, "illisible"},
		{"png déguisé en webp", func(t *testing.T, s string) {
			poseUnCalageLocalEssai(t, s, "carte", "carte.webp", juste, octetsPNGEssai(t, largeurVue3DEssai, hauteurVue3DEssai))
		}, "illisible"},
	}
	for _, c := range cas {
		source, fonds := t.TempDir(), t.TempDir()
		publieUnSidecarVue3DEssai(t, fonds, "carte")
		avant := empreinteDuDossierEssai(t, fonds)
		c.prepare(t, source)
		b, err := verseLesImagesVue3D(context.Background(), source, fonds, nil)
		if err != nil {
			t.Errorf("%s : %v", c.nom, err)
			continue
		}
		if len(b.Versees) != 0 || len(b.Ecartees) != 1 || !strings.Contains(b.Ecartees[0].Motif, c.motif) {
			t.Errorf("%s : bilan = %+v, attendu une écartée dont le motif contient %q", c.nom, b, c.motif)
		}
		if apres := empreinteDuDossierEssai(t, fonds); strings.Join(apres, "|") != strings.Join(avant, "|") {
			t.Errorf("%s : le dossier des fonds a bougé", c.nom)
		}
	}
}

// -maps limite le versement aux clés demandées : les autres ne sont ni versées ni écartées.
func TestVerseLesImagesVue3D_RespecteLaSelection(t *testing.T) {
	source, fonds := preparePosteVue3DEssai(t)
	b, err := verseLesImagesVue3D(context.Background(), source, fonds, filtreDe("png,fraiche"))
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Versees) != 1 || len(b.Ecartees) != 1 || b.Ecartees[0].Cle != "png" {
		t.Errorf("bilan = %+v, attendu fraiche versée et png écartée, rien d'autre", b)
	}
}

// Un dossier du poste introuvable est une erreur, pas un versement vide.
func TestVerseLesImagesVue3D_DossierSourceIntrouvable(t *testing.T) {
	if _, err := verseLesImagesVue3D(context.Background(), filepath.Join(t.TempDir(), "absent"), t.TempDir(), nil); err == nil {
		t.Error("un dossier source absent doit être une erreur")
	}
}

// Le geste complet par la ligne de commande : code 0 avec des écartées, 1 sans dossier du poste ; le dossier des fonds
// désigné par -out-dir n'est pas créé quand il n'existe pas.
func TestExecuteVue3DSeul_CodesDeSortie(t *testing.T) {
	source, fonds := preparePosteVue3DEssai(t)
	var sortie bytes.Buffer
	if code := execute(context.Background(), []string{"--vue3d-seul", "--vue3d-depuis", source, "--out-dir", fonds}, &sortie); code != 0 {
		t.Errorf("code = %d, attendu 0 (les écartées ne sont pas un échec)", code)
	}
	s, err := mapfondsidecar.Load(filepath.Join(fonds, "fraiche.json"))
	if err != nil || s.Vue3D == nil {
		t.Errorf("l'image fraîche n'a pas été versée par la ligne de commande : %v", err)
	}
	absent := filepath.Join(t.TempDir(), "absent")
	if code := execute(context.Background(), []string{"--vue3d-seul", "--vue3d-depuis", filepath.Join(source, "absent"), "--out-dir", fonds}, &sortie); code != 1 {
		t.Errorf("dossier du poste absent : code = %d, attendu 1", code)
	}
	if code := execute(context.Background(), []string{"--vue3d-seul", "--vue3d-depuis", source, "--out-dir", absent}, &sortie); code != 1 {
		t.Errorf("dossier des fonds absent : code = %d, attendu 1", code)
	}
	if _, err := os.Stat(absent); !os.IsNotExist(err) {
		t.Error("le dossier des fonds absent a été créé")
	}
}
