import { describe, expect, it } from 'vitest'

import { roleDurationsFromServed } from './fromServer'

describe('roleDurationsFromServed', () => {
  it('convertit en secondes et tire « aucun des deux » du temps classé', () => {
    expect(roleDurationsFromServed({ mvp_ms: 60_000, lvp_ms: 30_000, ranked_ms: 300_000 })).toEqual({
      mvp: 60,
      lvp: 30,
      none: 210,
    })
  })

  it('un zéro mesuré reste une vraie durée', () => {
    expect(roleDurationsFromServed({ mvp_ms: 0, lvp_ms: 0, ranked_ms: 120_000 })).toEqual({
      mvp: 0,
      lvp: 0,
      none: 120,
    })
  })

  it('« aucun des deux » ne descend jamais sous zéro', () => {
    expect(roleDurationsFromServed({ mvp_ms: 90_000, lvp_ms: 40_000, ranked_ms: 100_000 })?.none).toBe(0)
  })

  it('non mesuré : absent, incomplet, négatif ou temps classé nul', () => {
    expect(roleDurationsFromServed(undefined)).toBeNull()
    expect(roleDurationsFromServed(null)).toBeNull()
    expect(roleDurationsFromServed({ mvp_ms: 1, lvp_ms: 1 })).toBeNull()
    expect(roleDurationsFromServed({ mvp_ms: -1, lvp_ms: 0, ranked_ms: 10 })).toBeNull()
    expect(roleDurationsFromServed({ mvp_ms: 0, lvp_ms: 0, ranked_ms: 0 })).toBeNull()
    expect(roleDurationsFromServed({ mvp_ms: Number.NaN, lvp_ms: 0, ranked_ms: 10 })).toBeNull()
  })
})
