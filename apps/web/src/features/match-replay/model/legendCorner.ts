/**
 * LE COIN DES LÉGENDES POSÉES SUR LE PLAN (carte de chaleur, probabilité de réapparition) : le bas à gauche de la toile, sauf
 * quand ce coin porte déjà le fil des éliminations posé sur le plan ou la barre de lecture du Cinéma.
 */

/** Le coin gauche de la toile où se pose une légende. */
export type LegendCorner = 'bas' | 'haut'

/** Ce qui occupe le coin bas de la toile. */
export interface LegendCornerInput {
  /** Le fil des éliminations est posé sur le plan. */
  planFeedShown: boolean
  /** La barre de lecture est posée sur le plan (Cinéma). */
  barOverlay: boolean
}

/** legendCornerOf décide du coin : en haut dès que le bas est pris. */
export function legendCornerOf({ planFeedShown, barOverlay }: LegendCornerInput): LegendCorner {
  return planFeedShown || barOverlay ? 'haut' : 'bas'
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
