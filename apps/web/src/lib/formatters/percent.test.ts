/**
 * Tests table-driven sur formatPercent (ADR 0006).
 *
 * Politique transverse : tests de non-régression sur le format public.
 */
import { describe, it, expect } from 'vitest'

import { formatPercent } from './percent'

describe('formatPercent', () => {
  it('formate les ratios canoniques en pourcentage entier', () => {
    expect(formatPercent(0.5)).toBe('50 %')
    expect(formatPercent(0.5532)).toBe('55 %')
    expect(formatPercent(1)).toBe('100 %')
    expect(formatPercent(0)).toBe('0 %')
  })

  it('renvoie le fallback "—" pour null/undefined/NaN', () => {
    expect(formatPercent(null)).toBe('—')
    expect(formatPercent(undefined)).toBe('—')
    expect(formatPercent(NaN)).toBe('—')
  })

  it('respecte un fallback custom', () => {
    expect(formatPercent(null, 'N/A')).toBe('N/A')
    expect(formatPercent(NaN, '')).toBe('')
  })

  it('gère les valeurs hors borne sans coercition', () => {
    // L'helper formate ce qu'on lui passe — pas de clamp.
    // Le clamp métier doit se faire en amont si nécessaire.
    expect(formatPercent(1.5)).toBe('150 %')
    expect(formatPercent(-0.1)).toBe('-10 %')
  })
})
