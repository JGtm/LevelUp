import { describe, expect, it } from 'vitest'

import { axesDansLaLangue } from './axesDansLaLangue'

type Lu = { axisLabel?: { formatter?: (v: number) => string; fontSize?: number } }
const texte = (axis: unknown, v: number) => (axis as Lu).axisLabel?.formatter?.(v).replace(/\s/g, ' ')

describe('axesDansLaLangue', () => {
  it('un axe de valeurs sans formatter écrit ses nombres dans la langue', () => {
    const option = { yAxis: [{ type: 'value', axisLabel: { fontSize: 10 } }, { type: 'value' }], xAxis: { type: 'value' } }
    const fr = axesDansLaLangue(option, 'fr')
    expect(texte(fr.yAxis[0], 14000)).toBe('14 000')
    expect(texte(fr.yAxis[1], 0.5)).toBe('0,5')
    expect(texte(fr.xAxis, 2000)).toBe('2 000')
    expect((fr.yAxis[0] as Lu).axisLabel?.fontSize).toBe(10)
    expect(texte(axesDansLaLangue(option, 'en').yAxis[0], 14000)).toBe('14,000')
  })

  it('un formatter fourni, un axe de catégories et une option absente restent tels quels', () => {
    const formatter = (v: number) => `${v} %`
    const option = { xAxis: { type: 'category', data: ['#1'] }, yAxis: { type: 'value', axisLabel: { formatter } } }
    const out = axesDansLaLangue(option, 'fr')
    expect(out.xAxis).toBe(option.xAxis)
    expect(out.yAxis).toBe(option.yAxis)
    expect(axesDansLaLangue(undefined, 'fr')).toBeUndefined()
  })
})
