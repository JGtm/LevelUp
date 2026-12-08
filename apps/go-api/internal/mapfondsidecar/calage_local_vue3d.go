package mapfondsidecar

import (
	"path/filepath"
	"strings"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// CalageDeFond est le calage qu'un fichier dérivé du fond recopie : les cinq nombres du calage du fond publié
// qui placent une image dans le repère monde (les données du relief, l'image « Vue 3D »). La comparaison à `==`
// est exacte : une copie qui diffère d'un pixel décale l'image, elle est périmée.
type CalageDeFond struct {
	MetersPerPixel float64 `json:"metersPerPixel"`
	OriginX        float64 `json:"originX"`
	OriginY        float64 `json:"originY"`
	WidthPx        int     `json:"widthPx"`
	HeightPx       int     `json:"heightPx"`
}

// CalageDe extrait d'un calage du décodeur les cinq nombres de [CalageDeFond].
func CalageDe(c replay.MapBackgroundCalibration) CalageDeFond {
	return CalageDeFond{MetersPerPixel: c.MetersPerPixel, OriginX: c.OriginX, OriginY: c.OriginY,
		WidthPx: c.WidthPx, HeightPx: c.HeightPx}
}

// EstCelui dit si ce calage est celui du fond `fond` : même origine, même échelle, mêmes dimensions.
func (c CalageDeFond) EstCelui(fond replay.MapBackgroundCalibration) bool {
	return c == CalageDe(fond)
}

// VersionSchemaCalageLocalVue3D est la seule version du fichier [CalageLocalVue3D] que le serveur lit : une
// autre version est une image qu'il ne sait pas contrôler, tenue pour absente.
const VersionSchemaCalageLocalVue3D = 1

// SuffixeCalageLocalVue3D est le suffixe du fichier qui porte la copie du calage, à côté de l'image « Vue 3D »
// du poste (`<cle>.calage.json`). Ce fichier vit dans le dossier local des images « Vue 3D », jamais dans
// celui des fonds publiés : tout `.json` de ce dernier est pris pour un sidecar par l'index des fonds du décodeur.
const SuffixeCalageLocalVue3D = ".calage.json"

// CalageLocalVue3D est le contenu du fichier `<cle>.calage.json` du poste : le nom de l'image rangée à côté
// de lui et le calage auquel elle a été rendue. Écrit par le serveur du bureau quand la page remet une image,
// lu par lui pour la servir et par le versement des images dans le dossier des fonds publiés.
type CalageLocalVue3D struct {
	SchemaVersion int          `json:"schemaVersion"`
	Image         string       `json:"image"`
	Calibration   CalageDeFond `json:"calibration"`
}

// extensionsImageLocaleVue3D : les extensions que peut porter l'image « Vue 3D » du poste (liste blanche).
var extensionsImageLocaleVue3D = []string{extensionPNG, extensionWebP}

// NomImageLocaleVue3DSur dit si `nom`, lu dans un fichier, est le nom d'une image « Vue 3D » du poste pour la
// clé `cle` : `<cle>` suivi d'une extension de la liste blanche, sans séparateur de dossier. Le fichier se
// remplace : le nom n'est jamais cru sur parole.
func NomImageLocaleVue3DSur(cle, nom string) bool {
	if nom == "" || filepath.Base(nom) != nom || strings.ContainsAny(nom, `/\`) {
		return false
	}
	ext := filepath.Ext(nom)
	for _, e := range extensionsImageLocaleVue3D {
		if ext == e {
			return nom == cle+e
		}
	}
	return false
}
