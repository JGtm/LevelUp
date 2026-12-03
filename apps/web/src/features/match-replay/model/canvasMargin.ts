import type { BarPlacement } from './transportBarLogic'

/**
 * LA MARGE DU PLAN — l'espace laissé de chaque côté de la toile dans le bloc (`ReplayCanvasBlock`). La colonne
 * que mesure `useReplayViewport` contient la zone du plan ET ce qui l'entoure : la toile se dessine à la largeur
 * de la zone (`canvasWidthOf`), jamais à celle de la colonne, qu'elle dépasserait et passerait sous la colonne
 * des équipes.
 */
export const CANVAS_MARGIN_PX = 12

/** Le liseré du cadre arrondi du Cinéma (`border` : un pixel de chaque côté) ; le Standard n'a pas de cadre propre. */
export const OVERLAY_FRAME_BORDER_PX = 1

/** La largeur de la toile pour une colonne mesurée et la place de la barre ; 0 = pas encore mesurée. */
export function canvasWidthOf(columnWidth: number, placement: BarPlacement): number {
  const frame = placement === 'overlay' ? OVERLAY_FRAME_BORDER_PX : 0
  return Math.max(columnWidth - 2 * (CANVAS_MARGIN_PX + frame), 0)
}
