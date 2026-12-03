import { describe, expect, it } from 'vitest'

import type { TimeseriesMatchRow } from '@/lib/api/types'
import { matchAxisLabels } from './matchLabels'

const rows = (n: number): TimeseriesMatchRow[] =>
  Array.from({ length: n }, (_, i) => ({ match_id: `m${i}`, index: i, map_label: 'Behemoth' }) as TimeseriesMatchRow)

describe('matchAxisLabels', () => {
  it('peu de matchs : deux lignes « #N / Carte », à l’horizontale', () => {
    const { categories, axisLabel } = matchAxisLabels(rows(10))
    expect(categories[0]).toBe('#1\nBehemoth')
    expect(axisLabel).toMatchObject({ interval: 0, rotate: 0 })
  })

  it('beaucoup de matchs : une ligne « #N Carte », debout, toutes écrites, sans recouvrement', () => {
    const { categories, axisLabel } = matchAxisLabels(rows(32))
    expect(categories[31]).toBe('#32 Behemoth')
    expect(axisLabel).toMatchObject({ interval: 0, rotate: 90 })
  })

  it('beaucoup trop de matchs pour les écrire tous : intervalle automatique', () => {
    expect(matchAxisLabels(rows(120)).axisLabel).toMatchObject({ interval: 'auto', rotate: 90 })
  })
})
