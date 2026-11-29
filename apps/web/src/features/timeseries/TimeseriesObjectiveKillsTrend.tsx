/**
 * TimeseriesObjectiveKillsTrend — « Éliminations liées à l'objectif, par match à objectif » : une
 * courbe, une valeur par période (jour, semaine ou mois selon la durée du périmètre), tous modes
 * réunis. Le serveur compte les porteurs de drapeau et du crâne, les rapatrieurs, les attaquants et les
 * défenseurs de zone éliminés, et les divise par le nombre de matchs à objectif de la période : la
 * courbe ne suit pas le nombre de matchs joués. Le détail par mode est dans les tuiles de cumul
 * (`TimeseriesObjectiveCard`) ; les aides sur le VIP n'entrent pas ici.
 *
 * Une période sans match à objectif n'a pas de point : la courbe s'interrompt, jamais un zéro. Sans
 * aucune valeur sur le périmètre, la carte garde son titre et dit l'état dans un bloc (pointillé).
 */
import { useMemo } from 'react'

import {
  CHART_BG,
  escapeHtml,
  getAxisBase,
  getEChartsThemeColors,
  getGridBase,
  getLegendBase,
  getTooltipBase,
} from '@/components/charts/_utils'
import type { ChartOption } from '@/components/charts/chartOption'
import { tipNumber } from '@/components/charts/tipNumber'
import { titleWithInfo } from '@/components/ui/title-with-info'
import { resolveToken } from '@/lib/accessibility'
import type { ObjectiveKillsSeries } from '@/lib/api/types'
import { useThemeVersion } from '@/lib/echarts/useThemeVersion'
import { formatMessage } from '@/lib/i18n/format'
import { timeseriesManifest, type TimeseriesManifestKey } from '@/lib/i18n/generated/timeseries'
import type { Locale } from '@/lib/i18n/locale'

import { ChartFromOption } from './ChartFromOption'
import { hasObjectiveKillsValue, objectiveKillsPoints, type ObjectiveKillsPoint } from './timeseriesObjectiveKills.logic'

export interface ObjectiveKillsTrendText {
  title: string
  help: string
  series: string
  matches: string
  kills: string
  weekOf: string
  empty: string
}

/** Les textes de la carte, dans la langue de l'interface (manifeste `timeseries`). */
// eslint-disable-next-line react-refresh/only-export-components
export function objectiveKillsText(locale: Locale): ObjectiveKillsTrendText {
  const t = (key: TimeseriesManifestKey) => formatMessage(timeseriesManifest, key, locale)
  return {
    title: t('timeseries.objective_kills.title'),
    help: t('timeseries.objective_kills.help'),
    series: t('timeseries.objective_kills.series'),
    matches: t('timeseries.objective_kills.matches'),
    kills: t('timeseries.objective_kills.kills'),
    weekOf: t('timeseries.objective_kills.week_of'),
    empty: t('timeseries.objective_kills.empty'),
  }
}

/** L'option du graphe, ou `null` quand aucune période n'a de valeur (état vide dans la carte). */
// eslint-disable-next-line react-refresh/only-export-components
export function buildObjectiveKillsOption(
  points: readonly ObjectiveKillsPoint[],
  text: ObjectiveKillsTrendText,
): ChartOption | null {
  if (!hasObjectiveKillsValue(points)) return null
  const tc = getEChartsThemeColors()
  const axis = getAxisBase(tc)
  const color = resolveToken('chart-series-1')
  // Étiquettes d'axe éclaircies quand la période compte beaucoup de points (un an en jours, par exemple).
  const interval = points.length > 14 ? Math.floor(points.length / 10) : 0
  return {
    backgroundColor: CHART_BG,
    grid: getGridBase({ top: 24, bottom: 40 }),
    tooltip: {
      ...getTooltipBase(tc),
      trigger: 'axis',
      formatter: (params: Array<{ dataIndex?: number }>) => {
        const p = points[params?.[0]?.dataIndex ?? -1]
        if (!p) return ''
        const value = p.perMatch == null ? '—' : tipNumber(p.perMatch, 2)
        return (
          `<strong>${escapeHtml(p.header)}</strong><br/>` +
          `${escapeHtml(text.series)}: <b>${value}</b><br/>` +
          `${escapeHtml(text.matches)}: ${p.measuredMatches}<br/>` +
          `${escapeHtml(text.kills)}: ${p.kills}`
        )
      },
    },
    legend: { ...getLegendBase(tc), bottom: 0 },
    xAxis: {
      ...axis,
      type: 'category',
      data: points.map((p) => p.label),
      axisLabel: { ...(axis.axisLabel as Record<string, unknown>), interval },
    },
    yAxis: { ...axis, type: 'value', min: 0, axisLabel: { ...(axis.axisLabel as Record<string, unknown>), formatter: (v: number) => tipNumber(v, 0) } },
    series: [
      {
        type: 'line',
        name: text.series,
        data: points.map((p) => p.perMatch),
        connectNulls: false, // une période sans match à objectif laisse un trou, pas un zéro
        symbol: 'circle',
        symbolSize: 6,
        lineStyle: { color, width: 2 },
        itemStyle: { color },
      },
    ],
  }
}

interface Props {
  series: ObjectiveKillsSeries | null | undefined
  locale: Locale
  height?: number
}

export function TimeseriesObjectiveKillsTrend({ series, locale, height = 280 }: Props) {
  const themeVersion = useThemeVersion()
  const text = useMemo(() => objectiveKillsText(locale), [locale])
  const points = useMemo(() => objectiveKillsPoints(series, locale, text), [series, locale, text])
  // eslint-disable-next-line react-hooks/exhaustive-deps -- le thème change les couleurs résolues dans l'option
  const option = useMemo(() => buildObjectiveKillsOption(points, text), [points, text, themeVersion])
  return (
    <ChartFromOption
      title={titleWithInfo(text.help)(text.title)}
      option={option}
      height={height}
      emptyMessage={text.empty}
    />
  )
}
