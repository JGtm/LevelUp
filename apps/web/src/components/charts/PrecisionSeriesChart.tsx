/**
 * PrecisionSeriesChart — le graphique « Précision » des Séries temporelles (un point par match, la
 * précision à gauche, la part des têtes à droite). Rendu nu : la carte et son en-tête sont ceux de la
 * page. L'option se construit dans `precisionSeriesOption.ts`.
 */
import { useMemo } from 'react'

import { useThemeVersion } from '@/lib/echarts/useThemeVersion'
import type { Locale } from '@/lib/i18n/locale'

import { ChartCard, type ChartSeries } from './ChartCard'
import {
  buildPrecisionSeriesOption,
  type PrecisionSeriesChartLabels,
  type PrecisionSeriesChartPoint,
} from './precisionSeriesOption'

export interface PrecisionSeriesChartProps {
  points: readonly PrecisionSeriesChartPoint[]
  headAxis: boolean
  locale: Locale
  labels: PrecisionSeriesChartLabels
  height?: number
}

/** ChartCard détecte le vide par `series.length` : l'option porte les vraies données. */
const SERIES: ChartSeries<number>[] = [{ key: 'precision', datapoints: [1] }]

export function PrecisionSeriesChart({ points, headAxis, locale, labels, height = 280 }: PrecisionSeriesChartProps) {
  const themeVersion = useThemeVersion()
  // eslint-disable-next-line react-hooks/exhaustive-deps -- le thème change les couleurs résolues dans l'option
  const option = useMemo(() => buildPrecisionSeriesOption(points, { headAxis, locale, labels }), [points, headAxis, locale, labels, themeVersion])
  if (!option) return null
  return <ChartCard frameless series={SERIES} buildOption={() => option} height={height} />
}
