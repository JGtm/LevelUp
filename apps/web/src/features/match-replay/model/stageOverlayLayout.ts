/**
 * stageOverlayLayout — LA PLACE DE LA MINI-CARTE ET DU FIL DES ÉLIMINATIONS DANS LA BOÎTE DU PLAN : une seule règle,
 * pure, lue par la toile (taille de dessin, style de la mini-carte) et par le fil (sa place).
 *
 * LA MINI-CARTE (vue 3D) est CARRÉE, comme le radar du jeu, et posée dans le coin bas gauche de la BOÎTE de la scène
 * (`stageBox`), pas du conteneur, à une marge fixe. Son côté suit la hauteur de la boîte : même forme et même place
 * dans les trois cadres (Standard, Cinéma, plein écran).
 *
 * LE FIL est au bord gauche de la boîte, centré en hauteur, en 2D comme en 3D. En 3D il ne recouvre jamais la
 * mini-carte, même plein : la mini-carte cède d'abord de la taille (jamais sous la place que le fil plein lui
 * laisse), puis, si le centre ne suffit pas, le fil monte d'autant. Sur une boîte haute, aucun des deux ne bouge.
 */
import { COTES_FIL_PLAN } from './cotesFilPlan'

export const COTES_MINIMAP = Object.freeze({
  /** Distance de la mini-carte aux bords gauche et bas de la boîte. */
  margePx: 12,
  /** Son côté, en part de la hauteur de la boîte. */
  partDeLaHauteur: 0.3,
  /** Les bornes de ce côté, px CSS. */
  minPx: 160,
  maxPx: 300,
  /** Vide gardé entre le haut de la mini-carte et le bas du fil plein, et entre le haut du fil plein et le haut de la boîte. */
  ecartFilPx: 8,
})

/**
 * minimapSidePx rend le côté de la mini-carte pour une boîte de `boxHeight` px : 30 % de la hauteur, entre 160 et
 * 300 px, sans prendre la place du fil plein (marge, fil, écart, mini-carte, marge). Sous une boîte d'environ
 * 300 px de haut (largeur offerte très étroite) il passe sous 160 px pour tenir cette garantie ; une boîte
 * trop basse même pour cela donne 0 (pas de mini-carte).
 */
export function minimapSidePx(boxHeight: number): number {
  const { margePx, partDeLaHauteur, minPx, maxPx, ecartFilPx } = COTES_MINIMAP
  const wanted = Math.min(Math.max(Math.round(boxHeight * partDeLaHauteur), minPx), maxPx)
  // Un pixel de garde : le décalage du fil s'arrondit au pixel inférieur (`planFeedOffsetPx`) sur une boîte de hauteur impaire.
  const room = Math.floor(boxHeight - 2 * margePx - ecartFilPx - COTES_FIL_PLAN.hauteurMaxPx) - 1
  return Math.max(Math.min(wanted, room), 0)
}

/**
 * planFeedOffsetPx rend le décalage vertical (négatif = vers le haut) du CENTRE du fil par rapport au milieu de la
 * boîte. 0 sans mini-carte (2D) et tant que le fil plein centré tient au-dessus d'elle ; sinon le fil plein
 * s'arrête `ecartFilPx` au-dessus de la mini-carte, et `minimapSidePx` garantit qu'il reste dans la boîte.
 */
export function planFeedOffsetPx(boxHeight: number, minimapSide: number | null): number {
  if (minimapSide === null) return 0
  const { margePx, ecartFilPx } = COTES_MINIMAP
  const filBas = boxHeight / 2 + COTES_FIL_PLAN.hauteurMaxPx / 2
  const limite = boxHeight - margePx - minimapSide - ecartFilPx
  return Math.floor(Math.min(0, limite - filBas))
}
