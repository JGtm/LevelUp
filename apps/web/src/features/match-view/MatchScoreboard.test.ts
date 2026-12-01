/**
 * Tests Vitest pour la logique pure du MatchScoreboard :
 *  - getExtremes : min/max par colonne sur le lobby
 *  - cellState : best/worst/neutral en respectant `inverted` (deaths/dmg taken)
 *
 * Le rendu visuel n'est pas testé ici — focus algorithmique.
 */
import { describe, it, expect } from 'vitest'

import {
  cellState,
  getExtremes,
  type Extremes,
  teamOutcomeOf,
} from './MatchScoreboard.logic'
import type { MatchScoreboardRow } from '@/lib/api/types'

// Stub minimal pour MatchScoreboardRow : seuls les champs numériques utilisés
// par les helpers sont nécessaires.
function row(xuid: string, overrides: Partial<MatchScoreboardRow>): MatchScoreboardRow {
  return {
    xuid,
    gamertag: xuid,
    is_me: false,
    outcome: 'win',
    ...overrides,
  }
}

describe('getExtremes', () => {
  it('retourne min/max sur les valeurs non-nulles', () => {
    const rows = [
      row('a', { kills: 10 }),
      row('b', { kills: 5 }),
      row('c', { kills: 20 }),
    ]
    expect(getExtremes(rows, 'kills')).toEqual({ min: 5, max: 20 })
  })

  it('retourne {null,null} avec moins de 2 valeurs (pas de comparaison utile)', () => {
    expect(getExtremes([row('a', { kills: 10 })], 'kills')).toEqual({ min: null, max: null })
    expect(getExtremes([], 'kills')).toEqual({ min: null, max: null })
  })

  it('ignore les nulls dans le calcul', () => {
    const rows = [
      row('a', { kills: 10 }),
      row('b', { kills: undefined }),
      row('c', { kills: 5 }),
    ]
    expect(getExtremes(rows, 'kills')).toEqual({ min: 5, max: 10 })
  })
})

describe('cellState', () => {
  const ex: Extremes = { min: 5, max: 20 }

  it('inverted=false : max=best, min=worst', () => {
    expect(cellState(20, ex, false)).toBe('best')
    expect(cellState(5, ex, false)).toBe('worst')
    expect(cellState(10, ex, false)).toBe('neutral')
  })

  it('inverted=true (deaths, damage_taken) : min=best, max=worst', () => {
    expect(cellState(5, ex, true)).toBe('best')
    expect(cellState(20, ex, true)).toBe('worst')
    expect(cellState(10, ex, true)).toBe('neutral')
  })

  it('null ou extremes uniformes → neutral', () => {
    expect(cellState(null, ex, false)).toBe('neutral')
    expect(cellState(10, { min: 10, max: 10 }, false)).toBe('neutral')
    expect(cellState(10, { min: null, max: null }, false)).toBe('neutral')
  })
})

describe('teamOutcomeOf', () => {
  it("l'issue de l'équipe ignore un joueur parti en cours de match", () => {
    const rows = [
      { is_bot: false, outcome: 'dnf' as const },
      { is_bot: false, outcome: 'win' as const },
      { is_bot: false, outcome: 'win' as const },
    ]
    expect(teamOutcomeOf(rows)).toBe('win')
  })

  it('« dnf » seulement quand aucun joueur n’a d’autre issue', () => {
    expect(teamOutcomeOf([{ is_bot: false, outcome: 'dnf' as const }])).toBe('dnf')
  })

  it("les bots ne servent qu'en dernier recours", () => {
    expect(teamOutcomeOf([{ is_bot: true, outcome: 'loss' as const }, { is_bot: false, outcome: 'win' as const }])).toBe('win')
    expect(teamOutcomeOf([{ is_bot: true, outcome: 'loss' as const }])).toBe('loss')
    expect(teamOutcomeOf([])).toBeUndefined()
  })
})
