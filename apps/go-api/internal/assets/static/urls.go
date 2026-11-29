package static

import "path"

// URL compose l'URL absolue (relative au domaine) d'un asset statique title-scopé.
//
// Format : /static/{folder(k)}/{titleSlug}/{id}{ext}.
//
// L'id doit être pré-encodé path-safe par le caller (couche 3 / adapter title) —
// ce package ne fait pas d'encodage spécifique au Kind (espaces dans map names,
// id numérique pour médailles, format CSR rank, etc. — toutes ces règles vivent
// dans l'adapter title-spécifique).
//
// Retourne "" si k est invalide, ou si titleSlug ou id sont vides.
// Si ext est vide, aucune extension n'est ajoutée — utile pour les chemins déjà
// extension-included composés en amont.
func URL(k Kind, titleSlug, id, ext string) string {
	if !k.Valid() || titleSlug == "" || id == "" {
		return ""
	}
	return path.Join(MountPoint, Folder(k), titleSlug, id+ext)
}

// mapAssetsAPIRoot est la racine HTTP des routes d'images de carte servies par le serveur (cache
// disque derrière `assets.Gate`), à ne pas confondre avec MountPoint (fichiers statiques embarqués).
const mapAssetsAPIRoot = "/api/v1/assets/maps"

// MapHeroURL compose l'URL de la grande image de présentation d'une carte jouée :
// /api/v1/assets/maps/{titleSlug}/{mapID}/hero?v={versionID}. La version est obligatoire (la route
// la refuse sans elle). Retourne "" si l'un des trois identifiants est vide. Les identifiants sont
// des UUID (URL-safe) : aucun échappement.
func MapHeroURL(titleSlug, mapID, versionID string) string {
	if titleSlug == "" || mapID == "" || versionID == "" {
		return ""
	}
	return mapAssetsAPIRoot + "/" + titleSlug + "/" + mapID + "/hero?v=" + versionID
}

// MapThumbURL compose l'URL de la vignette d'une carte (une par carte, toutes versions confondues) :
// /api/v1/assets/maps/{titleSlug}/{mapID}/thumb. Retourne "" si l'un des deux identifiants est vide.
func MapThumbURL(titleSlug, mapID string) string {
	if titleSlug == "" || mapID == "" {
		return ""
	}
	return mapAssetsAPIRoot + "/" + titleSlug + "/" + mapID + "/thumb"
}
