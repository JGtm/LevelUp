/**
 * mapBackgroundVariant — LES FONDS D'UNE CARTE (rendu, plan, relief, satellite) et le choix entre eux.
 *
 * Un fond publié porte son image « rendu » et, quand ils ont été cuits, une image « plan » (vue
 * plan à hauteurs : silhouette du sol teintée par altitude, murs, étages recouverts en pointillé)
 * et un « relief » (hauteurs et drapeaux par pixel, plus ses traits et ses sols : le terrain vu de
 * dessus). Les trois ont les mêmes dimensions et le même calage : changer de fond
 * ne change ni la projection, ni l'orientation, ni le zoom, ni le survol.
 *
 * LE SATELLITE (variante `vue3d`) est un quatrième fond des trois vues 2D : la carte vue de dessus par la scène 3D,
 * rendue au calage du fond. Il se charge comme le rendu (une image) ; il n'est offert que si le calage servi l'annonce
 * (`vue3dImage`), jamais selon le profil de déploiement : le serveur l'annonce quand une image publiée avec le fond est
 * fraîche, ou, au bureau, quand l'image produite sur le poste l'est.
 *
 * LE SATELLITE ET LE RENDU OCCUPENT UNE SEULE PLACE dans le choix des fonds, celle du rendu : une carte qui offre le
 * satellite propose Plan, Satellite, Relief ; sinon Plan, Rendu, Relief ; jamais les deux. Une préférence enregistrée
 * « rendu » ou « vue3d » vaut cette place : elle pose le satellite quand il est offert, le rendu sinon. Une image
 * satellite qui ne se charge pas retombe sur le rendu. Cette règle vit ici et dans `viewBackgroundOptions`
 * (`reliefViewLogic`) ; les vues ne la refont pas.
 *
 * Le choix de l'utilisateur est une préférence globale (`replay-background-style`) ; ce module ne
 * fait que la lire comme une variante à demander. La préférence ne vaut que pour un fond qui a
 * l'image demandée : sans relief, ou quand le relief ne se lit pas (`ReliefError`), c'est le plan
 * qui est posé ; sans plan non plus, la place du rendu. Rien n'est dit à l'utilisateur dans ces replis.
 *
 * LE RELIEF N'EST PAS UNE IMAGE À DÉCODER comme les autres : ses pixels sont des hauteurs, que
 * `lib/replay/relief` teinte et coupe. Seuls le rendu, le plan et le satellite se chargent en `HTMLImageElement`
 * (`MapBackgroundImageVariant`) ; le relief a ses propres fichiers (`reliefDataPath`).
 */

/** Un fond posé : `rendu`, `plan` (vue plan à hauteurs), `relief` (hauteurs teintées) ou `vue3d` (le satellite : la carte vue de dessus par la scène 3D). */
export type MapBackgroundVariant = 'rendu' | 'plan' | 'relief' | 'vue3d'

/** Les fonds qui se chargent comme une image à décoder : le relief en est exclu. */
export type MapBackgroundImageVariant = Exclude<MapBackgroundVariant, 'relief'>

/** Les variantes que sait nommer une préférence, dans l'ordre des commandes (Plan, Rendu ou Satellite à sa place, Relief). */
export const MAP_BACKGROUND_VARIANTS: readonly MapBackgroundVariant[] = ['plan', 'rendu', 'relief', 'vue3d']

/** Le plan est le défaut (décision du 2026-11-16, maquettes des réapparitions) ; une carte sans image plan sert le rendu. */
export const DEFAULT_MAP_BACKGROUND_VARIANT: MapBackgroundVariant = 'plan'

/** La valeur de `variante=` que l'API accepte pour chacune des images autres que le rendu. */
const VARIANT_QUERY: Record<Exclude<MapBackgroundVariant, 'rendu'>, string> = {
  plan: 'variante=plan',
  relief: 'variante=relief',
  vue3d: 'variante=vue3d',
}

/** Le suffixe de l'adresse du fichier de données du relief, sœur de l'adresse de l'image. */
const RELIEF_DATA_SUFFIX = '/background.relief.json'

/**
 * normalizeBackgroundStyle lit une valeur persistée de façon tolérante : tout ce qui n'est pas une
 * variante connue (absent, écrit par une autre version) vaut le défaut (le plan).
 */
export function normalizeBackgroundStyle(raw: unknown): MapBackgroundVariant {
  return raw === 'rendu' || raw === 'plan' || raw === 'relief' || raw === 'vue3d' ? raw : DEFAULT_MAP_BACKGROUND_VARIANT
}

/**
 * Ce que le fond offre en fait de relief : le sidecar en porte-t-il un (`reliefImage` et `reliefData`),
 * et sa lecture a-t-elle échoué (`ReliefError`) ? Un relief qui a échoué n'est plus offert : le plan le remplace.
 */
export interface ReliefOffer {
  available: boolean
  failed: boolean
}

/** Un relief est utilisable quand le sidecar le porte et qu'il ne s'est pas révélé illisible. */
export function reliefUsable(relief: ReliefOffer): boolean {
  return relief.available && !relief.failed
}

/** L'image plan d'un fond : le nom de fichier du sidecar (`planImage`), ou un booléen quand l'appelant sait déjà si elle existe. */
export type PlanImageOffer = string | boolean | null | undefined

/** Le Satellite est-il offert ? Le calage servi l'annonce par le nom de son image (`vue3dImage`), jamais le profil de déploiement. */
export function hasVue3d(background: { vue3dImage?: string } | null | undefined): boolean {
  return !!background?.vue3dImage
}

/**
 * resolveImageVariant dit quelle IMAGE poser pour un fond voulu, sans relief : le plan quand il est voulu (ou quand le relief
 * l'est) et que le fond porte une image plan ; sinon la place du rendu, tenue par le satellite quand il est offert
 * (`vue3dOffered`), par le rendu sinon. Une préférence « rendu » ou « vue3d » vaut cette place. C'est la forme des vues
 * qui n'ont pas de relief à décider (Tactique, « Occupation du terrain »).
 */
export function resolveImageVariant(
  style: MapBackgroundVariant,
  planImage: PlanImageOffer,
  vue3dOffered = false,
): MapBackgroundImageVariant {
  const place: MapBackgroundImageVariant = vue3dOffered ? 'vue3d' : 'rendu'
  if (style === 'rendu' || style === 'vue3d') return place
  return planImage ? 'plan' : place
}

/**
 * resolveBackgroundVariant dit quel fond poser : le relief quand il est voulu ET offert (`relief`, absent = jamais offert) ;
 * sinon l'image de [resolveImageVariant] (plan, satellite ou rendu). Sans le troisième argument la réponse est toujours
 * une image : c'est la forme des vues qui n'ont pas de relief.
 */
export function resolveBackgroundVariant(
  style: MapBackgroundVariant,
  planImage: PlanImageOffer,
): MapBackgroundImageVariant
export function resolveBackgroundVariant(
  style: MapBackgroundVariant,
  planImage: PlanImageOffer,
  relief: ReliefOffer,
  vue3dOffered?: boolean,
): MapBackgroundVariant
export function resolveBackgroundVariant(
  style: MapBackgroundVariant,
  planImage: PlanImageOffer,
  relief: ReliefOffer = { available: false, failed: false },
  vue3dOffered = false,
): MapBackgroundVariant {
  if (style === 'relief' && reliefUsable(relief)) return 'relief'
  return resolveImageVariant(style, planImage, vue3dOffered)
}

/**
 * baseImageVariant dit quelle IMAGE charger pour un fond voulu : le rendu, le plan ou le satellite, tels quels ; pour
 * le relief, l'image plan quand le fond en porte une, sinon la place du rendu (le satellite quand il est offert,
 * `vue3dOffered`). C'est ce qui est posé tant que le relief se charge, et ce qui le remplace s'il échoue ; l'image plan
 * sert aussi de masque aux zones.
 */
export function baseImageVariant(
  wanted: MapBackgroundVariant,
  planImage: PlanImageOffer,
  vue3dOffered = false,
): MapBackgroundImageVariant {
  if (wanted === 'relief') return planImage ? 'plan' : vue3dOffered ? 'vue3d' : 'rendu'
  return wanted
}

/**
 * backgroundImagePath ajoute la variante à l'adresse de l'image (le rendu garde l'adresse nue). Pour
 * `relief`, l'adresse est celle de l'image des hauteurs, pas celle d'un fond à poser tel quel.
 */
export function backgroundImagePath(path: string, variante: MapBackgroundVariant): string {
  return variante === 'rendu' ? path : `${path}?${VARIANT_QUERY[variante]}`
}

/** reliefDataPath donne l'adresse des données du relief (JSON en clair) à partir de celle de l'image du fond. */
export function reliefDataPath(imagePath: string): string {
  return imagePath.replace(/\/background\.png$/, RELIEF_DATA_SUFFIX)
}

/**
 * loadedBackground choisit ce qui est posé parmi les images chargées et dit quelle variante c'est :
 * le satellite quand il est demandé ET chargé, sinon le rendu qui le remplace (jamais le plan : le satellite et le rendu
 * tiennent la même place) ; le plan quand il est demandé ET chargé, sinon le rendu ; le rendu demandé ; sinon rien — la
 * variante vaut alors celle qu'on a demandée.
 */
export function loadedBackground<T>(
  demandee: MapBackgroundImageVariant,
  plan: T | undefined,
  rendu: T | undefined,
  vue3d?: T,
): { image: T | null; variante: MapBackgroundImageVariant } {
  if (demandee === 'vue3d' && vue3d !== undefined) return { image: vue3d, variante: 'vue3d' }
  if (demandee === 'plan' && plan !== undefined) return { image: plan, variante: 'plan' }
  if (rendu !== undefined) return { image: rendu, variante: 'rendu' }
  return { image: null, variante: demandee }
}
