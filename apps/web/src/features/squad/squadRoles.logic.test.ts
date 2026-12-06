import { describe, expect, it } from 'vitest'

import type { SquadMemberRoleTime } from '@/lib/api/types'
import type { RoleLabels } from '@/lib/charts/roles/model'

import { squadRolesHeight, squadRolesPoints } from './squadRoles.logic'

const LABELS: RoleLabels = { mvp: 'MVP', none: 'Aucun des deux', lvp: 'LVP' }

let seq = 0
const member = (gamertag: string, mvp_ms: number, lvp_ms: number, ranked_ms: number): SquadMemberRoleTime => ({
  xuid: `10000000000000${++seq}`,
  gamertag,
  mvp_ms,
  lvp_ms,
  ranked_ms,
  matches: 2,
})

describe('squadRolesPoints', () => {
  it('une barre à 100 % par membre mesuré, le premier membre en haut (liste renversée)', () => {
    const pts = squadRolesPoints(
      [member('Alice', 120_000, 0, 600_000), member('Bob', 0, 60_000, 600_000), member('Cléo', 0, 0, 0)],
      LABELS,
    )
    expect(pts.map((p) => p.category)).toEqual(['Bob', 'Alice'])
    for (const p of pts) expect(Object.values(p.components).reduce((a, b) => a + b, 0)).toBe(100)
    expect(pts[1].components.MVP).toBe(20)
    expect(pts[0].components.LVP).toBe(10)
  })

  it('aucun membre mesuré : liste vide', () => {
    expect(squadRolesPoints([], LABELS)).toEqual([])
    expect(squadRolesPoints(null, LABELS)).toEqual([])
  })

  it('hauteur : un minimum puis un pas par membre', () => {
    expect(squadRolesHeight(0)).toBe(180)
    expect(squadRolesHeight(4)).toBeGreaterThan(squadRolesHeight(2))
  })
})
