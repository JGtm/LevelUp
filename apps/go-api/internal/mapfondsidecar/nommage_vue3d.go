package mapfondsidecar

import (
	"path/filepath"
	"strings"
)

// suffixeVue3D sépare la clé de l'extension dans le nom de l'image « Vue 3D » d'un fond
// (`<cle>.vue3d.webp`) : l'image se pose sur le fond avec le même calage et ne s'en distingue que par ce suffixe.
const suffixeVue3D = ".vue3d"

// Les deux extensions d'image du dossier des fonds : la cuisson écrit du PNG, la conversion le remplace par du WebP.
const (
	extensionPNG  = ".png"
	extensionWebP = ".webp"
)

// NomImageVue3D rend le nom du fichier de l'image « Vue 3D » publiée d'une clé de fond : `<cle>.vue3d.webp`.
// Le dépôt ne publie que du WebP.
func NomImageVue3D(cle string) string {
	return cle + suffixeVue3D + extensionWebP
}

// CleDeImageVue3D rend la clé de fond dont `nomFichier` (sans dossier) est une image « Vue 3D », et dit si c'en
// est une : `<cle>.vue3d.webp`, ou `.png` pour une image pas encore convertie. Seul point qui sait lire ce nom :
// l'outil de conversion en WebP s'en sert pour ne pas prendre une image « Vue 3D » pour un fond.
func CleDeImageVue3D(nomFichier string) (cle string, ok bool) {
	ext := strings.ToLower(filepath.Ext(nomFichier))
	if !extensionImageFond(ext) {
		return "", false
	}
	cle, ok = strings.CutSuffix(strings.TrimSuffix(nomFichier, filepath.Ext(nomFichier)), suffixeVue3D)
	return cle, ok && cle != ""
}
