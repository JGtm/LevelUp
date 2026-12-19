/**
 * matchLabels (timeseries) — wrappers spécifiques aux charts par-match de la
 * page timeseries. Le helper pur `truncateMap` vit désormais dans
 * `@/lib/charts/matchLabels` (consommé aussi par squad + engagement).
 *
 * Format aligné sur SquadPerformanceCharts (page Contributions Squad) :
 *   `#N\nMap` (2 lignes), `Map` tronquée à 9 caractères avec coupure
 *   intelligente sur ' ' ou '-'.
 */
import type { TimeseriesMatchRow } from '@/lib/api/types'
import { truncateMap } from '@/lib/charts/matchLabels'

export { truncateMap }

/** Construit les étiquettes X au format `#N\nMap` (ou `#N` si pas de carte). */
export function buildMatchCategories(rows: TimeseriesMatchRow[]): string[] {
  return rows.map((r, i) => {
    const map = r.map_label
    return map ? `#${i + 1}\n${truncateMap(map)}` : `#${i + 1}`
  })
}

/** Au-delà de ce nombre de matchs, deux lignes horizontales ne tiennent plus côte à côte. */
const HORIZONTAL_MAX_MATCHES = 12
/** Au-delà, même debout les étiquettes se recouvrent : ECharts n'en écrit qu'une part. */
const ALL_LABELS_MAX_MATCHES = 60

/**
 * Étiquettes de l'axe des matchs : toutes écrites sans se recouvrir. Peu de matchs : `#N\nCarte` à l'horizontale.
 * Beaucoup : `#N Carte` sur une ligne, debout ; au-delà de ce que la largeur permet, intervalle automatique.
 */
export function matchAxisLabels(rows: TimeseriesMatchRow[]): {
  categories: string[]
  axisLabel: { interval: 0 | 'auto'; rotate: number; fontSize: number }
} {
  if (rows.length <= HORIZONTAL_MAX_MATCHES) {
    return { categories: buildMatchCategories(rows), axisLabel: { interval: 0, rotate: 0, fontSize: 9 } }
  }
  const categories = rows.map((r, i) => (r.map_label ? `#${i + 1} ${truncateMap(r.map_label)}` : `#${i + 1}`))
  return { categories, axisLabel: { interval: rows.length <= ALL_LABELS_MAX_MATCHES ? 0 : 'auto', rotate: 90, fontSize: 9 } }
}
