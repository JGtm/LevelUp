/**
 * Option ECharts du graphique « Précision » des Séries temporelles : un point par match, la précision
 * à gauche (bleu), la part des têtes à droite sur l'axe secondaire (rose), les deux sur le même nombre
 * de graduations. Une valeur absente laisse un trou dans la ligne, jamais un zéro.
 *
 * Les valeurs arrivent déjà calculées (touches sur tirs, têtes sur touches aux zones connues) : le module
 * ne décide que de la mise en page.
 */
import type { ChartOption } from './chartOption'

import { resolveToken } from '@/lib/accessibility'
import { intlLocale } from '@/lib/formatters/intlLocale'
import type { Locale } from '@/lib/i18n/locale'

import {
  CHART_BG,
  escapeHtml,
  getAxisBase,
  getEChartsThemeColors,
  getGridBase,
  getLegendBase,
  getTooltipBase,
} from './_utils'

export interface PrecisionSeriesChartPoint {
  /** Date courte de l'axe horizontal (« 14 oct. »). */
  label: string
  /** Précision du match, 0..1 ; `null` : aucune. */
  accuracy: number | null
  /** Part des têtes du match, 0..1 ; `null` : inconnue (le trou reste dans la ligne). */
  headShare: number | null
  /** Lignes de l'infobulle du point, déjà dans la langue. */
  tooltip: string[]
}

export interface PrecisionSeriesChartLabels {
  accuracy: string
  headShare: string
}

export interface PrecisionSeriesOptionConfig {
  /** Axe et courbe de la part des têtes : faux pour Halo 5 et quand aucune part n'est mesurable. */
  headAxis: boolean
  locale: Locale
  labels: PrecisionSeriesChartLabels
}

export interface PrecisionSeriesAxis {
  min: number
  max: number
  interval: number
}

/** Pas des graduations de gauche, en points de pourcentage. */
const LEFT_STEP = 5
/** Marge laissée autour des valeurs extrêmes, en points de pourcentage. */
const MARGIN = 3
const MIN_INTERVALS = 2
/** Une date tous les 8 points environ. */
const LABEL_EVERY = 8
const SYMBOL_SIZE = 4

/** Arrondit à 6 décimales avant `floor` ou `ceil` : `0,29 * 100` ne doit pas valoir 28,999999. */
const toPercent = (ratio: number) => Math.round(ratio * 100 * 1e6) / 1e6

/**
 * Bornes et pas des deux axes (en points de pourcentage). Gauche : graduations de 5 points, la plage
 * des valeurs avec une marge. Droite : de 0 au plus petit multiple entier de pourcentage qui couvre la
 * plus haute valeur, au MÊME nombre de graduations que la gauche, pour que les lignes de grille servent
 * aux deux. `right` est nul sans valeur de tête.
 */
export function precisionSeriesAxes(
  accuracies: readonly number[],
  headShares: readonly number[],
): { left: PrecisionSeriesAxis; right: PrecisionSeriesAxis | null } {
  const acc = accuracies.map(toPercent)
  const lo = acc.length ? Math.min(...acc) : 0
  const hi = acc.length ? Math.max(...acc) : 0
  let min = Math.max(0, Math.floor((lo - MARGIN) / LEFT_STEP) * LEFT_STEP)
  let max = Math.ceil((hi + MARGIN) / LEFT_STEP) * LEFT_STEP
  const intervals = Math.max(MIN_INTERVALS, Math.round((max - min) / LEFT_STEP))
  max = min + intervals * LEFT_STEP
  if (max > 100) {
    max = 100
    min = Math.max(0, 100 - intervals * LEFT_STEP)
  }
  const n = (max - min) / LEFT_STEP
  const left = { min, max, interval: LEFT_STEP }
  if (headShares.length === 0) return { left, right: null }
  const topHead = Math.max(...headShares.map(toPercent))
  const step = Math.max(1, Math.ceil(topHead / n))
  return { left, right: { min: 0, max: step * n, interval: step } }
}

/** Option du graphique, ou `null` sans point à tracer. */
export function buildPrecisionSeriesOption(
  points: readonly PrecisionSeriesChartPoint[],
  config: PrecisionSeriesOptionConfig,
): ChartOption | null {
  if (points.length === 0) return null
  const { headAxis, locale, labels } = config
  const tc = getEChartsThemeColors()
  const axis = getAxisBase(tc)
  const percent = new Intl.NumberFormat(intlLocale(locale), { style: 'percent', maximumFractionDigits: 0 })
  const tick = (v: number) => percent.format(v / 100)

  const accuracies = points.flatMap((p) => (p.accuracy == null ? [] : [p.accuracy]))
  const shares = headAxis ? points.flatMap((p) => (p.headShare == null ? [] : [p.headShare])) : []
  const axes = precisionSeriesAxes(accuracies, shares)
  const withHead = headAxis && axes.right != null

  const colAccuracy = resolveToken('precision-body')
  const colHead = resolveToken('precision-head')
  const line = (name: string, data: Array<number | null>, color: string, yAxisIndex: number) => ({
    type: 'line' as const,
    name,
    data,
    yAxisIndex,
    symbol: 'circle' as const,
    symbolSize: SYMBOL_SIZE,
    connectNulls: false,
    lineStyle: { color, width: 2 },
    itemStyle: { color },
  })
  const percentOf = (v: number | null) => (v == null ? null : toPercent(v))

  return {
    backgroundColor: CHART_BG,
    grid: getGridBase({ top: 16, bottom: 36, ...(withHead ? { right: 24 } : {}) }),
    tooltip: {
      ...getTooltipBase(tc),
      trigger: 'item',
      formatter: (p: { dataIndex: number }) =>
        (points[p.dataIndex]?.tooltip ?? []).map(escapeHtml).join('<br/>'),
    },
    legend: {
      ...getLegendBase(tc),
      bottom: 0,
      data: withHead ? [labels.accuracy, labels.headShare] : [labels.accuracy],
    },
    xAxis: {
      ...axis,
      type: 'category',
      data: points.map((p) => p.label),
      axisLabel: { ...axis.axisLabel, interval: (i: number) => i % LABEL_EVERY === 0, hideOverlap: true },
    },
    yAxis: [
      {
        ...axis,
        type: 'value',
        ...axes.left,
        axisLabel: { ...axis.axisLabel, formatter: tick, color: colAccuracy },
      },
      ...(withHead && axes.right
        ? [
            {
              ...axis,
              type: 'value' as const,
              position: 'right' as const,
              ...axes.right,
              splitLine: { show: false }, // les lignes de grille sont celles de l'axe de gauche
              axisLabel: { ...axis.axisLabel, formatter: tick, color: colHead },
            },
          ]
        : []),
    ],
    series: [
      line(labels.accuracy, points.map((p) => percentOf(p.accuracy)), colAccuracy, 0),
      ...(withHead ? [line(labels.headShare, points.map((p) => percentOf(p.headShare)), colHead, 1)] : []),
    ],
  }
}
