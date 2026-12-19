/**
 * Étiquettes d'un axe catégoriel court (une poignée de catégories à noms de plusieurs mots, comme « Dégâts
 * infligés/min ») : toutes s'écrivent, jamais masquées par l'intervalle automatique d'ECharts.
 *
 * Carte large : horizontales, un nom de plusieurs mots sur plusieurs lignes. Carte étroite (`tilted`) : penchées,
 * sur une ligne, pour ne pas se recouvrir.
 */

/** Pente des étiquettes d'une carte étroite, en degrés. */
const TILT_DEGREES = 30

/** Options d'`axisLabel` : intervalle 0 (toutes les étiquettes) et pente. */
export function categoryAxisLabelOptions(tilted: boolean): { interval: 0; rotate: number } {
  return { interval: 0, rotate: tilted ? TILT_DEGREES : 0 }
}

/** Noms des catégories : un mot par ligne, sauf quand les étiquettes sont penchées (une seule ligne). */
export function categoryLabels(labels: readonly string[], tilted: boolean): string[] {
  return tilted ? [...labels] : labels.map((label) => label.trim().replace(/\s+/g, '\n'))
}
