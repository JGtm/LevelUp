/**
 * tendancesWeaponPrecision.logic — le builder PUR de la carte « Précision par arme » : de
 * `weapon_precision` (réponse de l'API) aux séries du wrapper `Heatmap2DChart`, une grille
 * « Précision » puis une grille « Têtes, en part des touches ».
 *
 * MÊME FORME QUE LA MATRICE (`tendancesMatrix.logic`, dont les colonnes, les formats de mois et
 * la marge gauche sont réutilisés) : douze mois, une colonne d'espacement, puis les horizons
 * 365, 90, 30 et 7 j. LIGNES : « Toutes armes » (sans `weapon_id`, en gras) puis les armes.
 *
 * LA COULEUR ET LE NOMBRE NE DISENT PAS LA MÊME CHOSE (comme la matrice) : la couleur est l'écart
 * à la moyenne des mois de la ligne, `z` borné à ± 2,5 ; le nombre écrit est la valeur en
 * pourcentage entier. L'infobulle porte le détail : nombre de tirs (précision) ou de touches des
 * armes à tête (têtes, dont le dénominateur est `hits`, pas les têtes), valeur de la période d'avant
 * pour un horizon comparé, ou la raison d'une case vide.
 *
 * TOUTES LES CASES SONT ÉMISES : le wrapper déduit ses axes de l'ordre d'apparition des points.
 */
import type { ChartSeries } from '@/components/charts/ChartCard'
import type { HeatmapCellPoint } from '@/components/charts/Heatmap2DChart'
import { escapeHtml } from '@/components/charts/_utils'
import type {
  TrendsWeaponCells,
  TrendsWeaponHorizonCell,
  TrendsWeaponMonthCell,
  TrendsWeaponPrecision,
  TrendsWeaponRow,
} from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

import { getTendancesText } from './i18n'
import { clampZ, formatTrendValue } from './tendances.logic'
import { MATRIX_HORIZONS, monthFormat, monthShortLabel } from './tendancesMatrix.logic'

export type WeaponMetric = 'accuracy' | 'heads'

/** Matchs avec l'arme qu'il faut pour qu'un mois ait une valeur (règle `minMatchesMonth`, D-16). */
export const MIN_WEAPON_MONTH_MATCHES = 5

/** Catégorie de la colonne d'espacement entre les mois et les horizons. */
export const WEAPON_GAP_X = ' '

/** Décimales de l'API pour un ratio : le nombre écrit (entier) et celui de l'infobulle (une décimale). */
const DECIMALS_INTEGER_PERCENT = 2
const DECIMALS_ONE_PERCENT = 3

type EmptyReason = 'unused' | 'no_head' | 'not_enough'

/** Ce que l'infobulle d'une case sait d'elle ; `count` est lu par le wrapper pour l'étiquette. */
export interface WeaponCellDetail extends Record<string, unknown> {
  /** Valeur en pourcentage entier, écrite dans la case ; absent pour une case vide. */
  count?: string
  header: string
  lines: string[]
}

export interface WeaponGrid {
  metric: WeaponMetric
  /** Nombre de lignes (hauteur proportionnelle). */
  rows: number
  /** Libellés de lignes, dans l'ordre de l'axe. */
  labels: string[]
  /** Lignes écrites en gras (« Toutes armes »). */
  boldRows: string[]
  series: ChartSeries<HeatmapCellPoint>[]
}

interface CellView {
  value?: number
  z?: number
  matches: number
  shots: number
  hits: number
  prevValue?: number
}

function monthView(cell: TrendsWeaponMonthCell | undefined): CellView {
  return {
    value: cell?.value,
    z: cell?.z,
    matches: cell?.matches ?? 0,
    shots: cell?.shots ?? 0,
    hits: cell?.hits ?? 0,
  }
}

function horizonView(cell: TrendsWeaponHorizonCell | undefined): CellView {
  return { ...monthView(cell), prevValue: cell?.prev_value }
}

function emptyReason(row: TrendsWeaponRow, metric: WeaponMetric, view: CellView, month: boolean): EmptyReason {
  if (metric === 'heads' && row.head_state === 'no_head') return 'no_head'
  if (month && view.matches > 0 && view.matches < MIN_WEAPON_MONTH_MATCHES) return 'not_enough'
  return 'unused'
}

function emptyLines(reason: EmptyReason, view: CellView, locale: Locale): string[] {
  const t = getTendancesText(locale)
  if (reason === 'no_head') return [t.weaponsTipNoHead]
  if (reason === 'not_enough') {
    return [t.weaponsTipNotEnough(view.matches, MIN_WEAPON_MONTH_MATCHES)]
  }
  return [t.weaponsTipUnused]
}

/** La valeur en pourcentage : entier pour la case et les têtes, une décimale pour la précision. */
function percent(value: number, decimals: number, locale: Locale): string {
  return formatTrendValue(value, 'ratio', decimals, locale)
}

function valueLines(
  metric: WeaponMetric,
  view: CellView & { value: number },
  horizon: boolean,
  locale: Locale,
): string[] {
  const t = getTendancesText(locale)
  const decimals = metric === 'accuracy' ? DECIMALS_ONE_PERCENT : DECIMALS_INTEGER_PERCENT
  const lines =
    metric === 'accuracy'
      ? [t.weaponsTipAccuracy(percent(view.value, decimals, locale), view.shots)]
      : [t.weaponsTipHeads(percent(view.value, decimals, locale), Math.round(view.hits))]
  if (horizon && view.prevValue != null) {
    lines.push(t.weaponsTipBefore(percent(view.prevValue, decimals, locale)))
  }
  return lines
}

/** Ce qui est commun à toutes les cases d'une grille : sa mesure et la langue. */
interface GridContext {
  metric: WeaponMetric
  locale: Locale
}

/** Ce qui identifie une case : sa ligne, sa colonne, son en-tête d'infobulle, et si c'est un horizon. */
interface CellSlot {
  row: TrendsWeaponRow
  x: string
  header: string
  horizon: boolean
}

function point(ctx: GridContext, slot: CellSlot, view: CellView): HeatmapCellPoint {
  const { metric, locale } = ctx
  const { row, x, header, horizon } = slot
  const { value } = view
  if (value == null) {
    const detail: WeaponCellDetail = {
      header,
      lines: emptyLines(emptyReason(row, metric, view, !horizon), view, locale),
    }
    return { x, y: row.label, value: null, detail }
  }
  const detail: WeaponCellDetail = {
    count: percent(value, DECIMALS_INTEGER_PERCENT, locale),
    header,
    lines: valueLines(metric, { ...view, value }, horizon, locale),
  }
  return { x, y: row.label, value: view.z == null ? 0 : clampZ(view.z), detail }
}

function gridOf(
  rows: readonly TrendsWeaponRow[],
  metric: WeaponMetric,
  months: readonly string[],
  locale: Locale,
): WeaponGrid {
  const t = getTendancesText(locale)
  const ctx: GridContext = { metric, locale }
  const cellsOf = (row: TrendsWeaponRow): TrendsWeaponCells | undefined => row[metric]
  const datapoints: HeatmapCellPoint[] = []
  months.forEach((monthKey, idx) => {
    const x = monthShortLabel(monthKey, locale)
    const period = monthFormat(monthKey, locale, { month: 'short', year: 'numeric' })
    for (const row of rows) {
      const view = monthView(cellsOf(row)?.months?.[idx])
      const slot = { row, x, header: `${row.label} · ${period}`, horizon: false }
      datapoints.push(point(ctx, slot, view))
    }
  })
  for (const row of rows) {
    datapoints.push({ x: WEAPON_GAP_X, y: row.label, value: null, spacer: true })
  }
  for (const days of MATRIX_HORIZONS) {
    for (const row of rows) {
      const cell = cellsOf(row)?.horizons?.find((h) => h.days === days)
      const header = `${row.label} · ${t.horizonLong(days)}`
      const slot = { row, x: t.horizonShort(days), header, horizon: true }
      datapoints.push(point(ctx, slot, horizonView(cell)))
    }
  }
  return {
    metric,
    rows: rows.length,
    labels: rows.map((r) => r.label),
    boldRows: rows.filter((r) => !r.weapon_id).map((r) => r.label),
    series: [{ key: `trends-weapons-${metric}`, datapoints }],
  }
}

/**
 * Les grilles de la carte : « Précision » toujours (si la réponse porte des lignes), « Têtes »
 * seulement quand au moins une ligne a des têtes (absente sous Halo 5).
 */
export function buildWeaponGrids(
  precision: TrendsWeaponPrecision | null | undefined,
  months: readonly string[] | null | undefined,
  locale: Locale,
): WeaponGrid[] {
  const rows = precision?.rows ?? []
  if (rows.length === 0) return []
  const cles = months ?? []
  const grids = [gridOf(rows, 'accuracy', cles, locale)]
  if (rows.some((r) => r.heads != null)) grids.push(gridOf(rows, 'heads', cles, locale))
  return grids
}

/** L'infobulle d'une case : en-tête en gras, puis ses lignes, texte échappé. Vide pour une case d'espacement. */
export function formatWeaponTooltip(point: HeatmapCellPoint): string {
  const d = point.detail as WeaponCellDetail | undefined
  if (!d) return ''
  return [`<b>${escapeHtml(d.header)}</b>`, ...d.lines.map(escapeHtml)].join('<br/>')
}
