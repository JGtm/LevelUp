import { describe, it, expect } from 'vitest'
import {
  dayWindowUTC,
  encodeFilterContextParam,
} from './filterLink'
import type { FilterContextInput } from '@/lib/api/types'

describe('encodeFilterContextParam', () => {
  it('round-trip : encode → decode conserve l’enveloppe { t, c }', () => {
    const ctx: FilterContextInput = {
      filter_mode: 'period',
      period: { start_date: null, end_date: null },
      sessions: { picked_sessions: [], gap_minutes: 120 },
      cascade: { experience_types: [], playlists: [], modes: ['Slayer'], maps: [] },
    }
    const encoded = encodeFilterContextParam('halo_infinite', ctx)
    const decoded = JSON.parse(decodeURIComponent(atob(encoded)))
    expect(decoded.t).toBe('halo_infinite')
    expect(decoded.c.cascade?.modes).toEqual(['Slayer'])
  })

  it('applique le titre par défaut si vide', () => {
    const ctx: FilterContextInput = {
      filter_mode: 'period',
      period: { start_date: null, end_date: null },
      sessions: { picked_sessions: [], gap_minutes: 120 },
      cascade: { experience_types: [], playlists: [], modes: [], maps: [] },
    }
    const decoded = JSON.parse(decodeURIComponent(atob(encodeFilterContextParam('', ctx))))
    expect(decoded.t).toBe('halo_infinite')
  })
})

describe('dayWindowUTC', () => {
  it('extrait la journée UTC d’un timestamp ISO', () => {
    expect(dayWindowUTC('2026-05-30T22:15:00Z')).toEqual({
      start: '2026-05-30',
      end: '2026-05-30',
    })
  })
})
