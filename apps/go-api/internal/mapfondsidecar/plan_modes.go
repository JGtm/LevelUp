package mapfondsidecar

import (
	"path/filepath"
	"strings"
)

// plan_modes.go — LE PLAN PAR MODE DU SIDECAR : ce que les fermants d'une carte (portes, grilles,
// barrieres, bloqueurs de joueur) retirent du plan commun selon le mode joue, et l'image plan de chaque
// famille de mode dont le plan differe du commun.
//
// Le calcul est celui de la brique des cartes (`himap.CalculePlanParMode`) ; ce paquet n'en importe rien
// (le serveur lit le sidecar, il ne lie pas la brique) et reprend ses valeurs de texte : l'egalite des
// constantes est tenue par un test de `cmd/mapfond-build`.
//
// UNE FAMILLE est un radical d'etiquette de fermant (`infection`, `firefight`...) ou `other_modes`, les
// modes qu'aucune etiquette de la carte ne nomme. Le plan commun reste celui du fichier `<cle>.plan.webp` :
// une famille qui n'a pas d'image (`identique`, `refusee`, `sans_apparition`) l'utilise.

// FamilleAutresModes est la famille des modes dont aucune etiquette de fermant de la carte ne porte le
// radical (sur Live Fire : tous les modes sauf l'Infection).
const FamilleAutresModes = "other_modes"

// Statuts d'une famille evaluee.
const (
	// StatutFamilleDifferente : la famille retire au moins une region du plan commun ; elle a son image.
	StatutFamilleDifferente = "differente"
	// StatutFamilleIdentique : ses fermants ne coupent rien ; son plan est le plan commun.
	StatutFamilleIdentique = "identique"
	// StatutFamilleRefusee : son retrait depasse le garde-fou de la carte ; son plan reste le plan commun.
	StatutFamilleRefusee = "refusee"
	// StatutFamilleSansApparition : aucun point d'apparition actif de la famille n'est sur le plan.
	StatutFamilleSansApparition = "sans_apparition"
)

// suffixeImagePlanFamille separe la cle et la famille dans le nom de l'image plan d'une famille
// (`<cle>.plan.<famille>.webp`) : l'image se pose sur le fond avec le meme calage que l'image plan commune.
const suffixeImagePlanFamille = ".plan."

// MapBackgroundPlanModes est le plan par mode d'une carte : une ligne par famille evaluee, ou la raison pour
// laquelle la carte n'a que le plan commun.
type MapBackgroundPlanModes struct {
	// Degradation : vide, ou pourquoi la carte n'a que le plan commun (pas de maillage, pas de variante,
	// aucun fermant etiquete par mode).
	Degradation string `json:"degradation,omitempty"`
	// Families : les familles evaluees, triees par nom.
	Families []MapBackgroundPlanFamily `json:"families,omitempty"`
}

// MapBackgroundPlanFamily est ce qu'une famille de mode retire du plan commun.
type MapBackgroundPlanFamily struct {
	Family string `json:"family"`
	// Status : un des `StatutFamille*`.
	Status string `json:"status"`
	// Image : nom du fichier image plan de la famille, vide quand elle garde le plan commun. Meme cadre et
	// meme calage que l'image du fond.
	Image string `json:"image,omitempty"`
	// AreaM2 et Share : aire retiree (m2) et part du plan commun ; pour une famille refusee, ce qu'elle
	// aurait retire.
	AreaM2 float64 `json:"areaM2,omitempty"`
	Share  float64 `json:"share,omitempty"`
	// Regions : les regions retirees, par aire decroissante.
	Regions []MapBackgroundPlanRegion `json:"regions,omitempty"`
}

// MapBackgroundPlanRegion est un ensemble connexe de faces du plan commun qu'une famille retire.
type MapBackgroundPlanRegion struct {
	AreaM2 float64 `json:"areaM2"`
	// Center : barycentre de la region, metres du repere monde des trajectoires.
	Center [2]float64 `json:"center"`
	// Reasons : les fermants etiquetes qui bordent la zone coupee.
	Reasons []MapBackgroundPlanReason `json:"reasons,omitempty"`
}

// MapBackgroundPlanReason designe un fermant qui coupe une region.
type MapBackgroundPlanReason struct {
	// Object : indice du fermant dans la variante de la carte.
	Object int `json:"object"`
	// Name : nom anglais du type de l'objet dans le jeu ; Kind : sorte de fermant (`door`, `gate`...).
	Name string `json:"name"`
	Kind string `json:"kind"`
	// Tags : ses filtres de mode, `<radical>_include` puis `<radical>_exclude`.
	Tags []string `json:"tags,omitempty"`
	// Position : metres du repere monde.
	Position [3]float64 `json:"position"`
}

// FamilleDuRadical rend la famille qui s'applique a un mode de radical `radical` : le radical lui-meme quand
// la carte porte une famille de ce nom (une etiquette de fermant le nomme), `other_modes` sinon. Vide quand
// la carte n'a aucun plan par mode (nil, ou aucune famille evaluee).
func (p *MapBackgroundPlanModes) FamilleDuRadical(radical string) string {
	if p == nil || len(p.Families) == 0 {
		return ""
	}
	for _, f := range p.Families {
		if f.Family == radical && radical != FamilleAutresModes {
			return radical
		}
	}
	return FamilleAutresModes
}

// ImageDuRadical rend le nom de l'image plan d'un mode de radical `radical`, ou "" quand ce mode garde le plan
// commun (pas de plan par mode, famille identique ou refusee, famille absente).
func (p *MapBackgroundPlanModes) ImageDuRadical(radical string) string {
	famille := p.FamilleDuRadical(radical)
	if famille == "" {
		return ""
	}
	for _, f := range p.Families {
		if f.Family == famille && f.Status == StatutFamilleDifferente {
			return f.Image
		}
	}
	return ""
}

// NomImagePlanFamille rend le nom du fichier image plan d'une famille de mode pour l'extension `ext` (point
// compris : `.png`, `.webp`). Le nom n'a pas l'extension `.json` : l'index des fonds du decodeur le prendrait
// pour un sidecar.
func NomImagePlanFamille(cle, famille, ext string) string {
	return cle + suffixeImagePlanFamille + famille + ext
}

// CleEtFamilleDeImagePlanFamille rend la cle de fond et la famille dont `nomFichier` (sans dossier) est
// l'image plan : `<cle>.plan.<famille>.png` ou `.webp`. L'image plan commune (`<cle>.plan.webp`) et celle du
// relief n'en sont pas. Seul point qui sait lire ce nom : l'outil de conversion en WebP s'en sert pour
// retrouver le sidecar d'une image qu'il convertit.
func CleEtFamilleDeImagePlanFamille(nomFichier string) (cle, famille string, ok bool) {
	ext := strings.ToLower(filepath.Ext(nomFichier))
	if !extensionImageFond(ext) {
		return "", "", false
	}
	cle, famille, ok = strings.Cut(strings.TrimSuffix(nomFichier, filepath.Ext(nomFichier)), suffixeImagePlanFamille)
	if !ok || cle == "" || !FamilleSure(famille) {
		return "", "", false
	}
	return cle, famille, true
}

// FamilleSure dit si un nom de famille peut entrer dans un nom de fichier : minuscules, chiffres et `_`,
// non vide.
func FamilleSure(famille string) bool {
	if famille == "" {
		return false
	}
	for _, r := range famille {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '_' {
			return false
		}
	}
	return true
}
