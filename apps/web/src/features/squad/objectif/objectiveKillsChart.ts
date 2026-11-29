/**
 * objectiveKillsChart — l'option ECharts de « Éliminations liées à l'objectif, par match à objectif » :
 * des barres groupées, une par joueur et par match à objectif, légende hors canvas (pied de carte).
 * Un joueur sans mesure sur un match n'a pas de barre.
 */
import type { ChartOption } from '@/components/charts/chartOption'
import {
  CHART_BG,
  escapeHtml,
  getAxisBase,
  getEChartsThemeColors,
  getGridBase,
  getTooltipBase,
} from '@/components/charts/_utils'
import { tipNumber } from '@/components/charts/tipNumber'
import { resolveToken } from '@/lib/accessibility'
import type { SemanticToken } from '@/lib/accessibility/semantic-tokens'

import type { ObjectiveKillsModel } from './objectiveKills.logic'

/** Le jeton de couleur du joueur de rang `index` : les quatre couleurs de joueur de l'Escouade, en cycle. */
export function killsPlayerToken(index: number): SemanticToken {
  return `squad-player-${(index % 4) + 1}` as SemanticToken
}

export interface ObjectiveKillsChartText {
  /** Étiquette d'axe d'un match : l'heure, ou son rang. */
  matchLabel: (index: number, match: ObjectiveKillsModel['matches'][number]) => string
  playerName: (xuid: string) => string
  barTip: (match: string, player: string, kills: number) => string
  axisName: string
}

export function buildObjectiveKillsOption(model: ObjectiveKillsModel, t: ObjectiveKillsChartText): ChartOption {
  const tc = getEChartsThemeColors()
  const axis = getAxisBase(tc)
  const categories = model.matches.map((m, i) => t.matchLabel(i, m))
  return {
    backgroundColor: CHART_BG,
    animation: false,
    grid: getGridBase({ top: 16, bottom: 28 }),
    tooltip: {
      ...getTooltipBase(tc),
      trigger: 'item',
      formatter: (p: { seriesName?: string; dataIndex?: number; value?: unknown }) => {
        if (typeof p.value !== 'number') return ''
        return escapeHtml(t.barTip(categories[p.dataIndex ?? 0] ?? '', p.seriesName ?? '', p.value)).replace(/\n/g, '<br/>')
      },
    },
    xAxis: { ...axis, type: 'category', data: categories, axisLabel: { ...(axis.axisLabel as Record<string, unknown>), interval: 0 } },
    yAxis: {
      ...axis,
      type: 'value',
      min: 0,
      minInterval: 1,
      name: t.axisName,
      nameTextStyle: { color: tc.axisLabel, fontSize: 10, align: 'left' as const },
      axisLabel: { ...(axis.axisLabel as Record<string, unknown>), formatter: (v: number) => tipNumber(v, 0) },
    },
    legend: { show: false },
    series: model.players.map((p, i) => ({
      type: 'bar' as const,
      name: t.playerName(p.xuid),
      data: p.values,
      barMaxWidth: 22,
      itemStyle: { color: resolveToken(killsPlayerToken(i)) },
    })),
    aria: { enabled: true },
  }
}
