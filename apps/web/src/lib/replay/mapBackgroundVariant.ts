/**
 * mapBackgroundVariant — LES FONDS D'UNE CARTE (rendu, plan, relief, vue 3D) et le choix entre eux.
 *
 * Un fond publié porte son image « rendu » et, quand ils ont été cuits, une image « plan » (vue
 * plan à hauteurs : silhouette du sol teintée par altitude, murs, étages recouverts en pointillé)
 * et un « relief » (hauteurs et drapeaux par pixel, plus ses traits et ses sols : le terrain vu de
 * dessus en gris teinté). Les trois ont les mêmes dimensions et le même calage : changer de fond
 * ne change ni la projection, ni l'orientation, ni le zoom, ni le survol.
 *
 * LA « VUE 3D » est un quatrième fond, du rejeu 2D et du bureau seulement : la carte vue de dessus par la scène 3D,
 * rendue sur le poste à la première ouverture de la carte en 3D et rangée par le serveur au calage du fond. Elle se
 * charge comme le rendu (une image) ; elle n'est offerte que si le calage servi l'annonce (`vue3dImage`), jamais selon le
 * profil de déploiement. Les vues qui ne l'offrent pas (Tactique, « Occupation du terrain ») posent le plan à sa place.
 *
 * Le choix de l'utilisateur est une préférence globale (`replay-background-style`) ; ce module ne
 * fait que la lire comme une variante à demander. La préférence ne vaut que pour un fond qui a
 * l'image demandée : sans relief, ou quand le relief ne se lit pas (`ReliefError`), c'est le plan
 * qui est posé ; sans plan non plus, le rendu. Rien n'est dit à l'utilisateur dans ces replis.
 *
 * LE RELIEF N'EST PAS UNE IMAGE À DÉCODER comme les deux autres : ses pixels sont des hauteurs, que
 * `lib/replay/relief` teinte et coupe. Seuls le rendu et le plan se chargent en `HTMLImageElement`
 * (`MapBackgroundImageVariant`) ; le relief a ses propres fichiers (`reliefDataPath`).
 */

/** Un fond posé : `rendu`, `plan` (vue plan à hauteurs), `relief` (hauteurs teintées) ou `vue3d` (la carte vue de dessus par la scène 3D). */
export type MapBackgroundVariant = 'rendu' | 'plan' | 'relief' | 'vue3d'

/** Les fonds qui se chargent comme une image à décoder : le relief en est exclu. */
export type MapBackgroundImageVariant = Exclude<MapBackgroundVariant, 'relief'>

/** Les variantes, dans l'ordre où les commandes les proposent (Plan, Rendu, Relief, puis Vue 3D quand elle est offerte). */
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

/**
 * resolveBackgroundVariant dit quel fond poser. La Vue 3D quand l'utilisateur la veut ET qu'elle est offerte
 * (`vue3dOffered`, absent = jamais offerte) ; le relief quand il est voulu ET offert (`relief`, absent = jamais offert) ;
 * le plan quand il est voulu, ou quand le fond voulu ne peut pas l'être, ET que le fond porte une image plan
 * (`planImage` du sidecar) ; le rendu sinon. Sans le troisième argument la réponse est toujours une image (plan ou
 * rendu) : c'est la forme des vues qui n'ont pas de relief.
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
  if (style === 'vue3d' && vue3dOffered) return 'vue3d'
  if (style === 'relief' && reliefUsable(relief)) return 'relief'
  return style !== 'rendu' && !!planImage ? 'plan' : 'rendu'
}

/**
 * baseImageVariant dit quelle IMAGE charger pour un fond voulu : le rendu, le plan ou la Vue 3D, tels quels ; pour
 * le relief, l'image plan quand le fond en porte une, sinon le rendu. C'est ce qui est posé tant que
 * le relief se charge, et ce qui le remplace s'il échoue ; l'image plan sert aussi de masque aux zones.
 */
export function baseImageVariant(
  wanted: MapBackgroundVariant,
  planImage: PlanImageOffer,
): MapBackgroundImageVariant {
  if (wanted === 'relief') return planImage ? 'plan' : 'rendu'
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
 * la Vue 3D quand elle est demandée ET chargée, sinon le plan quand il est demandé (ou qu'il remplace la Vue 3D)
 * ET chargé, sinon le rendu (repli ou rendu demandé), sinon rien — la variante vaut alors celle qu'on a demandée.
 */
export function loadedBackground<T>(
  demandee: MapBackgroundImageVariant,
  plan: T | undefined,
  rendu: T | undefined,
  vue3d?: T,
): { image: T | null; variante: MapBackgroundImageVariant } {
  if (demandee === 'vue3d' && vue3d !== undefined) return { image: vue3d, variante: 'vue3d' }
  if ((demandee === 'plan' || demandee === 'vue3d') && plan !== undefined) return { image: plan, variante: 'plan' }
  if (rendu !== undefined) return { image: rendu, variante: 'rendu' }
  return { image: null, variante: demandee }
}
