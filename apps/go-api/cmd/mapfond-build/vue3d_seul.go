package main

// Le geste -vue3d-seul : verse dans le dossier des fonds publiés les images « Vue 3D » rendues sur le poste.
//
// Le poste range, pour chaque carte, une image et un fichier `<cle>.calage.json` qui recopie le calage du fond auquel
// elle a été rendue (`mapfondsidecar.CalageLocalVue3D`). Le versement ne croit aucun des deux sur parole : une image
// n'entre dans le dépôt que si son fond est publié, si elle est en WebP, si la copie de calage est celle du sidecar et
// si l'image se décode aux dimensions de ce calage. Elle est alors contrôlée contre la silhouette du fond (vue3d_coupe.go) : refusée
// si elle garde des pixels opaques hors de la zone jouable ou si la scène n'y a presque rien dessiné. Une image qui ne passe pas est « écartée » avec son motif ; le
// dossier du poste n'est jamais modifié.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/mapfondsidecar"

	"golang.org/x/image/webp"
)

// ecarteeVue3D : une image qui n'a pas été versée, ou un versement en échec, avec la raison.
type ecarteeVue3D struct {
	Cle, Motif string
}

// bilanVue3D est le rapport du versement : les clés versées et inchangées, les images écartées et les échecs
// d'écriture (un échec est une erreur de l'outil, une écartée est une image qui ne mérite pas d'entrer).
type bilanVue3D struct {
	Versees, Inchangees []string
	Ecartees, Echecs    []ecarteeVue3D
}

// motifPNGVue3D : le motif d'une image du poste restée en PNG.
const motifPNGVue3D = "PNG, le dépôt ne publie que du WebP"

// etatVue3D : ce qu'un versement a fait d'une image.
type etatVue3D int

const (
	vue3DVersee etatVue3D = iota
	vue3DInchangee
)

// verseLesImagesVue3D parcourt les `<cle>.calage.json` du dossier du poste `depuis` (ceux de `filtre`, tous quand il
// est nil) et verse dans `fonds` chaque image qui passe les contrôles. Rend une erreur seulement quand le dossier du
// poste est illisible.
func verseLesImagesVue3D(ctx context.Context, depuis, fonds string, filtre map[string]bool) (bilanVue3D, error) {
	entrees, err := os.ReadDir(depuis)
	if err != nil {
		return bilanVue3D{}, fmt.Errorf("dossier du poste illisible : %w", err)
	}
	var b bilanVue3D
	for _, e := range entrees {
		cle, ok := strings.CutSuffix(e.Name(), mapfondsidecar.SuffixeCalageLocalVue3D)
		if !ok || cle == "" || e.IsDir() || (filtre != nil && !filtre[cle]) {
			continue
		}
		etat, motif, err := verseUneImageVue3D(ctx, depuis, fonds, cle)
		switch {
		case err != nil:
			slog.ErrorContext(ctx, "mapfond: versement de l'image Vue 3D impossible", "err", err, "carte", cle)
			b.Echecs = append(b.Echecs, ecarteeVue3D{Cle: cle, Motif: err.Error()})
		case motif != "":
			slog.DebugContext(ctx, "mapfond: image Vue 3D ecartee", "carte", cle, "motif", motif)
			b.Ecartees = append(b.Ecartees, ecarteeVue3D{Cle: cle, Motif: motif})
		case etat == vue3DInchangee:
			b.Inchangees = append(b.Inchangees, cle)
		default:
			slog.InfoContext(ctx, "mapfond: image Vue 3D versee", "carte", cle)
			b.Versees = append(b.Versees, cle)
		}
	}
	return b, nil
}

// verseUneImageVue3D contrôle l'image de la clé `cle` puis la verse. Un motif non vide dit pourquoi elle est écartée
// (rien n'est écrit) ; une erreur est un échec de lecture ou d'écriture, pas un jugement sur l'image.
func verseUneImageVue3D(ctx context.Context, depuis, fonds, cle string) (etat etatVue3D, motif string, err error) {
	cheminSidecar := filepath.Join(fonds, cle+".json")
	s, err := mapfondsidecar.Load(cheminSidecar)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, "fond publié absent : pas de sidecar " + cle + ".json", nil
	}
	if err != nil {
		return 0, "", err
	}
	local, motif := lisLeCalageLocalVue3D(depuis, cle)
	if motif != "" {
		return 0, motif, nil
	}
	octets, motif, err := lisLImageDuPoste(depuis, local, s)
	if motif != "" || err != nil {
		return 0, motif, err
	}
	motif, err = controleLaCoupeVue3D(fonds, s, octets)
	if motif != "" || err != nil {
		return 0, motif, err
	}
	etat, err = poseLImageVue3D(ctx, fonds, cle, octets, s)
	return etat, "", err
}

// lisLeCalageLocalVue3D lit `<cle>.calage.json` du poste. Un fichier illisible, d'une version inconnue ou qui nomme une
// image hors convention est une image écartée.
func lisLeCalageLocalVue3D(depuis, cle string) (mapfondsidecar.CalageLocalVue3D, string) {
	blob, err := os.ReadFile(filepath.Join(depuis, cle+mapfondsidecar.SuffixeCalageLocalVue3D)) //nolint:gosec // dossier du poste choisi par l'utilisateur
	if err != nil {
		return mapfondsidecar.CalageLocalVue3D{}, "fichier de calage illisible : " + err.Error()
	}
	var local mapfondsidecar.CalageLocalVue3D
	if err := json.Unmarshal(blob, &local); err != nil {
		return local, "fichier de calage illisible : " + err.Error()
	}
	if local.SchemaVersion != mapfondsidecar.VersionSchemaCalageLocalVue3D {
		return local, fmt.Sprintf("version %d du fichier de calage inconnue", local.SchemaVersion)
	}
	if !mapfondsidecar.NomImageLocaleVue3DSur(cle, local.Image) {
		return local, fmt.Sprintf("nom d'image hors convention : %q", local.Image)
	}
	return local, ""
}

// lisLImageDuPoste rend les octets de l'image du poste décrite par `local` quand elle est en WebP, rendue au calage du
// sidecar `s` et décodable à ses dimensions ; sinon le motif qui l'écarte.
func lisLImageDuPoste(depuis string, local mapfondsidecar.CalageLocalVue3D, s *mapfondsidecar.MapBackground) ([]byte, string, error) {
	if strings.EqualFold(filepath.Ext(local.Image), ".png") {
		return nil, motifPNGVue3D, nil
	}
	if !local.Calibration.EstCelui(s.Calibration) {
		return nil, "calage périmé : l'image a été rendue à un autre calage que celui du fond publié", nil
	}
	octets, err := os.ReadFile(filepath.Join(depuis, local.Image)) //nolint:gosec // nom contrôlé par NomImageLocaleVue3DSur
	if errors.Is(err, fs.ErrNotExist) {
		return nil, "image absente : " + local.Image, nil
	}
	if err != nil {
		return nil, "", err
	}
	cfg, err := webp.DecodeConfig(bytes.NewReader(octets))
	if err != nil {
		return nil, "image illisible (WebP attendu) : " + err.Error(), nil
	}
	if cfg.Width != s.Calibration.WidthPx || cfg.Height != s.Calibration.HeightPx {
		return nil, fmt.Sprintf("dimensions de l'image %dx%d px, calage de %dx%d px", cfg.Width, cfg.Height,
			s.Calibration.WidthPx, s.Calibration.HeightPx), nil
	}
	if _, err := webp.Decode(bytes.NewReader(octets)); err != nil {
		return nil, "image illisible (WebP attendu) : " + err.Error(), nil
	}
	return octets, "", nil
}

// poseLImageVue3D copie l'image dans le dossier des fonds et nomme le champ `vue3d` dans le sidecar `s`. Une image
// déjà publiée aux mêmes octets sous le même champ est « inchangée » : rien n'est réécrit. L'image est écrite avant le
// sidecar, et retirée si le sidecar ne s'écrit pas, pour qu'aucun fichier `.vue3d.` ne reste sans sidecar qui le nomme.
func poseLImageVue3D(ctx context.Context, fonds, cle string, octets []byte, s *mapfondsidecar.MapBackground) (etatVue3D, error) {
	voulu := &mapfondsidecar.MapBackgroundVue3D{Image: mapfondsidecar.NomImageVue3D(cle), Calibration: mapfondsidecar.CalageDe(s.Calibration)}
	destination := filepath.Join(fonds, voulu.Image)
	existant, errLecture := os.ReadFile(destination) //nolint:gosec // nom produit par NomImageVue3D
	if errLecture != nil && !errors.Is(errLecture, fs.ErrNotExist) {
		return 0, errLecture
	}
	memesOctets := errLecture == nil && bytes.Equal(existant, octets)
	if memesOctets && s.Vue3D != nil && *s.Vue3D == *voulu {
		return vue3DInchangee, nil
	}
	if !memesOctets {
		if err := ecritAtomiquement(destination, octets); err != nil {
			return 0, err
		}
	}
	s.Vue3D = voulu
	if err := mapfondsidecar.Write(filepath.Join(fonds, cle+".json"), *s); err != nil {
		if errLecture != nil {
			if errRetrait := os.Remove(destination); errRetrait != nil {
				slog.WarnContext(ctx, "mapfond: image Vue 3D versee non retiree apres l'echec du sidecar", "err", errRetrait, "path", destination)
			}
		}
		return 0, err
	}
	return vue3DVersee, nil
}

// ecritAtomiquement écrit `octets` dans `destination` par un fichier temporaire du même dossier : un lecteur ne voit
// jamais une image à moitié écrite.
func ecritAtomiquement(destination string, octets []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(destination), ".vue3d-*.tmp")
	if err != nil {
		return err
	}
	_, errEcriture := tmp.Write(octets)
	errFermeture := tmp.Close()
	if err := errors.Join(errEcriture, errFermeture); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	if err := os.Rename(tmp.Name(), destination); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	return nil
}

// dossierDesFondsVue3D rend le dossier des fonds publiés : celui de `-out-dir`, sinon celui du PathResolver. Il doit
// exister : le versement ne crée rien.
func dossierDesFondsVue3D(slug, outDir string) (string, error) {
	dir := outDir
	if dir == "" {
		racine, err := title.FindRepoRoot()
		if err != nil {
			return "", fmt.Errorf("racine du dépôt : %w", err)
		}
		dir = title.NewPathResolver(racine).MapBackgroundDir(slug)
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", fmt.Errorf("dossier des fonds : %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("dossier des fonds %s : pas un dossier", dir)
	}
	return dir, nil
}

// executeVue3DSeul lance le versement, écrit le rapport (versées, inchangées, écartées avec leur motif, échecs) et rend
// le code de sortie : 1 pour un dossier illisible ou un échec d'écriture, 0 sinon (une écartée n'est pas un échec).
func executeVue3DSeul(ctx context.Context, o options) int {
	fonds, err := dossierDesFondsVue3D(o.titleSlug, o.outDir)
	if err != nil {
		slog.ErrorContext(ctx, "préparation", "err", err)
		return 1
	}
	b, err := verseLesImagesVue3D(ctx, o.vue3dDepuis, fonds, filtreDe(o.maps))
	if err != nil {
		slog.ErrorContext(ctx, "versement des images Vue 3D", "err", err, "depuis", o.vue3dDepuis)
		return 1
	}
	slog.InfoContext(ctx, "vue 3D seul termine", "versees", len(b.Versees), "inchangees", len(b.Inchangees),
		"ecartees", len(b.Ecartees), "echecs", len(b.Echecs), "sortie", fonds)
	for _, e := range b.Ecartees {
		slog.InfoContext(ctx, "vue 3D ecartee", "carte", e.Cle, "motif", e.Motif)
	}
	if len(b.Echecs) > 0 {
		return 1
	}
	return 0
}
