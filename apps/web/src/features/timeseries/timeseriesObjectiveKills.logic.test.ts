/**
 * Tests — la série « éliminations liées à l'objectif par match à objectif » : étiquettes selon la
 * granularité du serveur, valeur du serveur telle quelle, trou (jamais zéro) pour une période sans match à objectif.
 */
import { describe, expect, it } from 'vitest'

import type { ObjectiveKillsSeries } from '@/lib/api/types'

import { hasObjectiveKillsValue, objectiveKillsPoints } from './timeseriesObjectiveKills.logic'

const TEXT = { weekOf: 'Semaine du' }

const serie = (granularity: ObjectiveKillsSeries['granularity']): ObjectiveKillsSeries => ({
  granularity,
  points: [
    { start_date: '2026-11-02', matches: 4, measured_matches: 2, kills: 9, per_match: 4.5 },
    { start_date: '2026-11-09', matches: 3, measured_matches: 0, kills: 0 },
  ],
})

describe('objectiveKillsPoints', () => {
  it('reprend la valeur du serveur ; une période sans match à objectif n’a pas de valeur', () => {
    const pts = objectiveKillsPoints(serie('week'), 'fr', TEXT)
    expect(pts.map((p) => p.perMatch)).toEqual([4.5, null])
    expect(pts[0]).toMatchObject({ measuredMatches: 2, kills: 9 })
  })

  it('semaine : le lundi en étiquette, « Semaine du … » en en-tête d’infobulle', () => {
    const [p] = objectiveKillsPoints(serie('week'), 'fr', TEXT)
    expect(p.label).toBe('2 nov.')
    expect(p.header.startsWith('Semaine du ')).toBe(true)
  })

  it('mois : le mois court et l’année ; jour : le jour', () => {
    expect(objectiveKillsPoints(serie('month'), 'fr', TEXT)[0].label).toBe('nov. 26')
    const [d] = objectiveKillsPoints(serie('day'), 'en', TEXT)
    expect(d.label).toBe('2 Nov')
    expect(d.header).not.toContain('Semaine')
  })

  it('sans série : aucun point', () => {
    expect(objectiveKillsPoints(null, 'fr', TEXT)).toEqual([])
    expect(objectiveKillsPoints(undefined, 'fr', TEXT)).toEqual([])
  })
})

describe('hasObjectiveKillsValue', () => {
  it('vrai dès qu’une période a une valeur, y compris zéro mesuré', () => {
    const pts = objectiveKillsPoints(
      { granularity: 'day', points: [{ start_date: '2026-11-02', matches: 1, measured_matches: 1, kills: 0, per_match: 0 }] },
      'fr',
      TEXT,
    )
    expect(hasObjectiveKillsValue(pts)).toBe(true)
  })

  it('faux quand aucune période n’a de valeur', () => {
    const sans = objectiveKillsPoints(
      { granularity: 'day', points: [{ start_date: '2026-11-02', matches: 1, measured_matches: 0, kills: 0 }] },
      'fr',
      TEXT,
    )
    expect(hasObjectiveKillsValue(sans)).toBe(false)
    expect(hasObjectiveKillsValue([])).toBe(false)
  })
})
