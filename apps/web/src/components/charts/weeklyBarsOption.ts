/**
 * Option ECharts de barres par semaine : une ou plusieurs séries de barres (empilées ou non) et, au
 * besoin, une courbe sur l'axe secondaire de droite. Sert aux points de prestige gagnés par semaine et
 * par source, et aux défis du jeu terminés par semaine avec l'XP en courbe.
 *
 * Le module ne décide que de la mise en page : libellés d'axe, noms de séries et textes d'infobulle
 * arrivent déjà dans la langue.
 */
import type { ChartOption } from './chartOption'

import { resolveToken, type SemanticToken } from '@/lib/accessibility'

import { CHART_BG, escapeHtml, getAxisBase, getEChartsThemeColors, getGridBase, getTooltipBase } from './_utils'

export interface WeeklySeries {
  key: string
  name: string
  token: SemanticToken
  values: readonly number[]
}

export interface WeeklyBarsConfig {
  /** Étiquette de chaque semaine, déjà dans la langue. */
  categories: readonly string[]
  /** Lignes de l'infobulle de chaque semaine, déjà dans la langue. */
  tooltips: readonly (readonly string[])[]
  bars: readonly WeeklySeries[]
  stacked?: boolean
  /** Courbe sur l'axe secondaire de droite (une statistique ajoutée aux barres). */
  line?: WeeklySeries
}

const BAR_MAX_WIDTH = 28
const LINE_WIDTH = 2
const SYMBOL_SIZE = 5

/** Option du graphique, ou `null` sans semaine ni série. */
export function buildWeeklyBarsOption(config: WeeklyBarsConfig): ChartOption | null {
  const { categories, tooltips, bars, stacked = false, line } = config
  if (categories.length === 0 || bars.length === 0) return null
  const tc = getEChartsThemeColors()
  const axis = getAxisBase(tc)
  const withLine = line != null
  return {
    backgroundColor: CHART_BG,
    grid: getGridBase({ top: 16, bottom: 28, ...(withLine ? { right: 24 } : {}) }),
    tooltip: {
      ...getTooltipBase(tc),
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
      formatter: (params: Array<{ dataIndex: number }> | { dataIndex: number }) => {
        const first = Array.isArray(params) ? params[0] : params
        return (tooltips[first?.dataIndex ?? -1] ?? []).map(escapeHtml).join('<br/>')
      },
    },
    xAxis: { ...axis, type: 'category', data: [...categories], axisLabel: { ...axis.axisLabel, hideOverlap: true } },
    yAxis: [
      // Des comptes (points, défis) : jamais de graduation décimale.
      { ...axis, type: 'value', min: 0, minInterval: 1 },
      ...(withLine ? [{ ...axis, type: 'value' as const, min: 0, position: 'right' as const, splitLine: { show: false } }] : []),
    ],
    series: [
      ...bars.map((s) => ({
        type: 'bar' as const,
        name: s.name,
        data: [...s.values],
        barMaxWidth: BAR_MAX_WIDTH,
        ...(stacked ? { stack: 'total' } : {}),
        itemStyle: { color: resolveToken(s.token) },
      })),
      ...(line
        ? [
            {
              type: 'line' as const,
              name: line.name,
              yAxisIndex: 1,
              data: [...line.values],
              symbol: 'circle' as const,
              symbolSize: SYMBOL_SIZE,
              lineStyle: { color: resolveToken(line.token), width: LINE_WIDTH },
              itemStyle: { color: resolveToken(line.token) },
            },
          ]
        : []),
    ],
  }
}
