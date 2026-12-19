/**
 * Courbe à repères : bornes de l'axe, repères posés sur les points, lignes de référence, absence de
 * données.
 */
import { afterEach, describe, expect, it, vi } from 'vitest'

import { useAppShellStore } from '@/stores/appShellStore'

vi.mock('@/lib/accessibility', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/accessibility')>()),
  resolveToken: (token: string) => `#${token}`,
}))

import { buildLineMarksOption, lineMarksBounds, type LineMarksPoint } from './lineMarksOption'

const pts: LineMarksPoint[] = [
  { label: 'a', value: 1, tooltip: ['a : 1'] },
  { label: 'b', value: 3, tooltip: ['b : 3'] },
  { label: 'c', value: 2, tooltip: ['c : 2'] },
]

interface Opt {
  yAxis: { min: number; max: number }
  series: Array<{ type: string; data: unknown[]; markLine?: { data: Array<{ yAxis: number; lineStyle: { type: string } }> } }>
  tooltip: { formatter: (p: { seriesType?: string; seriesName?: string; dataIndex: number }) => string }
}

afterEach(() => useAppShellStore.setState({ locale: 'fr' }))

describe('lineMarksBounds', () => {
  it('élargit les valeurs et les références, sans forcer zéro', () => {
    const b = lineMarksBounds([10, 20], [30])
    expect(b.min).toBeLessThan(10)
    expect(b.max).toBeGreaterThan(30)
    expect(b.min).toBeGreaterThan(0)
  })
  it('arrondit les bornes à un pas rond, jamais le maximum brut des données', () => {
    const b = lineMarksBounds([1520.31, 1594.1764112060168], [])
    expect(b.max).toBeGreaterThanOrEqual(1594.1764112060168)
    expect(Number.isInteger(b.max)).toBe(true)
    expect(Number.isInteger(b.min)).toBe(true)
    expect(b.max % 10).toBe(0)
    expect(b.min % 10).toBe(0)
  })
  it('garde une étendue sur une valeur unique', () => {
    const b = lineMarksBounds([5], [])
    expect(b.max).toBeGreaterThan(b.min)
  })
})

describe('buildLineMarksOption', () => {
  it('rend null sans point', () => {
    expect(buildLineMarksOption([])).toBeNull()
  })

  it('pose les repères sur leur point et les références en lignes', () => {
    const o = buildLineMarksOption(pts, {
      marks: [
        { index: 1, token: 'success', tooltip: ['Record'] },
        { index: 9, token: 'success', tooltip: ['hors courbe'] },
      ],
      references: [{ value: 0.5, token: 'info', dashed: true, name: 'départ' }],
    }) as unknown as Opt
    expect(o.series).toHaveLength(2)
    expect(o.series[1].type).toBe('scatter')
    expect(o.series[1].data).toHaveLength(1)
    expect(o.series[0].markLine?.data[0]).toMatchObject({ yAxis: 0.5, lineStyle: { type: 'dashed' } })
    expect(o.tooltip.formatter({ seriesType: 'scatter', dataIndex: 0 })).toBe('Record')
    expect(o.tooltip.formatter({ seriesType: 'line', dataIndex: 2 })).toBe('c : 2')
  })

  it('une forme par repère : le genre se lit sans la couleur', () => {
    const o = buildLineMarksOption(pts, {
      marks: [
        { index: 1, token: 'warning', shape: 'diamond', tooltip: ['A'] },
        { index: 2, token: 'success', shape: 'triangle', tooltip: ['B'] },
        { index: 0, token: 'info', tooltip: ['C'] },
      ],
    }) as unknown as { series: Array<{ data: Array<{ symbol?: string }> }> }
    expect(o.series[1].data.map((d) => d.symbol)).toEqual(['diamond', 'triangle', 'circle'])
  })

  it('échappe le texte des infobulles', () => {
    const o = buildLineMarksOption([{ label: 'a', value: 1, tooltip: ['<b>x</b>'] }]) as unknown as Opt
    expect(o.tooltip.formatter({ seriesType: 'line', dataIndex: 0 })).toBe('&lt;b&gt;x&lt;/b&gt;')
  })

  it("graduations de l'axe vertical dans la langue de l'application", () => {
    const o = buildLineMarksOption([{ label: 'a', value: 1580, tooltip: [] }, { label: 'b', value: 1594.1764112060168, tooltip: [] }]) as unknown as {
      yAxis: { axisLabel: { formatter: (v: number) => string } }
    }
    useAppShellStore.setState({ locale: 'fr' })
    expect(o.yAxis.axisLabel.formatter(1580)).toBe('1\u202f580')
    expect(o.yAxis.axisLabel.formatter(1594.1764112060168)).toBe('1\u202f594,18')
    useAppShellStore.setState({ locale: 'en' })
    expect(o.yAxis.axisLabel.formatter(1580)).toBe('1,580')
  })
})
