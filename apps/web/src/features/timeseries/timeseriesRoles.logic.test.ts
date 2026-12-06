import { describe, expect, it } from 'vitest'

import type { RolesOverTime } from '@/lib/api/types'
import type { RoleLabels } from '@/lib/charts/roles/model'

import { timeseriesRolesPoints } from './timeseriesRoles.logic'

const LABELS: RoleLabels = { mvp: 'MVP', none: 'Aucun des deux', lvp: 'LVP' }

function roles(points: Array<[string, number, number, number]>): RolesOverTime {
  return {
    granularity: 'month',
    points: points.map(([period_label, mvp_ms, lvp_ms, ranked_ms]) => ({
      period_label,
      mvp_ms,
      lvp_ms,
      ranked_ms,
      matches: 1,
    })),
  }
}

describe('timeseriesRolesPoints', () => {
  it('une barre par période mesurée, à 100 %, dans l ordre servi', () => {
    const pts = timeseriesRolesPoints(
      roles([
        ['janv.', 60_000, 60_000, 600_000],
        ['févr.', 300_000, 0, 600_000],
      ]),
      LABELS,
    )
    expect(pts.map((p) => p.category)).toEqual(['janv.', 'févr.'])
    for (const p of pts) expect(Object.values(p.components).reduce((a, b) => a + b, 0)).toBe(100)
    expect(pts[1].components).toEqual({ MVP: 50, 'Aucun des deux': 50, LVP: 0 })
  })

  it('période à temps classé nul : sans barre ; aucune période : liste vide', () => {
    expect(timeseriesRolesPoints(roles([['mars', 0, 0, 0]]), LABELS)).toEqual([])
    expect(timeseriesRolesPoints({ granularity: 'week', points: null }, LABELS)).toEqual([])
    expect(timeseriesRolesPoints(undefined, LABELS)).toEqual([])
  })
})
