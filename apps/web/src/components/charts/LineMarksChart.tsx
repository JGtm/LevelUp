/**
 * LineMarksChart — une courbe à repères et lignes de référence (cap du moment, note sur 12 mois
 * d'Ascension). Rendu nu : la carte, son titre et sa légende sont ceux de la page. L'option se
 * construit dans `lineMarksOption.ts`.
 */
import { useMemo } from 'react'

import { useColorPaletteVersion } from '@/lib/accessibility/useColorPaletteVersion'
import { useThemeVersion } from '@/lib/echarts/useThemeVersion'

import { ChartCard, type ChartSeries } from './ChartCard'
import { buildLineMarksOption, type LineMarksConfig, type LineMarksPoint } from './lineMarksOption'

export interface LineMarksChartProps extends LineMarksConfig {
  points: readonly LineMarksPoint[]
  height?: number
}

/** ChartCard détecte le vide par `series.length` : l'option porte les vraies données. */
const SERIES: ChartSeries<number>[] = [{ key: 'line', datapoints: [1] }]

export function LineMarksChart({ points, height = 220, ...config }: LineMarksChartProps) {
  const themeVersion = useThemeVersion()
  const paletteVersion = useColorPaletteVersion()
  const option = useMemo(
    () => buildLineMarksOption(points, config),
    // eslint-disable-next-line react-hooks/exhaustive-deps -- le thème et la palette changent les couleurs résolues dans l'option
    [points, config.token, config.smooth, config.marks, config.references, config.labelEvery, themeVersion, paletteVersion],
  )
  if (!option) return null
  return <ChartCard frameless series={SERIES} buildOption={() => option} height={height} />
}
