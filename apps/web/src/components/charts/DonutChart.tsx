/**
 * DonutChart — wrapper ECharts pour un donut/pie depuis
 * `ChartSeries<ChartPointDonut>[]` (1 série, plusieurs slices).
 *
 * Consomme :
 *   - 1 série dont les datapoints sont `{ name, value }`.
 *   - Couleurs par slice via `sliceColors` (map name → SemanticToken) ou
 *     fallback sur `seriesColor(idx)`.
 *
 * Cas d'usage Phase 3 :
 *   - SessionComparePage : répartition des outcomes (wins / losses / other)
 *     d'une paire de sessions.
 *
 * Le ChartCard parent gère les états loading/error/empty.
 */
import { useCallback, type ReactNode } from 'react'
import type { EChartsCoreOption } from 'echarts/core'

import { resolveToken, type SemanticToken } from '@/lib/accessibility'

import { ChartCard, type ChartSeries } from './ChartCard'
import { CHART_BG, escapeHtml, getEChartsThemeColors, getLegendBase, getTooltipBase, seriesColor } from './_utils'
import { tipNumber, tipNumberAuto } from './tipNumber'

/** Paramètre d'une tranche tel qu'ECharts le fournit (`percent` : part de la tranche, 0 à 100). */
interface SliceParam {
  name?: string
  value?: number
  percent?: number
}

/** La part d'une tranche à la langue de l'application : « 33 % » (le gabarit `{d}%` d'ECharts sort « 33.33% »). */
const slicePercent = (p: SliceParam) => `${tipNumber(p.percent ?? 0, 0)} %`

export interface ChartPointDonut {
  name: string
  value: number
}

export interface DonutChartProps {
  /** Titre de la carte ; un nœud permet d'y joindre un bouton d'information. */
  title?: ReactNode
  series: ChartSeries<ChartPointDonut>[]
  loading?: boolean
  error?: Error | null
  emptyMessage?: string
  height?: number
  /** Map slice.name → SemanticToken pour coloration sémantique. */
  sliceColors?: Record<string, SemanticToken>
  /** Largeur intérieure du donut (default '50%'). 0% = pie plein. */
  innerRadius?: string
  /** Rayon externe (default '75%'). */
  outerRadius?: string
  /** Si true, affiche les pourcentages dans les labels (default true). */
  showPercent?: boolean
  /**
   * Si false, masque la légende sous le donut (default true). Les étiquettes de
   * tranche (nom + %) restent affichées via les connecteurs.
   */
  showLegend?: boolean
  /** Valeur affichée au centre du donut (gros texte) — ex "62 %". */
  centerValue?: string
  /** Libellé affiché au centre, sous la valeur (petit texte) — ex "Victoires". */
  centerLabel?: string
  /** Légende posée en pied de carte (hors canvas), p. ex. `RoleLegend`. */
  legend?: ReactNode
  /** Écriture de la valeur d'une tranche dans l'infobulle (défaut : le nombre). */
  formatValue?: (value: number) => string
}

export function DonutChart({
  title,
  series,
  loading,
  error,
  emptyMessage,
  height,
  sliceColors,
  innerRadius,
  outerRadius,
  showPercent,
  showLegend,
  centerValue,
  centerLabel,
  legend,
  formatValue,
}: DonutChartProps) {
  const buildOption = useCallback(
    (s: ChartSeries<ChartPointDonut>[]) =>
      buildDonutOption(s, {
        sliceColors,
        innerRadius,
        outerRadius,
        showPercent,
        showLegend,
        centerValue,
        centerLabel,
        formatValue,
      }),
    [
      sliceColors,
      innerRadius,
      outerRadius,
      showPercent,
      showLegend,
      centerValue,
      centerLabel,
      formatValue,
    ],
  )

  return (
    <ChartCard
      title={title}
      series={series}
      loading={loading}
      error={error}
      emptyMessage={emptyMessage}
      height={height}
      buildOption={buildOption}
      legend={legend}
    />
  )
}

interface BuildOpts {
  sliceColors?: Record<string, SemanticToken>
  innerRadius?: string
  outerRadius?: string
  showPercent?: boolean
  showLegend?: boolean
  centerValue?: string
  centerLabel?: string
  formatValue?: (value: number) => string
}

/**
 * Pure builder — exporté pour tester l'option ECharts sans monter le React tree.
 */
// eslint-disable-next-line react-refresh/only-export-components
export function buildDonutOption(
  series: ChartSeries<ChartPointDonut>[],
  opts: BuildOpts = {},
): EChartsCoreOption {
  const {
    sliceColors,
    innerRadius = '50%',
    outerRadius = '75%',
    showPercent = true,
    showLegend = true,
    centerValue,
    centerLabel,
    formatValue,
  } = opts
  if (series.length === 0) {
    return { backgroundColor: CHART_BG }
  }
  const main = series[0]
  const dps = main.datapoints
  if (dps.length === 0) {
    return { backgroundColor: CHART_BG }
  }

  const data = dps.map((p, idx) => {
    const color = sliceColors?.[p.name]
      ? resolveToken(sliceColors[p.name])
      : seriesColor(idx)
    return {
      name: p.name,
      value: p.value,
      itemStyle: { color },
    }
  })

  const legendNames = dps.map((p) => p.name)
  const tc = getEChartsThemeColors()

  // Texte central optionnel : graphic positionné au centre du canvas.
  // `title` ECharts se centre dans le canvas ENTIER (légende incluse) → décalé.
  // `graphic` + légende désactivée = centrage fiable dans le trou du donut.
  const hasCenterText = centerValue != null
  const centerGraphic = hasCenterText
    ? {
        graphic: {
          type: 'group' as const,
          left: 'center' as const,
          top: 'center' as const,
          children: [
            {
              type: 'text' as const,
              top: centerLabel ? -14 : 0,
              style: {
                text: centerValue!,
                fontSize: 22,
                fontWeight: 'bold' as const,
                fill: tc.text,
                textAlign: 'center' as const,
              },
            },
            ...(centerLabel
              ? [
                  {
                    type: 'text' as const,
                    top: 14,
                    style: {
                      text: centerLabel,
                      fontSize: 11,
                      fill: tc.axisLabel,
                      textAlign: 'center' as const,
                    },
                  },
                ]
              : []),
          ],
        },
      }
    : {}

  return {
    backgroundColor: CHART_BG,
    ...centerGraphic,
    tooltip: {
      ...getTooltipBase(tc),
      trigger: 'item',
      // Le compte et la part à la langue de l'application (« 1 234 » et « 33,3 % »), jamais le gabarit brut.
      formatter: (p: SliceParam) =>
        `${escapeHtml(p.name ?? '')} : <b>${formatValue ? escapeHtml(formatValue(p.value ?? 0)) : tipNumberAuto(p.value ?? 0)}</b> (${tipNumber(p.percent ?? 0, 1)} %)`,
    },
    // Légende désactivée quand un texte central est affiché (les labels de tranche
    // suffisent et libèrent le canvas pour le `graphic` centré) ou quand
    // showLegend=false (demande explicite de l'appelant).
    legend: hasCenterText || !showLegend ? { show: false } : { ...getLegendBase(tc), data: legendNames },
    series: [
      {
        type: 'pie',
        radius: [innerRadius, outerRadius],
        avoidLabelOverlap: true,
        label: {
          show: showPercent,
          color: tc.text,
          fontSize: 11,
          formatter: showPercent ? (p: SliceParam) => `${p.name ?? ''}\n${slicePercent(p)}` : '{b}',
        },
        labelLine: { length: 8, length2: 6 },
        data,
      },
    ],
  }
}
