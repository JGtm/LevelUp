import { describe, expect, it } from 'vitest'

import { dayEndUtc, dayStartUtc, serializeBody } from './periodWire'

describe('dayStartUtc / dayEndUtc', () => {
  it('complète une date seule en début et fin de journée UTC', () => {
    expect(dayStartUtc('2026-09-03')).toBe('2026-09-03T00:00:00Z')
    expect(dayEndUtc('2026-09-03')).toBe('2026-09-03T23:59:59Z')
  })

  it('laisse une date déjà complète inchangée', () => {
    expect(dayStartUtc('2026-09-03T05:00:00Z')).toBe('2026-09-03T05:00:00Z')
    expect(dayEndUtc('2026-09-03T05:00:00Z')).toBe('2026-09-03T05:00:00Z')
  })
})

describe('serializeBody', () => {
  it('convertit la période d un contexte de filtres au format du serveur : la fin est le MINUIT du dernier jour, le serveur y ajoute la journée', () => {
    const json = serializeBody({
      filter_mode: 'period',
      period: { start_date: '2026-09-03', end_date: '2026-12-02' },
    })
    expect(JSON.parse(json)).toEqual({
      filter_mode: 'period',
      period: { start_date: '2026-09-03T00:00:00Z', end_date: '2026-12-02T00:00:00Z' },
    })
  })

  it('une période d un seul jour envoie début = fin, au même minuit', () => {
    const json = serializeBody({ period: { start_date: '2026-10-07', end_date: '2026-10-07' } })
    expect(JSON.parse(json).period).toEqual({ start_date: '2026-10-07T00:00:00Z', end_date: '2026-10-07T00:00:00Z' })
  })

  it('convertit aussi une période imbriquée sous filters', () => {
    const json = serializeBody({ filters: { period: { start_date: '2026-09-03', end_date: null } } })
    expect(JSON.parse(json)).toEqual({
      filters: { period: { start_date: '2026-09-03T00:00:00Z', end_date: null } },
    })
  })

  it('conserve null, les dates complètes et les périodes absentes', () => {
    expect(JSON.parse(serializeBody({ period: { start_date: null, end_date: null } }))).toEqual({
      period: { start_date: null, end_date: null },
    })
    expect(JSON.parse(serializeBody({ filter_mode: 'sessions' }))).toEqual({ filter_mode: 'sessions' })
    expect(
      JSON.parse(serializeBody({ period: { start_date: '2026-09-03T00:00:00Z', end_date: '2026-09-04T23:59:59Z' } })),
    ).toEqual({ period: { start_date: '2026-09-03T00:00:00Z', end_date: '2026-09-04T23:59:59Z' } })
  })

  it('convertit les bornes de dates de l’Explorateur (match_start_date / match_end_date)', () => {
    const json = serializeBody({ match_start_date: '2026-09-03', match_end_date: '2026-12-02', limit: 10 })
    expect(JSON.parse(json)).toEqual({
      match_start_date: '2026-09-03T00:00:00Z',
      match_end_date: '2026-12-02T23:59:59Z',
      limit: 10,
    })
    expect(JSON.parse(serializeBody({ match_start_date: null, match_end_date: '2026-12-02T10:00:00Z' }))).toEqual({
      match_start_date: null,
      match_end_date: '2026-12-02T10:00:00Z',
    })
  })

  it('ne touche pas une clé period qui n est pas une période de filtres', () => {
    expect(JSON.parse(serializeBody({ period: '30d', start_date: '2026-09-03' }))).toEqual({
      period: '30d',
      start_date: '2026-09-03',
    })
  })

  it('ne modifie pas l objet reçu', () => {
    const body = { period: { start_date: '2026-09-03', end_date: null } }
    serializeBody(body)
    expect(body.period.start_date).toBe('2026-09-03')
  })
})
