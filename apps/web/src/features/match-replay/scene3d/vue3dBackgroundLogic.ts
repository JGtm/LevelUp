/**
 * vue3dBackgroundLogic — LA RÈGLE QUI DÉCIDE DE PRODUIRE L'IMAGE « VUE 3D » d'une carte, et la demande faite à la scène.
 * Pure : aucun React, aucune requête. Le hook (`useVue3dBackground`) la lit, il n'en refait aucune partie.
 *
 * L'image « Vue 3D » est la carte seule, vue de dessus par la scène 3D, rendue AU CALAGE PUBLIÉ du fond de cette carte
 * (même origine, même pas, mêmes dimensions) pour se poser comme le Rendu dans le rejeu 2D (ADR 0051). Le serveur du
 * bureau la range ; elle est refaite quand son calage n'est plus celui du fond (le serveur la tient alors pour absente :
 * `vue3dImage` disparaît du calage servi).
 *
 * ELLE SE PRODUIT UNE FOIS PAR CARTE ET PAR SESSION, quand TOUT est réuni :
 *  - la capacité du bureau (`can_use_game_install`, lue sur /bootstrap) ;
 *  - la scène a fini de charger sa carte ;
 *  - la page est au repos : ni export, ni enregistrement, ni lecture (un rendu de 0,3 à 0,5 s ne gêne rien au repos) ;
 *  - le fond de la page est posé et n'annonce PAS d'image (`vue3dAvailable` faux : jamais produite, ou périmée : le serveur
 *    ne l'annonce que fraîche) ;
 *  - si le fond porte un relief, ses données sont lues (elles donnent la coupe : les bornes des sols praticables).
 * Un essai, réussi ou non, n'est pas rejoué dans la session : un échec se journalise, il ne boucle pas.
 */
import type { TopDownImageRequest } from '@jgtm/infinite-theater-3d-scene'

import type { ReplayMapBackgroundCalibration } from '@/lib/api/types'

/** La plus grande dimension d'une image que la scène accepte (le plafond commun des cartes graphiques). */
const TOP_IMAGE_MAX_PX = 8192

/** La coupe tirée du relief : les bornes des sols praticables de la carte, `null` quand le relief n'en dit rien. */
export interface FloorBounds {
  min: number | null
  max: number | null
}

/** Le calage tel que l'envoi au serveur le porte : celui que le serveur a servi, rien d'autre (`putMapVue3d`). */
export type TopViewCalibration = Pick<ReplayMapBackgroundCalibration, 'metersPerPixel' | 'originX' | 'originY' | 'widthPx' | 'heightPx'>

/** floorBoundsOf : les bornes des sols de la commande d'étage du relief (`useReplayRelief`) ; `null` quand le relief n'en porte pas. */
export function floorBoundsOf(state: { state: 'none' | 'noMesh' } | { state: 'ready'; min: number; max: number }): FloorBounds | null {
  return state.state === 'ready' ? { min: state.min, max: state.max } : null
}

/** Ce que la règle lit du fond de la page : son calage servi et ce qu'il annonce. */
export interface TopViewBackground {
  calibration: TopViewCalibration
  /** Le calage servi annonce l'image « Vue 3D » (`vue3dImage`). */
  vue3dAvailable: boolean
}

/** Ce que la règle lit. */
export interface TopViewInput {
  /** `can_use_game_install` : la capacité du bureau. */
  capable: boolean
  /** La scène a chargé sa carte (`LoadState` `ready`). */
  sceneReady: boolean
  /** La page est au repos : ni export, ni enregistrement, ni lecture. */
  idle: boolean
  /** Le fond posé par la page ; `null` tant qu'il n'est pas là, ou pour une carte sans fond. */
  background: TopViewBackground | null
  /** Le relief du fond est réglé : lu, en échec ou absent (rien n'est attendu). Faux tant qu'il est en vol. */
  reliefSettled: boolean
  /** Les bornes des sols du relief ; `null` sans relief lisible. */
  floors: FloorBounds | null
  /** Les cartes déjà essayées dans cette session (`topViewKey`). */
  done: ReadonlySet<string>
}

/** Ce qu'il faut rendre et envoyer. */
export interface TopViewJob {
  key: string
  request: TopDownImageRequest
  calibration: TopViewCalibration
}

/**
 * La clé d'une carte pour « une seule fois » : son calage (origine, pas, dimensions). Un fond recuit, qui change l'un d'eux,
 * est une autre image ; deux cartes ne partagent pas un calage.
 */
export function topViewKey(calibration: TopViewCalibration): string {
  return `${calibration.originX}|${calibration.originY}|${calibration.metersPerPixel}|${calibration.widthPx}x${calibration.heightPx}`
}

/**
 * topViewRequestOf : la demande faite à la scène. Le rectangle du monde est EXACTEMENT celui du calage
 * (`xMonde = originX + (px + 0,5) × pas`, `yMonde = originY - (py + 0,5) × pas` : le bord gauche du pixel 0 est
 * `originX`, son bord haut `originY`), la taille de l'image est celle du calage, et la coupe est celle des sols du relief
 * (`floors.min` / `floors.max`) ; sans elle (`zRange: null`), la scène coupe aux hauteurs que le match a parcourues.
 * `null` quand le calage ne se rend pas tel quel (dimensions hors 1 à 8192, nombre non fini).
 */
export function topViewRequestOf(calibration: TopViewCalibration, floors: FloorBounds | null): TopDownImageRequest | null {
  const { metersPerPixel: step, originX, originY, widthPx, heightPx } = calibration
  if (![step, originX, originY].every(Number.isFinite) || !(step > 0)) return null
  for (const px of [widthPx, heightPx]) {
    if (!Number.isInteger(px) || px < 1 || px > TOP_IMAGE_MAX_PX) return null
  }
  const zRange =
    floors && floors.min !== null && floors.max !== null && floors.min <= floors.max ? { min: floors.min, max: floors.max } : null
  return {
    worldBounds: { minX: originX, maxX: originX + widthPx * step, maxY: originY, minY: originY - heightPx * step },
    widthPx,
    heightPx,
    zRange,
    format: 'webp',
  }
}

/** topViewToProduce : ce qu'il faut produire maintenant, ou `null` (rien à faire, ou pas encore le moment). */
export function topViewToProduce(input: TopViewInput): TopViewJob | null {
  const { capable, sceneReady, idle, background, reliefSettled, floors, done } = input
  if (!capable || !sceneReady || !idle || !reliefSettled || !background) return null
  if (background.vue3dAvailable) return null
  const key = topViewKey(background.calibration)
  if (done.has(key)) return null
  const request = topViewRequestOf(background.calibration, floors)
  if (!request) return null
  const { metersPerPixel, originX, originY, widthPx, heightPx } = background.calibration
  return { key, request, calibration: { metersPerPixel, originX, originY, widthPx, heightPx } }
}
