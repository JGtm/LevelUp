import { describe, expect, it } from 'vitest'

import type { RoleLabels } from '@/lib/charts/roles/model'

import { sessionRolesModel } from './sessionRoles.logic'

const LABELS: RoleLabels = { mvp: 'MVP', none: 'Aucun des deux', lvp: 'LVP' }

describe('sessionRolesModel', () => {
  it('tranches dans l ordre de lecture, jetons de couleur et part MVP au centre', () => {
    const m = sessionRolesModel({ mvp_ms: 300_000, lvp_ms: 100_000, ranked_ms: 1_200_000, matches: 3 }, LABELS)
    expect(m?.slices.map((s) => [s.role, s.value])).toEqual([
      ['mvp', 300],
      ['none', 800],
      ['lvp', 100],
    ])
    expect(m?.sliceColors).toEqual({ MVP: 'outcome-win', 'Aucun des deux': 'role-none', LVP: 'outcome-loss' })
    expect(m?.centerValue.replace(/\s/g, '')).toBe('25%')
    expect(m?.matches).toBe(3)
  })

  it('un rôle à zéro mesuré n a pas de tranche, mais la part MVP reste écrite', () => {
    const m = sessionRolesModel({ mvp_ms: 0, lvp_ms: 0, ranked_ms: 600_000, matches: 1 }, LABELS)
    expect(m?.slices.map((s) => s.role)).toEqual(['none'])
    expect(m?.centerValue.replace(/\s/g, '')).toBe('0%')
  })

  it('rien de mesuré : pas de modèle (jamais un anneau de zéros)', () => {
    expect(sessionRolesModel(undefined, LABELS)).toBeNull()
    expect(sessionRolesModel({ mvp_ms: 0, lvp_ms: 0, ranked_ms: 0, matches: 0 }, LABELS)).toBeNull()
  })
})
