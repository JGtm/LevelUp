/**
 * matchTimeAxis — l'axe du temps et la grille que partagent les graphiques empilés de l'onglet
 * Chronologie (frags cumulés, points marqués ou score, écart de score, supériorité numérique,
 * engagement) : une même abscisse tombe à la même verticale dans les cinq, quel que soit le mode.
 *
 * Deux choses la faussaient, et l'une et l'autre sont fixées ici :
 *  - `containShape: false`. Sur un axe de valeurs, ECharts élargit l'étendue pour contenir les
 *    barres d'une série (même quand `min` et `max` sont posés) : l'axe des points marqués
 *    perdait un quart de sa largeur et ses graduations glissaient vers le centre.
 *  - une marge gauche FIXE, `containLabel` éteint. Avec `containLabel`, la marge se mesure
 *    jusqu'au bord des libellés de l'axe vertical : « +10 » et « 5 » ne tiennent pas la même
 *    largeur, donc le tracé ne commençait pas au même pixel.
 */
import { formatClockMMSS } from '@/lib/formatters'
import { getAxisBase, getGridBase, type EChartsThemeColors } from './_utils'

/** Marges de la grille : `left` loge les libellés de l'axe vertical (« −10 », « 25 »). */
const GRID_SIDES = { left: 56, right: 16, top: 12 } as const

/** Grille commune ; `bottom` laisse la place à la légende posée sous le graphique. */
export function matchTimeGrid(bottom: number) {
  return getGridBase({ ...GRID_SIDES, bottom, containLabel: false })
}

/** Axe des temps : millisecondes depuis le coup d'envoi, de 0 à la fin du match, écrites en M:SS. */
export function matchTimeAxis(tc: EChartsThemeColors, endMs: number) {
  return {
    ...getAxisBase(tc),
    type: 'value' as const,
    min: 0,
    max: endMs,
    containShape: false,
    axisLabel: { color: tc.axisLabel, fontSize: 9, formatter: (v: number) => formatClockMMSS(v) },
    splitLine: { show: false },
  }
}

/**
 * Fin de l'axe commun : la fin du film quand on la connaît (les graphiques tirés du film s'y arrêtent), sans
 * jamais rogner une donnée du graphique qui la dépasse ; sans film, la fin des données.
 */
export function sharedMatchEndMs(ownEndMs: number, filmEndMs: number | undefined): number {
  return Math.max(ownEndMs, filmEndMs ?? 0)
}
