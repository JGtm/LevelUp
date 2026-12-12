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
