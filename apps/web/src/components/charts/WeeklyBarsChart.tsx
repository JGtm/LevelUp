/**
 * WeeklyBarsChart — barres par semaine, empilées ou non, avec une courbe facultative sur l'axe
 * secondaire de droite (prestige par source, défis du jeu et XP d'Ascension). Rendu nu : la carte, son
 * titre et sa légende sont ceux de la page. L'option se construit dans `weeklyBarsOption.ts`.
 */
import { useMemo } from 'react'

import { useColorPaletteVersion } from '@/lib/accessibility/useColorPaletteVersion'
import { useThemeVersion } from '@/lib/echarts/useThemeVersion'

import { ChartCard, type ChartSeries } from './ChartCard'
import { buildWeeklyBarsOption, type WeeklyBarsConfig } from './weeklyBarsOption'

export interface WeeklyBarsChartProps extends WeeklyBarsConfig {
  height?: number
}

/** ChartCard détecte le vide par `series.length` : l'option porte les vraies données. */
const SERIES: ChartSeries<number>[] = [{ key: 'weekly', datapoints: [1] }]

export function WeeklyBarsChart({ height = 190, ...config }: WeeklyBarsChartProps) {
  const themeVersion = useThemeVersion()
  const paletteVersion = useColorPaletteVersion()
  const option = useMemo(
    () => buildWeeklyBarsOption(config),
    // eslint-disable-next-line react-hooks/exhaustive-deps -- le thème et la palette changent les couleurs résolues dans l'option
    [config.categories, config.tooltips, config.bars, config.stacked, config.line, themeVersion, paletteVersion],
  )
  if (!option) return null
  return <ChartCard frameless series={SERIES} buildOption={() => option} height={height} />
}
