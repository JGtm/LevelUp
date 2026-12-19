import { describe, expect, it } from 'vitest'

import {
  MATCH_DATA_STALE_MS,
  MATCH_SOURCE_RETRY_MS,
  matchRefetchInterval,
  matchStaleTime,
} from './matchRefreshPolicy'

describe('matchRefreshPolicy', () => {
  it('30 s sur lecture en échec (prime sur l’analyse), 60 s pendant l’analyse, arrêt sinon', () => {
    expect(MATCH_SOURCE_RETRY_MS).toBe(30_000)
    expect(matchRefetchInterval({ dbBusy: false, sourceUnavailable: true, analysisPending: false })).toBe(30_000)
    expect(matchRefetchInterval({ dbBusy: false, sourceUnavailable: true, analysisPending: true })).toBe(30_000)
    expect(matchRefetchInterval({ dbBusy: false, sourceUnavailable: false, analysisPending: true })).toBe(60_000)
    expect(matchRefetchInterval({ dbBusy: false, sourceUnavailable: false, analysisPending: false })).toBe(false)
  })

  it('base occupée (db_busy) : 5 s, prime sur la lecture en échec (30 s) et sur l’analyse (60 s)', () => {
    expect(matchRefetchInterval({ dbBusy: true, sourceUnavailable: false, analysisPending: false })).toBe(5_000)
    expect(matchRefetchInterval({ dbBusy: true, sourceUnavailable: true, analysisPending: false })).toBe(5_000)
    expect(matchRefetchInterval({ dbBusy: true, sourceUnavailable: true, analysisPending: true })).toBe(5_000)
    expect(matchRefetchInterval({ dbBusy: false, sourceUnavailable: true, analysisPending: true })).toBe(30_000)
  })

  it('fraîcheur nulle dans les deux états transitoires, 10 min sinon', () => {
    expect(MATCH_DATA_STALE_MS).toBe(600_000)
    expect(matchStaleTime({ dbBusy: false, sourceUnavailable: true, analysisPending: false })).toBe(0)
    expect(matchStaleTime({ dbBusy: false, sourceUnavailable: false, analysisPending: true })).toBe(0)
    expect(matchStaleTime({ dbBusy: false, sourceUnavailable: false, analysisPending: false })).toBe(600_000)
  })
})
