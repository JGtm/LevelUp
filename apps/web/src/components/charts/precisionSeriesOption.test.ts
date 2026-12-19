/**
 * C18 — graphique « Précision » des Séries temporelles : deux axes, trous, graduations alignées, légende.
 */
import { describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/accessibility', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/accessibility')>()),
  resolveToken: (token: string) => `#${token}`,
}))

import {
  buildPrecisionSeriesOption,
  precisionSeriesAxes,
  type PrecisionSeriesChartPoint,
} from './precisionSeriesOption'

const LABELS = { accuracy: 'Précision', headShare: 'Part des têtes' }

function pt(accuracy: number | null, headShare: number | null, label = '14 oct.'): PrecisionSeriesChartPoint {
  return { label, accuracy, headShare, tooltip: ['14 oct. · Houseki · 212 tirs', 'Précision 42,9 % (91 touches)'] }
}

interface Opt {
  xAxis: { data: string[]; axisLabel: { interval: (i: number) => boolean } }
  yAxis: Array<{ min: number; max: number; interval: number; position?: string; axisLabel: { formatter: (v: number) => string } }>
  series: Array<{
    name: string
    yAxisIndex: number
    symbolSize: number
    connectNulls: boolean
    data: Array<number | null>
    lineStyle: { color: string }
  }>
  legend: { bottom: number; data: string[] }
  tooltip: { formatter: (p: { dataIndex: number }) => string }
}

const build = (points: PrecisionSeriesChartPoint[], headAxis: boolean) =>
  buildPrecisionSeriesOption(points, { headAxis, locale: 'fr', labels: LABELS }) as unknown as Opt

describe('precisionSeriesAxes', () => {
  it('graduations de 5 points de pourcentage a gauche, axe droit au meme nombre de graduations', () => {
    const a = precisionSeriesAxes([0.38, 0.45, 0.41], [0.12, 0.2])
    expect(a.left).toEqual({ min: 35, max: 50, interval: 5 })
    expect(a.right).toEqual({ min: 0, max: 21, interval: 7 })
    const nLeft = (a.left.max - a.left.min) / a.left.interval
    const nRight = a.right ? (a.right.max - a.right.min) / a.right.interval : -1
    expect(nRight).toBe(nLeft)
  })

  it('au moins deux intervalles, bornes dans 0..100', () => {
    const a = precisionSeriesAxes([0.5], [])
    expect((a.left.max - a.left.min) / 5).toBeGreaterThanOrEqual(2)
    const hi = precisionSeriesAxes([0.99, 1], [])
    expect(hi.left.max).toBeLessThanOrEqual(100)
    expect(hi.left.min).toBeGreaterThanOrEqual(0)
    const lo = precisionSeriesAxes([0, 0.01], [])
    expect(lo.left.min).toBe(0)
  })

  it('sans valeur de tete : pas d axe droit', () => {
    expect(precisionSeriesAxes([0.4, 0.42], []).right).toBeNull()
  })
})

describe('buildPrecisionSeriesOption', () => {
  const points = [pt(0.4, 0.15), pt(0.42, null), pt(0.44, 0.18)]

  it('deux axes, courbe rose sur l axe secondaire de droite', () => {
    const o = build(points, true)
    expect(o.yAxis).toHaveLength(2)
    expect(o.yAxis[1].position).toBe('right')
    expect(o.series.map((s) => [s.name, s.yAxisIndex])).toEqual([
      ['Précision', 0],
      ['Part des têtes', 1],
    ])
  })

  it('points de 4 px, ligne coupee la ou la valeur manque', () => {
    const o = build(points, true)
    for (const s of o.series) {
      expect(s.symbolSize).toBe(4)
      expect(s.connectNulls).toBe(false)
    }
    expect(o.series[1].data).toEqual([15, null, 18])
    expect(o.series[0].data).toEqual([40, 42, 44])
  })

  it('couleurs distinctes, resolues par jeton', () => {
    const o = build(points, true)
    expect(o.series[0].lineStyle.color).toBe('#precision-body')
    expect(o.series[1].lineStyle.color).toBe('#precision-head')
  })

  it('sans axe de tete : un seul axe, une seule courbe, une seule entree de legende', () => {
    const o = build(points, false)
    expect(o.yAxis).toHaveLength(1)
    expect(o.series).toHaveLength(1)
    expect(o.legend.data).toEqual(['Précision'])
  })

  it('legende en bas : Precision et Part des tetes', () => {
    const o = build(points, true)
    expect(o.legend.bottom).toBe(0)
    expect(o.legend.data).toEqual(['Précision', 'Part des têtes'])
  })

  it('une date environ tous les 8 points', () => {
    const many = Array.from({ length: 20 }, (_, i) => pt(0.4, 0.1, `j${i}`))
    const o = build(many, true)
    const shown = many.map((_, i) => i).filter((i) => o.xAxis.axisLabel.interval(i))
    expect(shown).toEqual([0, 8, 16])
  })

  it('infobulle : les lignes du point, echappees', () => {
    const o = build([{ ...pt(0.4, 0.1), tooltip: ['a <b>', 'c'] }], true)
    expect(o.tooltip.formatter({ dataIndex: 0 })).toBe('a &lt;b&gt;<br/>c')
  })

  it('graduations en pourcentage entier', () => {
    const o = build(points, true)
    expect(o.yAxis[0].axisLabel.formatter(40)).toMatch(/^40\s?%$/)
  })

  it('aucun point : pas d option', () => {
    expect(build([], true)).toBeNull()
  })
})
