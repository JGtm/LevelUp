/** Somme de lignes : les règles du total du serveur appliquées aux lignes données. */
import { describe, expect, it } from 'vitest'

import type { PrecisionLine } from '@/lib/api/types'

import { zonedLine } from './precisionZones.testutil'
import { sumPrecisionLines } from './precisionSum.logic'

describe('sumPrecisionLines', () => {
  it('additionne tirs et touches ; la précision est touches / tirs', () => {
    const sum = sumPrecisionLines([zonedLine('a', 'A', 200, 100, 20), zonedLine('b', 'B', 100, 20, 2)], 'Précision')
    expect(sum).toMatchObject({ label: 'Précision', shots: 300, hits: 120 })
    expect(sum.accuracy).toBeCloseTo(0.4)
    expect(sum.approximate).toBeUndefined()
  })

  it('est approximative dès qu’une ligne l’est', () => {
    const sum = sumPrecisionLines([zonedLine('a', 'A', 10, 5, 1), { ...zonedLine('b', 'B', 10, 5, 1), approximate: true }], 'x')
    expect(sum.approximate).toBe(true)
  })

  it('additionne les zones une à une, « sans zone » comprise, et en tire les têtes', () => {
    const a = zonedLine('a', 'A', 200, 100, 20)
    const b = zonedLine('b', 'B', 100, 50, 10)
    const sum = sumPrecisionLines([a, b], 'x')
    expect(sum.zones.state).toBe('known')
    expect(sum.zones.hits).toBe(150)
    expect(sum.zones.head).toBe(30)
    expect(sum.zones.none).toBe((a.zones.none ?? 0) + (b.zones.none ?? 0))
    expect(sum.zones.left_arm).toBe((a.zones.left_arm ?? 0) + (b.zones.left_arm ?? 0))
    expect(sum.head).toEqual({ state: 'known', head_hits: 30, share: 30 / 150 })
  })

  it('ne somme les zones que des lignes aux zones connues', () => {
    const unknown: PrecisionLine = { ...zonedLine('u', 'U', 100, 50, 0), zones: { state: 'unknown' }, head: { state: 'unknown' } }
    const sum = sumPrecisionLines([zonedLine('a', 'A', 200, 100, 20), unknown], 'x')
    expect(sum).toMatchObject({ shots: 300, hits: 150 })
    expect(sum.zones.hits).toBe(100)
    expect(sum.head.share).toBeCloseTo(0.2)
  })

  it('aucune ligne aux zones connues : zones et têtes inconnues, jamais 0', () => {
    const unknown: PrecisionLine = { ...zonedLine('u', 'U', 100, 50, 0), zones: { state: 'unknown' }, head: { state: 'unknown' } }
    const sum = sumPrecisionLines([unknown], 'x')
    expect(sum.zones).toEqual({ state: 'unknown' })
    expect(sum.head).toEqual({ state: 'unknown' })
  })

  it('titre sans zones : tout reste indisponible', () => {
    const off: PrecisionLine = { ...zonedLine('a', 'A', 100, 50, 0), zones: { state: 'unavailable' }, head: { state: 'unavailable' } }
    const sum = sumPrecisionLines([off, off], 'x')
    expect(sum.zones.state).toBe('unavailable')
    expect(sum.head.state).toBe('unavailable')
  })

  it('sans ligne : zéro tir, précision 0, zones inconnues', () => {
    expect(sumPrecisionLines([], 'x')).toMatchObject({ shots: 0, hits: 0, accuracy: 0, zones: { state: 'unknown' } })
  })
})
