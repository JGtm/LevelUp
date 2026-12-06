import { describe, expect, it } from 'vitest'

import {
  ROLE_KEYS,
  ROLE_STACK_ORDER,
  ROLE_TOKENS,
  formatRoleDuration,
  roleAccessibleName,
  rolePercents,
  roleShares,
  sumRoleDurations,
  type RoleDurations,
} from './model'

describe('ordre et jetons des rôles', () => {
  it('lit les rôles dans l’ordre MVP, aucun, LVP', () => {
    expect(ROLE_KEYS).toEqual(['mvp', 'none', 'lvp'])
  })

  it('empile les rôles dans l’ordre LVP, aucun, MVP', () => {
    expect(ROLE_STACK_ORDER).toEqual(['lvp', 'none', 'mvp'])
  })

  it('MVP et LVP prennent les jetons de victoire et de défaite, le reste son jeton gris', () => {
    expect(ROLE_TOKENS).toEqual({ mvp: 'outcome-win', none: 'role-none', lvp: 'outcome-loss' })
  })
})

describe('roleShares — parts à partir des durées', () => {
  it('rend des parts qui somment à 1', () => {
    const shares = roleShares({ mvp: 120, none: 300, lvp: 180 })
    expect(shares).not.toBeNull()
    expect(shares!.mvp).toBeCloseTo(0.2)
    expect(shares!.none).toBeCloseTo(0.5)
    expect(shares!.lvp).toBeCloseTo(0.3)
    expect(shares!.mvp + shares!.none + shares!.lvp).toBeCloseTo(1, 12)
  })

  it('un rôle mesuré à zéro vaut 0, c’est une vraie part', () => {
    expect(roleShares({ mvp: 0, none: 60, lvp: 0 })).toEqual({ mvp: 0, none: 1, lvp: 0 })
  })

  it('sans mesure, rend null : jamais trois zéros', () => {
    expect(roleShares(null)).toBeNull()
    expect(roleShares(undefined)).toBeNull()
    expect(roleShares({ mvp: null, none: null, lvp: null })).toBeNull()
    expect(roleShares({})).toBeNull()
  })

  it('total nul, durée manquante, négative ou non finie : null', () => {
    expect(roleShares({ mvp: 0, none: 0, lvp: 0 })).toBeNull()
    expect(roleShares({ mvp: 10, none: 20 })).toBeNull()
    expect(roleShares({ mvp: 10, none: -20, lvp: 5 })).toBeNull()
    expect(roleShares({ mvp: 10, none: Number.NaN, lvp: 5 })).toBeNull()
    expect(roleShares({ mvp: 10, none: Number.POSITIVE_INFINITY, lvp: 5 })).toBeNull()
  })
})

describe('sumRoleDurations — somme sur plusieurs matchs', () => {
  it('additionne les durées des seuls matchs mesurés et les compte', () => {
    const items: (RoleDurations | null | undefined)[] = [
      { mvp: 10, none: 20, lvp: 30 },
      null,
      { mvp: 1, none: 2, lvp: 3 },
      { mvp: null, none: null, lvp: null },
      undefined,
    ]
    expect(sumRoleDurations(items)).toEqual({ durations: { mvp: 11, none: 22, lvp: 33 }, measured: 2 })
  })

  it('aucun match mesuré : null, jamais des durées à zéro', () => {
    expect(sumRoleDurations([])).toBeNull()
    expect(sumRoleDurations([null, undefined, { mvp: 5 }])).toBeNull()
  })

  it('la somme donne la même part que la durée totale, pas la moyenne des parts', () => {
    const summed = sumRoleDurations([
      { mvp: 60, none: 0, lvp: 0 },
      { mvp: 0, none: 540, lvp: 0 },
    ])
    expect(roleShares(summed?.durations)).toEqual({ mvp: 0.1, none: 0.9, lvp: 0 })
  })
})

describe('rolePercents — pourcentages entiers qui somment à 100', () => {
  it('répartit les restes au plus grand reste', () => {
    const p = rolePercents({ mvp: 1 / 3, none: 1 / 3, lvp: 1 / 3 })
    expect(p.mvp + p.none + p.lvp).toBe(100)
    expect(Object.values(p).sort()).toEqual([33, 33, 34])
  })

  it('garde les parts exactes', () => {
    expect(rolePercents({ mvp: 0.2, none: 0.5, lvp: 0.3 })).toEqual({ mvp: 20, none: 50, lvp: 30 })
  })
})

describe('formatRoleDuration', () => {
  it('écrit M:SS sous une heure et H:MM:SS au-delà', () => {
    expect(formatRoleDuration(125)).toBe('2:05')
    expect(formatRoleDuration(3725)).toBe('1:02:05')
  })

  it('zéro mesuré s’écrit 0:00, absent s’écrit un tiret', () => {
    expect(formatRoleDuration(0)).toBe('0:00')
    expect(formatRoleDuration(null)).toBe('—')
    expect(formatRoleDuration(undefined)).toBe('—')
  })
})

describe('roleAccessibleName', () => {
  const labels = { mvp: 'MVP', none: 'Aucun des deux', lvp: 'LVP' }

  it('énumère les rôles dans l’ordre de lecture avec leur part', () => {
    expect(roleAccessibleName(labels, { mvp: 0.2, none: 0.5, lvp: 0.3 })).toBe(
      'MVP 20 %, Aucun des deux 50 %, LVP 30 %',
    )
  })

  it('sans mesure, rend seulement les libellés', () => {
    expect(roleAccessibleName(labels, null)).toBe('MVP, Aucun des deux, LVP')
  })
})
