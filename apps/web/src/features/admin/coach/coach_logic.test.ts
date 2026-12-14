import { describe, expect, it } from 'vitest'

import type { CoachFunnel, CoachMeasureStat, CoachTracking } from '@/lib/api/types'
import {
  FUNNEL_MAIN,
  FUNNEL_REST,
  MEASURE_SORT_COLUMNS,
  funnelScaleMax,
  isCoachEmpty,
  keptShare,
  measuresOf,
  reachShares,
  resolveCoachPeriod,
  successRate,
} from './coach_logic'

const FUNNEL: CoachFunnel = {
  proposed: 64, accepted: 21, succeeded: 12, ignored: 25, expired: 12, superseded: 3, obsoleted: 1, pending: 2,
}

const tracking = (over: Partial<CoachTracking> = {}): CoachTracking => ({
  by_measure: [],
  funnel: { ...FUNNEL },
  period: '90d',
  players_scanned: 3,
  reach_filter: { candidates: 140, kept: 64, too_easy: 48, too_hard: 28 },
  since: '2026-09-14T00:00:00Z',
  title_slug: 'halo_infinite',
  ...over,
})

describe('resolveCoachPeriod', () => {
  it('garde une période connue, sinon 90 jours', () => {
    expect(resolveCoachPeriod('30d')).toBe('30d')
    expect(resolveCoachPeriod('12m')).toBe('12m')
    expect(resolveCoachPeriod('7d')).toBe('90d')
    expect(resolveCoachPeriod(undefined)).toBe('90d')
  })
})

describe('entonnoir', () => {
  it('ne montre aucun état « vues » : seuls les états servis par le serveur', () => {
    const states = [...FUNNEL_MAIN, ...FUNNEL_REST].map((r) => r.state)
    expect(states).toEqual(['proposed', 'accepted', 'succeeded', 'ignored', 'expired', 'superseded', 'obsoleted', 'pending'])
    for (const s of states) expect(Object.keys(FUNNEL)).toContain(s)
  })
  it('la borne commune est la plus grande valeur, au moins 1', () => {
    expect(funnelScaleMax(FUNNEL)).toBe(64)
    expect(funnelScaleMax({ ...FUNNEL, proposed: 0, accepted: 0, succeeded: 0, ignored: 0, expired: 0, superseded: 0, obsoleted: 0, pending: 0 })).toBe(1)
  })
})

describe('règle d\'atteignabilité', () => {
  it('la part proposée et les largeurs se lisent sur les candidates', () => {
    const reach = { candidates: 140, kept: 70, too_easy: 42, too_hard: 28 }
    expect(keptShare(reach)).toBe(0.5)
    expect(reachShares(reach).map((s) => [s.key, s.widthPct])).toEqual([['kept', 50], ['too_easy', 30], ['too_hard', 20]])
  })
  it('sans candidate : pas de part, largeurs nulles', () => {
    const reach = { candidates: 0, kept: 0, too_easy: 0, too_hard: 0 }
    expect(keptShare(reach)).toBeNull()
    expect(reachShares(reach).every((s) => s.widthPct === 0)).toBe(true)
  })
})

describe('par mesure', () => {
  const m = (over: Partial<CoachMeasureStat>): CoachMeasureStat => ({
    accepted: 0, ignored: 0, key: 'k', kind: 'profile', label: 'Mesure', proposed: 0, succeeded: 0, ...over,
  })
  it('la réussite se lit sur les acceptées ; aucune acceptée = absente', () => {
    expect(successRate(m({ accepted: 7, succeeded: 5 }))).toBeCloseTo(5 / 7)
    expect(successRate(m({ accepted: 0, succeeded: 0 }))).toBeNull()
  })
  it('le tri par réussite range les mesures sans acceptée en dernier', () => {
    expect(MEASURE_SORT_COLUMNS.rate.value(m({ accepted: 0 }))).toBeNull()
    expect(MEASURE_SORT_COLUMNS.rate.value(m({ accepted: 2, succeeded: 1 }))).toBe(0.5)
  })
  it('by_measure nul devient une liste vide', () => {
    expect(measuresOf(tracking({ by_measure: null }))).toEqual([])
  })
})

describe('isCoachEmpty', () => {
  it('vide seulement sans proposition, sans candidate ni mesure', () => {
    const zero = { proposed: 0, accepted: 0, succeeded: 0, ignored: 0, expired: 0, superseded: 0, obsoleted: 0, pending: 0 }
    const none = { candidates: 0, kept: 0, too_easy: 0, too_hard: 0 }
    expect(isCoachEmpty(tracking({ by_measure: null, funnel: zero, reach_filter: none }))).toBe(true)
    expect(isCoachEmpty(tracking())).toBe(false)
  })
})
