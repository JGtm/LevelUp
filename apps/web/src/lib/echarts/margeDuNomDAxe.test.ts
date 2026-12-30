import { describe, expect, it } from 'vitest'

import { margeDuNomDAxe } from './margeDuNomDAxe'

describe('margeDuNomDAxe', () => {
  it('relève une marge haute qui couperait le nom d’un axe vertical', () => {
    const option = { grid: { top: 16, left: 48 }, yAxis: [{ type: 'value' }, { name: 'Taux de victoire' }] }
    expect(margeDuNomDAxe(option).grid).toEqual({ top: 28, left: 48 })
    expect(margeDuNomDAxe({ grid: { top: 16 }, yAxis: { name: 'MMR', nameGap: 20 } }).grid.top).toBe(33)
  })

  it('laisse l’option telle quelle : marge suffisante, axe sans nom, nom au milieu, axe inversé, option absente', () => {
    for (const option of [
      { grid: { top: 40 }, yAxis: { name: 'MMR' } },
      { grid: { top: 16 }, yAxis: { type: 'value' } },
      { grid: { top: 16 }, yAxis: { name: 'MMR', nameLocation: 'middle' } },
      { grid: { top: 16 }, yAxis: { name: 'MMR', inverse: true } },
      { grid: { top: '10%' }, yAxis: { name: 'MMR' } },
      { yAxis: { name: 'MMR' } },
    ]) {
      expect(margeDuNomDAxe(option)).toBe(option)
    }
    expect(margeDuNomDAxe(undefined)).toBeUndefined()
  })
})
