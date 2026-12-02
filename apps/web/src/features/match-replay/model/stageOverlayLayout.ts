/**
 * stageOverlayLayout — LA PLACE DE LA MINI-CARTE ET DU FIL DES ÉLIMINATIONS DANS LA BOÎTE DU PLAN : une seule règle,
 * pure, lue par la toile (côté affiché de la mini-carte) et par le fil (sa place).
 *
 * LA MINI-CARTE (vue 3D) est CARRÉE, comme le radar du jeu, et posée dans le coin bas gauche de la BOÎTE de la scène
 * (`stageBox`), pas du conteneur, à une marge fixe. Son côté est une FRACTION CONSTANTE de la hauteur de la boîte, celle
 * du Standard : même rapport à la vue 3D, même forme et même côté dans les trois cadres (Standard, Cinéma, plein écran).
 * Aucun plafond ne casse ce rapport ; seul un plancher protège les fenêtres très petites.
 *
 * LA BARRE DE LECTURE POSÉE SUR LE BAS DE LA BOÎTE (Cinéma : elle flotte sur le plan, voir `transportBarLogic.barReservePx`)
 * est une `bottomInsetPx` : la mini-carte se pose AU-DESSUS d'elle, à la même marge, sans changer de côté, et le fil
 * compte la mini-carte relevée. Sans barre (Standard, où elle est sous la scène), la valeur est 0 et rien ne change.
 *
 * LE FIL est au bord gauche de la boîte, centré en hauteur, en 2D comme en 3D. En 3D il ne recouvre jamais la
 * mini-carte, même plein : la mini-carte cède d'abord de la taille (jamais sous la place que le fil plein lui
 * laisse), puis, si le centre ne suffit pas, le fil monte d'autant. Sur une boîte haute, aucun des deux ne bouge.
 */
import { COTES_FIL_PLAN } from './cotesFilPlan'

export const COTES_MINIMAP = Object.freeze({
  /** Distance de la mini-carte aux bords gauche et bas de la boîte. */
  margePx: 12,
  /** Son côté, en part de la hauteur de la boîte : 160 px sur la boîte du Standard (471 px), jugée juste à l'écran. */
  partDeLaHauteur: 0.34,
  /** Le plancher de ce côté, px CSS : sous lui une mini-carte ne se lit plus. Il ne joue que sur une boîte de moins de 353 px. */
  minPx: 120,
  /** Vide gardé entre le haut de la mini-carte et le bas du fil plein, et entre le haut du fil plein et le haut de la boîte. */
  ecartFilPx: 8,
})

/**
 * minimapSidePx rend le côté de la mini-carte pour une boîte de `boxHeight` px : 34 % de la hauteur, au moins 120 px,
 * sans prendre la place du fil plein (marge, fil, écart, mini-carte, marge). Sous une boîte d'environ 300 px de haut
 * (largeur offerte très étroite) il passe sous le plancher pour tenir cette garantie ; une boîte trop basse même pour
 * cela donne 0 (pas de mini-carte). `bottomInsetPx` (la barre posée sur le bas) retire sa hauteur à cette place.
 */
export function minimapSidePx(boxHeight: number, bottomInsetPx = 0): number {
  const { margePx, partDeLaHauteur, minPx, ecartFilPx } = COTES_MINIMAP
  const wanted = Math.max(Math.round(boxHeight * partDeLaHauteur), minPx)
  // Un pixel de garde : le décalage du fil s'arrondit au pixel inférieur (`planFeedOffsetPx`) sur une boîte de hauteur impaire.
  const room = Math.floor(boxHeight - 2 * margePx - ecartFilPx - COTES_FIL_PLAN.hauteurMaxPx - bottomInsetPx) - 1
  return Math.max(Math.min(wanted, room), 0)
}

/**
 * minimapBottomPx rend la distance du bas de la mini-carte au bas de la boîte : sa marge fixe, plus la hauteur de la
 * barre de lecture posée sur le bas (`bottomInsetPx`, 0 hors Cinéma). Sa marge reste donc visible au-dessus de la barre.
 */
export function minimapBottomPx(bottomInsetPx = 0): number {
  return COTES_MINIMAP.margePx + bottomInsetPx
}

/**
 * planFeedOffsetPx rend le décalage vertical (négatif = vers le haut) du CENTRE du fil par rapport au milieu de la
 * boîte. 0 tant que le fil plein centré tient au-dessus de ce qui occupe le bas : la mini-carte (3D), sinon la barre de
 * lecture posée sur le bas (`bottomInsetPx`). Sinon le fil plein s'arrête `ecartFilPx` au-dessus de la mini-carte
 * (`minimapSidePx` garantit qu'il reste dans la boîte), ou, sans mini-carte, à la marge au-dessus de la barre. Sans mini-carte
 * ni barre (2D du Standard), jamais de décalage.
 */
export function planFeedOffsetPx(boxHeight: number, minimapSide: number | null, bottomInsetPx = 0): number {
  const { margePx, ecartFilPx } = COTES_MINIMAP
  const filBas = boxHeight / 2 + COTES_FIL_PLAN.hauteurMaxPx / 2
  if (minimapSide === null) {
    if (bottomInsetPx === 0) return 0
    return Math.floor(Math.min(0, boxHeight - margePx - bottomInsetPx - filBas))
  }
  const limite = boxHeight - minimapBottomPx(bottomInsetPx) - minimapSide - ecartFilPx
  return Math.floor(Math.min(0, limite - filBas))
}
