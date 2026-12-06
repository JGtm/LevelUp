import { describe, expect, it } from 'vitest'

import { clamp } from './clamp'
import { lastIndexAtOrBefore, lowerBound, upperBound } from './indexSearch'

const items = [{ t: 1 }, { t: 3 }, { t: 3 }, { t: 7 }]
const t = (i: { t: number }) => i.t

describe('indexSearch', () => {
  it.each([
    [0, 0, 0, -1],
    [1, 0, 1, 0],
    [2, 1, 1, 0],
    [3, 1, 3, 2],
    [7, 3, 4, 3],
    [8, 4, 4, 3],
  ])('x = %i : lowerBound %i, upperBound %i, dernier <= x %i', (x, low, up, last) => {
    expect(lowerBound(items, t, x)).toBe(low)
    expect(upperBound(items, t, x)).toBe(up)
    expect(lastIndexAtOrBefore(items, t, x)).toBe(last)
  })

  it('liste vide', () => {
    expect(upperBound([], t, 5)).toBe(0)
    expect(lowerBound([], t, 5)).toBe(0)
    expect(lastIndexAtOrBefore([], t, 5)).toBe(-1)
  })
})

describe('clamp', () => {
  it('borne des deux côtés et laisse passer le dedans', () => {
    expect(clamp(-1, 0, 10)).toBe(0)
    expect(clamp(11, 0, 10)).toBe(10)
    expect(clamp(5, 0, 10)).toBe(5)
  })
  it('intervalle inversé : chaque bord reste celui de son côté', () => {
    expect(clamp(0, 5, 2)).toBe(5)
    expect(clamp(9, 5, 2)).toBe(2)
  })
})
