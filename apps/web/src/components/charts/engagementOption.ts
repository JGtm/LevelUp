/**
 * engagementOption — l'option ECharts d'EngagementCurve (intra-match et session), séparée du composant.
 */
import type { EChartsCoreOption } from 'echarts/core'

import { resolveToken } from '@/lib/accessibility'
import { formatClockMMSS } from '@/lib/formatters'
import type { Locale } from '@/lib/i18n/locale'

import type { EngagementCurvePoint, EngagementSeriesLabels } from './EngagementCurve'
import { engagementYAxisName } from './engagementAxisName'
import { matchTimeAxis, matchTimeGrid } from './matchTimeAxis'
import { CHART_BG, escapeHtml, getAxisBase, getEChartsThemeColors, getLegendBase, getTooltipBase } from './_utils'
import { tipNumber } from './tipNumber'

export function buildEngagementOption(
  allPoints: EngagementCurvePoint[],
  granularity: 'intra' | 'session',
  // `| undefined` plutot que `?` : un parametre REQUIS (`labels`) ne peut pas suivre un
  // parametre optionnel — alors qu'il peut suivre un parametre a valeur par defaut.
  xFormatter: ((x: number) => string) | undefined,
  // Libelles TOUJOURS fournis par l'appelant (seul appelant : le composant ci-dessus, qui
  // les resout dans la locale du shell). Pas de defaut ici : ce serait un litteral FR.
  view: { hideAttendu: boolean; labels: EngagementSeriesLabels; locale: Locale; timeAxisEndMs?: number },
): EChartsCoreOption {
  const { hideAttendu, labels, locale } = view
  const time = sharedTimeAxis(granularity, view.timeAxisEndMs)
  // Sur l'axe partagé, les échantillons d'après la fin du film ne décrivent aucun jeu : le serveur échantillonne la
  // fenêtre début-fin du match enregistré, qui compte l'avant-match, donc dépasse la fin du jeu de cette durée.
  const points = time ? allPoints.filter((p) => p.x <= time.endMs) : allPoints
  if (points.length === 0) {
    return {} as EChartsCoreOption
  }

  // Auto-zoom Y : couvre toutes les traces avec padding ±1.
  const allY = points.flatMap((p) => [p.paceTeam, p.paceAttendu, p.paceJoueur])
  const yMin = Math.floor(Math.min(...allY) - 1)
  const yMax = Math.ceil(Math.max(...allY) + 1)

  const xData = points.map((p) => (xFormatter ? xFormatter(p.x) : String(p.x)))
  const teamColor = resolveToken('chart-series-1') // gris fonce / atone
  const expectedColor = resolveToken('chart-series-2') // gris medium pointille
  const playerColor = resolveToken('info') // saturated blue

  // Smooth=true en intra (echantillonnage 10s), false en session (matchs discrets).
  const smooth = granularity === 'intra'
  const tc = getEChartsThemeColors()
  const axis = getAxisBase(tc)

  return {
    backgroundColor: CHART_BG,
    grid: time?.grid ?? { left: 50, right: 24, top: 18, bottom: 56 },
    tooltip: {
      ...getTooltipBase(tc),
      trigger: 'axis',
      // Pace = événements/min, rate continu → arrondi au centième pour la
      // lisibilité (demande UX 2026-05-07 — éviter les 0.6234567).
      // Pattern standard du codebase : formatter qui reçoit le tableau de
      // params axis-trigger (cf. BarStackedChart, OutcomeSequenceTape).
      formatter: (params: unknown) => {
        if (!Array.isArray(params) || params.length === 0) return ''
        const items = params as Array<{
          axisValueLabel?: string
          axisValue?: number | string
          seriesName?: string
          marker?: string
          value?: number | null
          dataIndex?: number
        }>
        const instant = items[0]?.axisValue
        const head = escapeHtml(
          time && typeof instant === 'number' ? formatClockMMSS(instant) : (items[0]?.axisValueLabel ?? ''),
        )
        const lines = items.map((p) => {
          const v = typeof p.value === 'number' && Number.isFinite(p.value) ? tipNumber(p.value, 2) : '—'
          return `${p.marker ?? ''} ${escapeHtml(p.seriesName ?? '')}: <b>${v}</b>`
        })
        // Ligne « Lobby » (l'ancre de l'attendu) : non dessinée (D4 : 3 courbes
        // max) mais exposée dans le tooltip. Récupérée par dataIndex sur les
        // points d'origine (paceLobby n'est pas une série ECharts).
        const idx = items[0]?.dataIndex
        const lobby = typeof idx === 'number' ? points[idx]?.paceLobby : undefined
        if (typeof lobby === 'number' && Number.isFinite(lobby)) {
          lines.push(`${escapeHtml(labels.lobby)}: <b>${tipNumber(lobby, 2)}</b>`)
        }
        return [head, ...lines].join('<br/>')
      },
    },
    // Légende en BAS (comme tous les autres graphes) + pastille élargie
    // (itemWidth 30) pour distinguer trait plein (Joueur/Équipe) vs pointillé
    // (Attendu). getLegendBase fournit déjà bottom: 0.
    legend: { ...getLegendBase(tc), itemWidth: 30 },
    xAxis:
      time?.xAxis(tc) ?? {
        ...axis,
        type: 'category',
        data: xData,
        axisLabel: { ...axis.axisLabel, interval: computeXInterval(xData.length) },
      },
    yAxis: {
      ...axis,
      type: 'value',
      min: yMin,
      max: yMax,
      name: engagementYAxisName(yMin, yMax, locale),
      nameLocation: 'middle',
      nameGap: 36,
      nameTextStyle: { color: tc.axisLabel, fontSize: 10 },
    },
    series: [
      // Equipe reelle (joueur INCLUS) — fine effacee
      {
        name: labels.team,
        type: 'line',
        data: curveData(points, time !== null, (p) => p.paceTeam),
        smooth,
        symbol: granularity === 'session' ? 'circle' : 'none',
        symbolSize: 5,
        lineStyle: { color: teamColor, width: 1.5 },
        itemStyle: { color: teamColor },
        z: 1,
      },
      // Joueur attendu — pointille fin (masque au cold-start : coef=1.0 => superposition avec Equipe reelle)
      ...(!hideAttendu
        ? [
            {
              name: labels.expected,
              type: 'line' as const,
              data: curveData(points, time !== null, (p) => p.paceAttendu),
              smooth,
              symbol: granularity === 'session' ? 'circle' : 'none',
              symbolSize: 5,
              lineStyle: { color: expectedColor, width: 1.5, type: 'dashed' as const },
              itemStyle: { color: expectedColor },
              z: 2,
            },
          ]
        : []),
      // Joueur reel — epais sature (hierarchie visuelle marquee §8.6)
      {
        name: labels.player,
        type: 'line',
        data: curveData(points, time !== null, (p) => p.paceJoueur),
        smooth,
        symbol: granularity === 'session' ? 'circle' : 'none',
        symbolSize: granularity === 'session' ? 8 : 0,
        lineStyle: { color: playerColor, width: 4 },
        itemStyle: { color: playerColor },
        z: 5,
      },
    ],
  }
}

/**
 * L'axe du temps partagé de l'onglet Chronologie, ou `null` : seul le mode intra-match à qui l'on a donné la fin du match
 * le prend, et il s'arrête à cette fin, comme les graphiques tirés du film ; l'axe par catégories des autres modes
 * s'arrête au dernier échantillon.
 */
function sharedTimeAxis(granularity: 'intra' | 'session', timeAxisEndMs: number | undefined) {
  if (granularity !== 'intra' || timeAxisEndMs === undefined) return null
  const endMs = timeAxisEndMs
  return {
    endMs,
    grid: matchTimeGrid(56),
    xAxis: (tc: ReturnType<typeof getEChartsThemeColors>) => matchTimeAxis(tc, endMs),
  }
}

/** Les valeurs d'une courbe : des couples `[instant, valeur]` sur l'axe du temps, des valeurs seules sur l'axe par catégories. */
function curveData(points: EngagementCurvePoint[], timed: boolean, pick: (p: EngagementCurvePoint) => number) {
  return timed ? points.map((p) => [p.x, pick(p)]) : points.map(pick)
}

function computeXInterval(n: number): number {
  if (n <= 12) return 0
  if (n <= 30) return 1
  return Math.ceil(n / 15) - 1
}
