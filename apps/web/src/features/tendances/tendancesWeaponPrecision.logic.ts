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
 * pourcentage entier. L'infobulle porte le détail : nombre de tirs (précision) ou de touches
 * (têtes, dont le dénominateur est `hits`, pas les têtes), valeur de la période d'avant
 * pour un horizon comparé, ou la raison d'une case vide.
 *
 * TOUTES LES CASES SONT ÉMISES : le wrapper déduit ses axes de l'ordre d'apparition des points.
 */
import type { ChartSeries } from '@/components/charts/ChartCard'
import type { HeatmapCellPoint } from '@/components/charts/Heatmap2DChart'
import { escapeHtml } from '@/components/charts/_utils'
import type { TrendsWeaponPrecision, TrendsWeaponRow } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

import { getTendancesText } from './i18n'
import { clampZ, formatTrendValue } from './tendances.logic'
import {
  buildGridPoints,
  type CellView,
  GRID_GAP_X,
  type GridCellSlot,
} from './tendancesGridPoints.logic'

export type WeaponMetric = 'accuracy' | 'heads'

/** Matchs avec l'arme qu'il faut pour qu'un mois ait une valeur (règle `minMatchesMonth`, D-16). */
export const MIN_WEAPON_MONTH_MATCHES = 5

/** Armes montrées avant « Autres armes » ; la ligne « Toutes armes » s'y ajoute et ne compte pas. */
export const VISIBLE_WEAPON_ROWS = 8

/** Catégorie de la colonne d'espacement entre les mois et les horizons. */
export const WEAPON_GAP_X = GRID_GAP_X

/** Décimales de l'API pour un ratio : le nombre écrit (entier) et celui de l'infobulle (une décimale). */
export const DECIMALS_INTEGER_PERCENT = 2
const DECIMALS_ONE_PERCENT = 3

type EmptyReason = 'unused' | 'not_enough'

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

function emptyReason(view: CellView, month: boolean): EmptyReason {
  if (month && view.matches > 0 && view.matches < MIN_WEAPON_MONTH_MATCHES) return 'not_enough'
  return 'unused'
}

function emptyLines(reason: EmptyReason, view: CellView, locale: Locale): string[] {
  const t = getTendancesText(locale)
  if (reason === 'not_enough') {
    return [t.weaponsTipNotEnough(view.matches, MIN_WEAPON_MONTH_MATCHES)]
  }
  return [t.weaponsTipUnused]
}

/** La valeur en pourcentage : entier pour la case et les têtes, une décimale pour la précision. */
export function percent(value: number, decimals: number, locale: Locale): string {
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

function point(ctx: GridContext, slot: GridCellSlot, view: CellView): HeatmapCellPoint {
  const { metric, locale } = ctx
  const { label, x, header, horizon } = slot
  const { value } = view
  if (value == null) {
    const detail: WeaponCellDetail = {
      header,
      lines: emptyLines(emptyReason(view, !horizon), view, locale),
    }
    return { x, y: label, value: null, detail }
  }
  const detail: WeaponCellDetail = {
    count: percent(value, DECIMALS_INTEGER_PERCENT, locale),
    header,
    lines: valueLines(metric, { ...view, value }, horizon, locale),
  }
  return { x, y: label, value: view.z == null ? 0 : clampZ(view.z), detail }
}

/** Longueur de la fin d'identifiant qui départage deux armes de même libellé. */
const ID_SUFFIX_LENGTH = 4

/**
 * Les libellés d'ordonnée des lignes : le libellé de l'API, suivi de la fin de l'identifiant quand deux armes
 * le partagent (l'axe des catégories fusionnerait deux lignes de même libellé, et le clic sur une étiquette
 * ne dirait pas laquelle). Un libellé unique reste tel quel.
 */
export function weaponRowLabels(rows: readonly TrendsWeaponRow[]): string[] {
  const count = new Map<string, number>()
  for (const r of rows) count.set(r.label, (count.get(r.label) ?? 0) + 1)
  return rows.map((r) =>
    (count.get(r.label) ?? 0) > 1 && r.weapon_id ? `${r.label} (${r.weapon_id.slice(-ID_SUFFIX_LENGTH)})` : r.label,
  )
}

function gridOf(
  rows: readonly TrendsWeaponRow[],
  labels: readonly string[],
  metric: WeaponMetric,
  months: readonly string[],
  locale: Locale,
): WeaponGrid {
  const ctx: GridContext = { metric, locale }
  const gridRows = rows.map((row, i) => ({ label: labels[i], cells: row[metric] }))
  const datapoints = buildGridPoints(gridRows, months, locale, (slot, view) => point(ctx, slot, view))
  return {
    metric,
    rows: rows.length,
    labels: [...labels],
    boldRows: labels.filter((_, i) => !rows[i].weapon_id),
    series: [{ key: `trends-weapons-${metric}`, datapoints }],
  }
}

/**
 * Indices des lignes montrées : « Toutes armes » et les `VISIBLE_WEAPON_ROWS` premières armes dans l'ordre
 * servi, ou toutes les lignes une fois la liste dépliée.
 */
function shownIndexes(rows: readonly TrendsWeaponRow[], showAll: boolean): number[] {
  let weapons = 0
  const out: number[] = []
  rows.forEach((r, i) => {
    if (r.weapon_id) weapons += 1
    if (!r.weapon_id || showAll || weapons <= VISIBLE_WEAPON_ROWS) out.push(i)
  })
  return out
}

/** Les armes que « Autres armes » déplie : tout ce qui suit les `VISIBLE_WEAPON_ROWS` premières armes servies. */
export function otherWeaponIds(precision: TrendsWeaponPrecision | null | undefined): string[] {
  const rows = precision?.rows ?? []
  const shown = new Set(shownIndexes(rows, false))
  return rows.filter((_, i) => !shown.has(i)).map((r) => r.weapon_id ?? '')
}

/**
 * Le dépliage de « Autres armes » après un passage : chaque fois que l'arme choisie pour « Zones touchées »
 * CHANGE et qu'elle est parmi les armes repliées, la liste se déplie ; sinon l'état courant tient (un repli
 * manuel dure tant que l'arme choisie ne change pas).
 */
export function expandedAfterChoice(
  expanded: boolean,
  previousWeapon: string,
  chosenWeapon: string,
  others: readonly string[],
): boolean {
  return chosenWeapon !== previousWeapon && chosenWeapon !== '' && others.includes(chosenWeapon) ? true : expanded
}

/**
 * Les grilles de la carte : « Précision » toujours (si la réponse porte des lignes), « Têtes »
 * seulement quand au moins une arme servie a des têtes (absente sous Halo 5), montrée ou repliée : la grille
 * n'apparaît donc pas au dépliage. Aucune arme n'est écartée : la
 * tête est la zone tête du film, mesurée pour toute arme. Les libellés se départagent sur toutes les lignes
 * servies, montrées ou non, pour que le clic d'une étiquette retrouve la même arme repliée ou dépliée.
 * `showAll` faux : les `VISIBLE_WEAPON_ROWS` premières armes seulement.
 */
export function buildWeaponGrids(
  precision: TrendsWeaponPrecision | null | undefined,
  months: readonly string[] | null | undefined,
  locale: Locale,
  showAll = true,
): WeaponGrid[] {
  const all = precision?.rows ?? []
  if (all.length === 0) return []
  const cles = months ?? []
  const allLabels = weaponRowLabels(all)
  const idx = shownIndexes(all, showAll)
  const rows = idx.map((i) => all[i])
  const labels = idx.map((i) => allLabels[i])
  const grids = [gridOf(rows, labels, 'accuracy', cles, locale)]
  if (all.some((r) => r.heads != null)) grids.push(gridOf(rows, labels, 'heads', cles, locale))
  return grids
}

/** L'infobulle d'une case : en-tête en gras, puis ses lignes, texte échappé. Vide pour une case d'espacement. */
export function formatWeaponTooltip(point: HeatmapCellPoint): string {
  const d = point.detail as WeaponCellDetail | undefined
  if (!d) return ''
  return [`<b>${escapeHtml(d.header)}</b>`, ...d.lines.map(escapeHtml)].join('<br/>')
}
