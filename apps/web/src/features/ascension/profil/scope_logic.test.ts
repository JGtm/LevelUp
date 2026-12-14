import { describe, it, expect } from 'vitest'
import { buildScopeOptions, resolveScope } from './scope_logic'

describe('resolveScope', () => {
  it('garde un périmètre connu et retombe sur tous les matchs sinon', () => {
    expect(resolveScope('ranked')).toBe('ranked')
    expect(resolveScope('social')).toBe('social')
    expect(resolveScope('autre')).toBe('all')
    expect(resolveScope(undefined)).toBe('all')
  })
})

describe('buildScopeOptions', () => {
  it('grise un périmètre à zéro match et signale celui sous le seuil sans le désactiver', () => {
    const [all, ranked, social] = buildScopeOptions({ all: 80, ranked: 0, social: 29 })
    expect(all).toMatchObject({ key: 'all', matches: 80, disabled: false, building: false })
    expect(ranked).toMatchObject({ key: 'ranked', matches: 0, disabled: true, building: false })
    expect(social).toMatchObject({ key: 'social', matches: 29, disabled: false, building: true })
  })

  it('30 matchs suffisent ; sans comptes aucun choix n est grisé', () => {
    expect(buildScopeOptions({ all: 30, ranked: 30, social: 30 }).some((o) => o.building)).toBe(false)
    expect(buildScopeOptions(undefined).every((o) => !o.disabled && o.matches == null)).toBe(true)
  })
})
