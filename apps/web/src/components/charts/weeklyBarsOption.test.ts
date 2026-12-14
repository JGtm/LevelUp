/**
 * Barres par semaine : séries empilées, courbe sur l'axe secondaire de droite, infobulle de semaine.
 */
import { describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/accessibility', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/accessibility')>()),
  resolveToken: (token: string) => `#${token}`,
}))

import { buildWeeklyBarsOption } from './weeklyBarsOption'

const base = {
  categories: ['S1', 'S2'],
  tooltips: [['S1 : 3'], ['S2 : 5']],
  bars: [{ key: 'a', name: 'A', token: 'chart-series-1' as const, values: [1, 2] }],
}

interface Opt {
  yAxis: Array<{ position?: string }>
  series: Array<{ type: string; stack?: string; yAxisIndex?: number; name: string }>
  tooltip: { formatter: (p: Array<{ dataIndex: number }>) => string }
}

describe('buildWeeklyBarsOption', () => {
  it('rend null sans semaine ni série', () => {
    expect(buildWeeklyBarsOption({ ...base, categories: [] })).toBeNull()
    expect(buildWeeklyBarsOption({ ...base, bars: [] })).toBeNull()
  })

  it('empile les barres sur demande', () => {
    const o = buildWeeklyBarsOption({ ...base, stacked: true }) as unknown as Opt
    expect(o.series[0].stack).toBe('total')
    expect(o.yAxis).toHaveLength(1)
  })

  it('pose la statistique ajoutée en courbe sur l axe secondaire de droite', () => {
    const o = buildWeeklyBarsOption({
      ...base,
      line: { key: 'xp', name: 'XP', token: 'chart-series-2', values: [10, 20] },
    }) as unknown as Opt
    expect(o.yAxis[1].position).toBe('right')
    expect(o.series[1]).toMatchObject({ type: 'line', yAxisIndex: 1, name: 'XP' })
  })

  it('lit l infobulle de la semaine survolée', () => {
    const o = buildWeeklyBarsOption(base) as unknown as Opt
    expect(o.tooltip.formatter([{ dataIndex: 1 }])).toBe('S2 : 5')
  })
})
