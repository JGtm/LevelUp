import { describe, it, expect } from 'vitest'
import type { AscensionDimensionHistory, AscensionWeaponRange } from '../types'
import {
  buildHistoryRows,
  buildWeaponRangeRows,
  buildWeaponRangeScale,
  historyIsEmpty,
  titleServesFilmMeasures,
} from './history_logic'

const tip = (v: { range: string; value: string; n: number }) => `${v.value}|${v.n}`

const history = (key: string, values: [string, string, number, number][]): AscensionDimensionHistory => ({
  dimension: { key, label: key.toUpperCase() },
  points: values.map(([from, to, value, matches]) => ({ from, to, value, matches })),
})

describe('buildHistoryRows', () => {
  it('place chaque tranche au milieu, sur un axe de temps commun à toutes les dimensions', () => {
    const rows = buildHistoryRows(
      [
        history('a', [['2026-01-01T00:00:00Z', '2026-01-11T00:00:00Z', 40, 25], ['2026-01-11T00:00:00Z', '2026-01-21T00:00:00Z', 60.4, 30]]),
        history('b', [['2026-01-11T00:00:00Z', '2026-01-21T00:00:00Z', 70, 22]]),
      ],
      'en-US',
      tip,
    )
    expect(rows.map((r) => r.key)).toEqual(['a', 'b'])
    expect(rows[0].points.map((p) => p.x)).toEqual([0.25, 0.75])
    expect(rows[1].points[0].x).toBe(0.75)
    expect(rows[0].points[1].tooltip).toBe('60|30')
    expect(rows[0].lastText).toBe('60')
  })

  it('une tranche isolée est au centre ; une dimension sans tranche garde sa rangée vide', () => {
    const rows = buildHistoryRows(
      [history('a', [['2026-01-01T00:00:00Z', '2026-01-11T00:00:00Z', 40, 25]]), history('b', [])],
      'en-US',
      tip,
    )
    expect(rows[0].points[0].x).toBe(0.5)
    expect(rows[1].points).toEqual([])
    expect(rows[1].lastText).toBe('')
    expect(historyIsEmpty(rows)).toBe(false)
  })

  it('historique absent ou vide : aucune rangée ou rangées vides', () => {
    expect(buildHistoryRows(null, 'en-US', tip)).toEqual([])
    expect(historyIsEmpty(buildHistoryRows([history('a', [])], 'en-US', tip))).toBe(true)
  })
})

const range = (key: string, p25: number, median: number, p75: number, over: Partial<AscensionWeaponRange> = {}): AscensionWeaponRange => ({
  weapon: { key, label: key },
  kills: 20,
  p25,
  median,
  p75,
  ...over,
})

const wtip = (v: { label: string; low: string; median: string; high: string }) => `${v.label}:${v.low}-${v.median}-${v.high}`

describe('buildWeaponRangeRows', () => {
  it('convertit les unités du jeu en mètres par la conversion partagée', () => {
    const [row] = buildWeaponRangeRows([range('br75', 5, 10, 20, { weapon: { key: 'br75', label: 'BR75', image: '/w.png' } })], 'en-US', wtip)
    expect(row.low).toBeCloseTo(15.24)
    expect(row.median).toBeCloseTo(30.48)
    expect(row.high).toBeCloseTo(60.96)
    expect(row.medianText).toBe('30m')
    expect(row.tooltip).toBe('BR75:15m-30m-61m')
    expect(row.image).toBe('/w.png')
  })

  it('liste absente : aucune ligne', () => {
    expect(buildWeaponRangeRows(null, 'en-US', wtip)).toEqual([])
  })
})

describe('buildWeaponRangeScale', () => {
  it('prend un multiple du pas qui contient le plus haut quartile, avec au plus cinq intervalles', () => {
    const rows = buildWeaponRangeRows([range('a', 1, 5, 12)], 'en-US', wtip) // p75 = 36,6 m
    const scale = buildWeaponRangeScale(rows, 'en-US')
    expect(scale.max).toBe(40)
    expect(scale.ticks.map((t) => t.value)).toEqual([0, 10, 20, 30, 40])
    const far = buildWeaponRangeScale(buildWeaponRangeRows([range('a', 1, 5, 100)], 'en-US', wtip), 'en-US')
    expect(far.max).toBe(400)
    expect(far.ticks.map((t) => t.value)).toEqual([0, 100, 200, 300, 400])
  })

  it('sans ligne, une échelle minimale', () => {
    expect(buildWeaponRangeScale([], 'en-US').max).toBe(10)
  })
})

describe('titleServesFilmMeasures', () => {
  const m = (source: string) => ({ key: 'k', label: 'k', value: 1, higher_is_better: true, matches: 1, source, unit: 'count' })
  it('vrai dès qu une mesure vient du film', () => {
    expect(titleServesFilmMeasures({ dimensions: [{ key: 'd', label: 'd', measures: [m('api'), m('film')] }] })).toBe(true)
    expect(titleServesFilmMeasures({ dimensions: [{ key: 'd', label: 'd', measures: [m('api')] }] })).toBe(false)
    expect(titleServesFilmMeasures({ dimensions: null })).toBe(false)
  })
})
