import { describe, it, expect } from 'vitest'
import {
  interpolate,
  nextPPTier,
  formatMultiplier,
  formatMetricValue,
  formatRecordValue,
  formatValue,
  STREAK_PP_TIERS,
} from './format'

describe('interpolate', () => {
  it('remplace les placeholders simples', () => {
    expect(interpolate('Hello {name}!', { name: 'World' })).toBe('Hello World!')
  })

  it('plural: vide quand n=1', () => {
    expect(interpolate('{n} jour{plural}', { n: 1 })).toBe('1 jour')
  })

  it('plural: ajoute s quand n>1', () => {
    expect(interpolate('{n} jour{plural}', { n: 5 })).toBe('5 jours')
  })

  it('placeholder manquant: chaîne vide', () => {
    expect(interpolate('Hello {name}!', {})).toBe('Hello !')
  })
})

describe('nextPPTier', () => {
  it('retourne le palier 4 quand length=0', () => {
    expect(nextPPTier(0)).toEqual({ length: 4, multiplier: 1.1 })
  })

  it('retourne le palier 4 quand length=3', () => {
    expect(nextPPTier(3)).toEqual({ length: 4, multiplier: 1.1 })
  })

  it('retourne le palier 8 quand length=4', () => {
    expect(nextPPTier(4)).toEqual({ length: 8, multiplier: 1.25 })
  })

  it('retourne le palier 15 quand length=10', () => {
    expect(nextPPTier(10)).toEqual({ length: 15, multiplier: 1.5 })
  })

  it('retourne le palier 30 quand length=20', () => {
    expect(nextPPTier(20)).toEqual({ length: 30, multiplier: 1.75 })
  })

  it('retourne null quand length>=30 (max atteint)', () => {
    expect(nextPPTier(30)).toBeNull()
    expect(nextPPTier(100)).toBeNull()
  })
})

describe('formatMultiplier', () => {
  it('formatte 1.00 sans trailing zeros', () => {
    expect(formatMultiplier(1.0)).toBe('×1')
  })

  it('formatte 1.10 → ×1.1', () => {
    expect(formatMultiplier(1.1)).toBe('×1.1')
  })

  it('formatte 1.25 inchangé', () => {
    expect(formatMultiplier(1.25)).toBe('×1.25')
  })

  it('formatte 1.75 inchangé', () => {
    expect(formatMultiplier(1.75)).toBe('×1.75')
  })
})

describe('STREAK_PP_TIERS', () => {
  it('contient les 4 paliers du backend (4, 8, 15, 30)', () => {
    expect(STREAK_PP_TIERS.map((t) => t.length)).toEqual([4, 8, 15, 30])
    expect(STREAK_PP_TIERS.map((t) => t.multiplier)).toEqual([1.1, 1.25, 1.5, 1.75])
  })
})

describe('formatMetricValue', () => {
  it('arrondit les compteurs entiers (matches_played)', () => {
    expect(formatMetricValue('matches_played', 124)).toBe('124')
    expect(formatMetricValue('wins', 87.6)).toBe('88')
    expect(formatMetricValue('kills', 1234)).toBe('1,234')
  })

  it('accuracy converti en pourcentage', () => {
    expect(formatMetricValue('accuracy', 0.552)).toBe('55.2 %')
    expect(formatMetricValue('accuracy', 0.5)).toBe('50.0 %')
  })

  it('KDA / KPM / score → 2 décimales', () => {
    expect(formatMetricValue('kda', 1.45)).toBe('1.45')
    expect(formatMetricValue('performance_score', 87.5)).toBe('87.5')
    expect(formatMetricValue('kpm', 0.8)).toBe('0.8')
  })

  it('métrique inconnue → 2 décimales par défaut', () => {
    expect(formatMetricValue('custom_metric', 3.14159)).toBe('3.14')
  })
})

describe('formatRecordValue', () => {
  it('lit une part en pourcentage, un autre record en nombre', () => {
    expect(formatRecordValue(0.7312, true, 'en-US')).toBe('73.1%')
    expect(formatRecordValue(0.73, true, 'fr-FR').replace(/\s/g, ' ')).toBe('73 %')
    expect(formatRecordValue(465.73, false, 'fr-FR')).toBe('465,73')
  })
})

describe('formatValue', () => {
  it('met en forme dans la langue, sans zéro inutile', () => {
    expect(formatValue(1.1, 'fr-FR')).toBe('1,1')
    expect(formatValue(25, 'en-US')).toBe('25')
    expect(formatValue(1.2345, 'en-US')).toBe('1.23')
  })
})
