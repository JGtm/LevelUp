/**
 * Courbe à repères : bornes de l'axe, repères posés sur les points, lignes de référence, absence de
 * données.
 */
import { describe, expect, it, vi } from 'vitest'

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

describe('lineMarksBounds', () => {
  it('élargit les valeurs et les références, sans forcer zéro', () => {
    const b = lineMarksBounds([10, 20], [30])
    expect(b.min).toBeLessThan(10)
    expect(b.max).toBeGreaterThan(30)
    expect(b.min).toBeGreaterThan(0)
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
})
