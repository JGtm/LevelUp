import { describe, expect, it } from 'vitest'

import type { RolesOverTime } from '@/lib/api/types'
import type { RoleLabels } from '@/lib/charts/roles/model'

import { rolesGranularity, timeseriesRolesPoints } from './timeseriesRoles.logic'

const LABELS: RoleLabels = { mvp: 'MVP', none: 'Aucun des deux', lvp: 'LVP' }

type Row = [label: string, startedAt: string, mvp: number, lvp: number, ranked: number, matches?: number]

function roles(granularity: RolesOverTime['granularity'], points: Row[]): RolesOverTime {
  return {
    granularity,
    points: points.map(([period_label, started_at_utc, mvp_ms, lvp_ms, ranked_ms, matches = 1]) => ({
      period_label,
      started_at_utc,
      mvp_ms,
      lvp_ms,
      ranked_ms,
      matches,
    })),
  }
}

describe('timeseriesRolesPoints', () => {
  it('une barre par période mesurée, à 100 %, dans l ordre servi', () => {
    const pts = timeseriesRolesPoints(
      roles('month', [
        ['2026-01', '2026-01-01T00:00:00Z', 60_000, 60_000, 600_000],
        ['2026-02', '2026-02-01T00:00:00Z', 300_000, 0, 600_000, 4],
      ]),
      LABELS,
      'fr',
    )
    expect(pts.map((p) => p.category)).toEqual(['janv. 26\n(1)', 'févr. 26\n(4)'])
    for (const p of pts) expect(Object.values(p.components).reduce((a, b) => a + b, 0)).toBe(100)
    expect(pts[1].components).toEqual({ MVP: 50, 'Aucun des deux': 50, LVP: 0 })
  })

  it('étiquette : jour de la session, semaine ISO servie, mois dans la langue', () => {
    const row: Row = ['x', '2026-11-03T12:00:00Z', 1, 1, 10, 3]
    expect(timeseriesRolesPoints(roles('session', [row]), LABELS, 'fr')[0].category).toBe('03/11\n(3)')
    expect(timeseriesRolesPoints(roles('session', [row]), LABELS, 'en')[0].category).toBe('11/03\n(3)')
    expect(timeseriesRolesPoints(roles('week', [['2026-S45', row[1], 1, 1, 10, 3]]), LABELS, 'fr')[0].category).toBe('2026-S45\n(3)')
    expect(timeseriesRolesPoints(roles('month', [row]), LABELS, 'en')[0].category).toBe('Nov 26\n(3)')
  })

  it('période à temps classé nul : sans barre ; aucune période : liste vide', () => {
    expect(timeseriesRolesPoints(roles('month', [['2026-03', '2026-03-01T00:00:00Z', 0, 0, 0]]), LABELS, 'fr')).toEqual([])
    expect(timeseriesRolesPoints({ granularity: 'week', points: null }, LABELS, 'fr')).toEqual([])
    expect(timeseriesRolesPoints(undefined, LABELS, 'fr')).toEqual([])
  })

  it('largeur servie, la session sans série', () => {
    expect(rolesGranularity(roles('week', []))).toBe('week')
    expect(rolesGranularity(undefined)).toBe('session')
  })
})
