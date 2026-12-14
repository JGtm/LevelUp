/**
 * Option ECharts d'une courbe à repères : une ligne sur un axe de catégories, des repères posés sur
 * certains points (événements, jalons) et des lignes de référence horizontales (niveau de départ,
 * cible). Sert au cap du moment d'Ascension (série lissée, départ, cible) et à la note sur 12 mois
 * (courbe et événements).
 *
 * Le module ne décide que de la mise en page : libellés d'axe, textes d'infobulle et valeurs arrivent
 * déjà calculés et mis en forme dans la langue.
 */
import type { ChartOption } from './chartOption'

import { resolveToken, type SemanticToken } from '@/lib/accessibility'

import { CHART_BG, escapeHtml, getAxisBase, getEChartsThemeColors, getGridBase, getTooltipBase } from './_utils'
import { tipNumberAuto } from './tipNumber'

export interface LineMarksPoint {
  /** Étiquette de l'axe horizontal (date courte, rang). */
  label: string
  value: number
  /** Lignes de l'infobulle du point, déjà dans la langue. */
  tooltip: string[]
}

export type LineMarksShape = 'circle' | 'diamond' | 'triangle' | 'rect'

export interface LineMarksMark {
  /** Rang du point de la courbe qui porte le repère. */
  index: number
  token: SemanticToken
  /** Forme du repère ; rond par défaut. Distingue deux genres de repères sans passer par la couleur. */
  shape?: LineMarksShape
  /** Lignes de l'infobulle du repère, déjà dans la langue. */
  tooltip: string[]
}

export interface LineMarksReference {
  value: number
  token: SemanticToken
  dashed?: boolean
  /** Nom lu dans l'infobulle de la ligne. */
  name: string
}

export interface LineMarksConfig {
  token?: SemanticToken
  smooth?: boolean
  marks?: readonly LineMarksMark[]
  references?: readonly LineMarksReference[]
  /** Une étiquette d'axe tous les `labelEvery` points ; absent, le moteur choisit. */
  labelEvery?: number
}

const LINE_WIDTH = 2
const SYMBOL_SIZE = 4
const MARK_SIZE = 10
/** Part de l'étendue laissée au-dessus et au-dessous des valeurs extrêmes. */
const PADDING_RATIO = 0.1

/** Pas de l'arrondi des bornes : un huitième de l'étendue, assez fin pour ne pas rejoindre zéro. */
const TARGET_TICKS = 8

/** Pas « rond » (1, 2, 5 fois une puissance de dix) au moins égal à `raw`. */
function niceStep(raw: number): number {
  const power = 10 ** Math.floor(Math.log10(raw))
  const f = raw / power
  const factor = f <= 1 ? 1 : f <= 2 ? 2 : f <= 5 ? 5 : 10
  return factor * power
}

/** Arrondit au bruit flottant près (0.30000000000000004 -> 0.3) sans changer la valeur voulue. */
function clean(v: number): number {
  return Number(v.toFixed(10))
}

/**
 * Bornes de l'axe vertical : les valeurs et les références, avec une marge, arrondies vers l'extérieur
 * à un pas rond (jamais le maximum brut des données, qui s'afficherait en graduation) ; jamais forcées à zéro.
 */
export function lineMarksBounds(values: readonly number[], references: readonly number[]): { min: number; max: number } {
  const all = [...values, ...references]
  const lo = Math.min(...all)
  const hi = Math.max(...all)
  const pad = (hi - lo) * PADDING_RATIO || Math.abs(hi) * PADDING_RATIO || 1
  const min = lo - pad
  const max = hi + pad
  const step = niceStep((max - min) / TARGET_TICKS)
  return { min: clean(Math.floor(min / step) * step), max: clean(Math.ceil(max / step) * step) }
}

/** Axe vertical : bornes rondes, graduations écrites dans la langue de l'application. */
function valueAxis(axis: ReturnType<typeof getAxisBase>, bounds: { min: number; max: number }) {
  return {
    ...axis,
    type: 'value' as const,
    min: bounds.min,
    max: bounds.max,
    scale: true,
    axisLabel: { ...axis.axisLabel, formatter: (v: number) => tipNumberAuto(v) },
  }
}

/** Option du graphique, ou `null` sans point à tracer. */
export function buildLineMarksOption(points: readonly LineMarksPoint[], config: LineMarksConfig = {}): ChartOption | null {
  if (points.length === 0) return null
  const { token = 'chart-series-1', smooth = false, marks = [], references = [], labelEvery } = config
  const tc = getEChartsThemeColors()
  const axis = getAxisBase(tc)
  const color = resolveToken(token)
  const bounds = lineMarksBounds(
    points.map((p) => p.value),
    references.map((r) => r.value),
  )
  const valid = marks.filter((m) => m.index >= 0 && m.index < points.length)
  return {
    backgroundColor: CHART_BG,
    grid: getGridBase({ top: 16, bottom: 28 }),
    tooltip: {
      ...getTooltipBase(tc),
      trigger: 'item',
      formatter: (p: { seriesType?: string; seriesName?: string; dataIndex: number }) => {
        if (p.seriesType === 'scatter') return (valid[p.dataIndex]?.tooltip ?? []).map(escapeHtml).join('<br/>')
        if (p.seriesName === 'ref') return ''
        return (points[p.dataIndex]?.tooltip ?? []).map(escapeHtml).join('<br/>')
      },
    },
    xAxis: {
      ...axis,
      type: 'category',
      data: points.map((p) => p.label),
      axisLabel: {
        ...axis.axisLabel,
        hideOverlap: true,
        ...(labelEvery ? { interval: (i: number) => i % labelEvery === 0 } : {}),
      },
    },
    yAxis: valueAxis(axis, bounds),
    series: [
      {
        type: 'line' as const,
        name: 'line',
        data: points.map((p) => p.value),
        smooth,
        symbol: 'circle' as const,
        symbolSize: SYMBOL_SIZE,
        showSymbol: points.length <= 40,
        lineStyle: { color, width: LINE_WIDTH },
        itemStyle: { color },
        markLine:
          references.length === 0
            ? undefined
            : {
                silent: true,
                symbol: 'none' as const,
                label: { show: false },
                data: references.map((r) => ({
                  yAxis: r.value,
                  name: r.name,
                  lineStyle: { color: resolveToken(r.token), type: r.dashed ? ('dashed' as const) : ('solid' as const), width: 1.5 },
                })),
              },
      },
      ...(valid.length === 0
        ? []
        : [
            {
              type: 'scatter' as const,
              name: 'marks',
              symbolSize: MARK_SIZE,
              z: 3,
              data: valid.map((m) => ({
                value: [points[m.index].label, points[m.index].value],
                symbol: m.shape ?? 'circle',
                itemStyle: { color: resolveToken(m.token) },
              })),
            },
          ]),
    ],
  }
}
