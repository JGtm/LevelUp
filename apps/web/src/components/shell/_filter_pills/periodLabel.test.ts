import { describe, expect, it } from 'vitest'

import { isoDate, presetPeriod } from './_hooks'
import { periodContextLabel } from './periodLabel'

describe('periodContextLabel — libellé de la période choisie', () => {
  it('aucune période : « Toutes les périodes »', () => {
    expect(periodContextLabel(undefined, 'fr')).toBe('Toutes les périodes')
    expect(periodContextLabel({ start_date: null, end_date: null }, 'fr')).toBe('Toutes les périodes')
    expect(periodContextLabel(undefined, 'en')).toBe('All periods')
  })

  it('un raccourci de la pastille : « Période : 30 jours »', () => {
    expect(periodContextLabel(presetPeriod(7)!, 'fr')).toBe('Période : 7 jours')
    expect(periodContextLabel(presetPeriod(30)!, 'fr')).toBe('Période : 30 jours')
    expect(periodContextLabel(presetPeriod(90)!, 'en')).toBe('Period: 90 days')
  })

  it('dates libres : « Période : personnalisée »', () => {
    expect(periodContextLabel({ start_date: '2020-01-01', end_date: isoDate(new Date()) }, 'fr')).toBe('Période : personnalisée')
    expect(periodContextLabel({ start_date: '2020-01-01', end_date: '2020-02-01' }, 'en')).toBe('Period: custom')
  })
})

describe('periodContextLabel — sessions et dates (Escouade)', () => {
  it('une session, plusieurs sessions, période bornée en dates', () => {
    expect(periodContextLabel(undefined, 'fr', { sessions: ['Soirée du 10'] })).toBe('Session : Soirée du 10')
    expect(periodContextLabel(undefined, 'en', { sessions: ['a', 'b'] })).toBe('2 sessions')
    const range = { start_date: '2026-11-12', end_date: '2026-12-12' }
    expect(periodContextLabel(range, 'fr', { boundedAsDates: true })).toBe('Du 12 nov. 2026 au 12 déc. 2026')
    expect(periodContextLabel(range, 'en', { boundedAsDates: true })).toBe('From Nov 12, 2026 to Dec 12, 2026')
  })
})
