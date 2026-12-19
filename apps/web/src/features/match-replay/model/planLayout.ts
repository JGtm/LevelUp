import type { ReplayFrame } from './replayFrame'
import { barPlacement } from './transportBarLogic'

/**
 * LA MISE EN PAGE DU PLAN dans le bloc de la toile (`ReplayCanvasBlock`) : sa largeur de dessin et le coin de ses légendes.
 *
 * LA MARGE. La colonne que mesure `useReplayViewport` contient la zone du plan ET ce qui l'entoure : la toile se dessine à la
 * largeur de la zone (`canvasWidthOf`), jamais à celle de la colonne, qu'elle dépasserait et passerait sous la colonne des équipes.
 */
export const CANVAS_MARGIN_PX = 12

/** Le liseré du cadre arrondi du Cinéma (`border` : un pixel de chaque côté) ; le Standard n'a pas de cadre propre. */
export const OVERLAY_FRAME_BORDER_PX = 1

/** La largeur de la toile pour une colonne mesurée et le cadre de la page ; 0 = pas encore mesurée. */
export function canvasWidthOf(columnWidth: number, frame: ReplayFrame): number {
  const border = barPlacement(frame) === 'overlay' ? OVERLAY_FRAME_BORDER_PX : 0
  return Math.max(columnWidth - 2 * (CANVAS_MARGIN_PX + border), 0)
}

/**
 * LE COIN DES LÉGENDES POSÉES SUR LE PLAN (carte de chaleur, probabilité de réapparition) : le bas à gauche de la toile, sauf
 * quand ce coin porte la barre de lecture du Cinéma. Le fil des éliminations posé sur le plan n'y compte pas : il est centré
 * en hauteur au bord gauche de la boîte du plan, hors des deux coins.
 */
export type LegendCorner = 'bas' | 'haut'

/** legendCornerOf décide du coin : en haut quand la barre de lecture est posée sur le bas du plan (Cinéma), en bas sinon. */
export function legendCornerOf(frame: ReplayFrame): LegendCorner {
  return barPlacement(frame) === 'overlay' ? 'haut' : 'bas'
}

/**
 * La place que la légende de la carte de chaleur (un bloc de 43 px à 8 px du bord) prend dans le coin : la légende de la probabilité
 * de réapparition, dessinée dans le même coin, s'écarte d'autant du bord quand la chaleur est affichée, au lieu de se poser dessus.
 */
export const HEAT_LEGEND_BAND_PX = 45

/** L'écart supplémentaire au bord de la légende de la probabilité de réapparition, selon que la légende de la chaleur est affichée. */
export function forecastLegendOffsetPx(heatLegendShown: boolean): number {
  return heatLegendShown ? HEAT_LEGEND_BAND_PX : 0
}
