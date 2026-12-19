/**
 * tendancesGridPoints.logic : le parcours commun des grilles « mois puis horizons » de Tendances
 * (« Précision par arme », « Zones touchées ») : douze mois, une colonne d'espacement, puis les
 * horizons 365, 90, 30 et 7 j, une ligne par entrée. Seul le contenu d'une case change d'une carte
 * à l'autre : l'appelant le rend par `pointOf`.
 *
 * TOUTES LES CASES SONT ÉMISES : le wrapper `Heatmap2DChart` déduit ses axes de l'ordre
 * d'apparition des points.
 */
import type { HeatmapCellPoint } from '@/components/charts/Heatmap2DChart'
import type {
  TrendsWeaponCells,
  TrendsWeaponHorizonCell,
  TrendsWeaponMonthCell,
} from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

import { getTendancesText } from './i18n'
import { MATRIX_HORIZONS, monthFormat, monthShortLabel } from './tendancesMatrix.logic'

/** Catégorie de la colonne d'espacement entre les mois et les horizons. */
export const GRID_GAP_X = ' '

/** Ce que la grille sait d'une case, mois ou horizon (`prevValue` : la période d'avant d'un horizon). */
export interface CellView {
  value?: number
  z?: number
  matches: number
  shots: number
  hits: number
  prevValue?: number
}

export function monthView(cell: TrendsWeaponMonthCell | undefined): CellView {
  return {
    value: cell?.value,
    z: cell?.z,
    matches: cell?.matches ?? 0,
    shots: cell?.shots ?? 0,
    hits: cell?.hits ?? 0,
  }
}

export function horizonView(cell: TrendsWeaponHorizonCell | undefined): CellView {
  return { ...monthView(cell), prevValue: cell?.prev_value }
}

/** Une ligne de grille : son libellé (l'ordonnée) et ses cases. */
export interface GridRow {
  label: string
  cells: TrendsWeaponCells | undefined
}

/** Ce qui identifie une case : sa ligne, sa colonne, son en-tête d'infobulle, et si c'est un horizon. */
export interface GridCellSlot {
  label: string
  x: string
  header: string
  horizon: boolean
}

export function buildGridPoints(
  rows: readonly GridRow[],
  months: readonly string[],
  locale: Locale,
  pointOf: (slot: GridCellSlot, view: CellView) => HeatmapCellPoint,
): HeatmapCellPoint[] {
  const t = getTendancesText(locale)
  const datapoints: HeatmapCellPoint[] = []
  months.forEach((monthKey, idx) => {
    const x = monthShortLabel(monthKey, locale)
    const period = monthFormat(monthKey, locale, { month: 'short', year: 'numeric' })
    for (const row of rows) {
      const slot = { label: row.label, x, header: `${row.label} · ${period}`, horizon: false }
      datapoints.push(pointOf(slot, monthView(row.cells?.months?.[idx])))
    }
  })
  for (const row of rows) {
    datapoints.push({ x: GRID_GAP_X, y: row.label, value: null, spacer: true })
  }
  for (const days of MATRIX_HORIZONS) {
    for (const row of rows) {
      const cell = row.cells?.horizons?.find((h) => h.days === days)
      const header = `${row.label} · ${t.horizonLong(days)}`
      const slot = { label: row.label, x: t.horizonShort(days), header, horizon: true }
      datapoints.push(pointOf(slot, horizonView(cell)))
    }
  }
  return datapoints
}
