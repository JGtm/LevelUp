/**
 * Tests — la limite d'historique : brouillon de saisie, conversion vers le corps de la requête, comparaison.
 */
import { describe, expect, it } from 'vitest'

import {
  ALL_HISTORY_DRAFT,
  HISTORY_LIMIT_MAX_MATCHES,
  draftFromLimit,
  limitFromDraft,
  sameLimit,
  todayUtc,
} from './historyLimit.logic'

describe('draftFromLimit', () => {
  it('reprend la limite servie : genre, date ou nombre ; absente ou « tout » = tout l’historique', () => {
    expect(draftFromLimit(undefined)).toEqual(ALL_HISTORY_DRAFT)
    expect(draftFromLimit({ kind: 'all' })).toEqual(ALL_HISTORY_DRAFT)
    expect(draftFromLimit({ kind: 'since', since: '2026-03-01' })).toEqual({ kind: 'since', since: '2026-03-01', matches: '' })
    expect(draftFromLimit({ kind: 'last', matches: 200 })).toEqual({ kind: 'last', since: '', matches: '200' })
  })
})

describe('limitFromDraft', () => {
  it('tout : sans date ni nombre, même si les champs gardent une saisie d’un autre genre', () => {
    expect(limitFromDraft({ kind: 'all', since: '2026-01-01', matches: '12' })).toEqual({ ok: true, limit: { kind: 'all' } })
  })

  it('depuis une date : la date seule, écartant le nombre saisi avant', () => {
    expect(limitFromDraft({ kind: 'since', since: ' 2026-03-01 ', matches: '12' })).toEqual({
      ok: true,
      limit: { kind: 'since', since: '2026-03-01' },
    })
  })

  it('une date absente ou qui n’existe pas est refusée', () => {
    expect(limitFromDraft({ kind: 'since', since: '', matches: '' })).toEqual({ ok: false, issue: 'since_missing' })
    expect(limitFromDraft({ kind: 'since', since: '2026-02-30', matches: '' })).toEqual({ ok: false, issue: 'since_invalid' })
    expect(limitFromDraft({ kind: 'since', since: '01/03/2026', matches: '' })).toEqual({ ok: false, issue: 'since_invalid' })
  })

  it('derniers matchs : un entier de 1 à la borne du serveur', () => {
    expect(limitFromDraft({ kind: 'last', since: '2026-01-01', matches: '75' })).toEqual({ ok: true, limit: { kind: 'last', matches: 75 } })
    expect(limitFromDraft({ kind: 'last', since: '', matches: String(HISTORY_LIMIT_MAX_MATCHES) }).ok).toBe(true)
    for (const bad of ['', '0', '-3', '2.5', 'abc', String(HISTORY_LIMIT_MAX_MATCHES + 1)]) {
      expect(limitFromDraft({ kind: 'last', since: '', matches: bad })).toEqual({ ok: false, issue: 'matches_invalid' })
    }
  })
})

describe('limitFromDraft — date postérieure au jour courant', () => {
  it('une date future est refusée, aujourd’hui et le passé sont permis', () => {
    expect(limitFromDraft({ kind: 'since', since: '2026-12-02', matches: '' }, '2026-12-01')).toEqual({ ok: false, issue: 'since_future' })
    expect(limitFromDraft({ kind: 'since', since: '2026-12-01', matches: '' }, '2026-12-01').ok).toBe(true)
    expect(limitFromDraft({ kind: 'since', since: '2020-01-01', matches: '' }, '2026-12-01').ok).toBe(true)
  })

  it('le jour courant est celui d’UTC, comme le serveur', () => {
    expect(todayUtc(new Date('2026-12-01T23:30:00-05:00'))).toBe('2026-12-02')
  })
})

describe('sameLimit', () => {
  it('compare ce que chaque genre porte, « tout » étant la valeur d’une limite absente', () => {
    expect(sameLimit(undefined, { kind: 'all' })).toBe(true)
    expect(sameLimit({ kind: 'last', matches: 50 }, { kind: 'last', matches: 50 })).toBe(true)
    expect(sameLimit({ kind: 'last', matches: 50 }, { kind: 'last', matches: 51 })).toBe(false)
    expect(sameLimit({ kind: 'since', since: '2026-01-01' }, { kind: 'since', since: '2026-01-01' })).toBe(true)
    expect(sameLimit({ kind: 'since', since: '2026-01-01' }, { kind: 'last', matches: 5 })).toBe(false)
    expect(sameLimit({ kind: 'all' }, { kind: 'last', matches: 5 })).toBe(false)
  })
})
