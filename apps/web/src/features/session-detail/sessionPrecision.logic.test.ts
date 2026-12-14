/**
 * Tests — la logique du bloc « Précision » de la page Sessions : contexte d'en-tête (C22), note des films
 * incomplets (C14), lignes d'une colonne seule et d'une colonne comparée (C12, C15).
 */
import { describe, expect, it } from 'vitest'

import { DEFAULT_PRECISION_SORT } from '@/components/precision/precisionBlock.logic'
import type { PrecisionBlock, PrecisionLine } from '@/lib/api/types'

import {
  sessionPrecisionContext,
  sessionPrecisionNote,
  sessionPrecisionView,
  type SessionPrecisionInput,
} from './sessionPrecision.logic'

const w = (id: string, label: string, shots: number, hits: number): PrecisionLine => ({
  weapon_id: id,
  label,
  shots,
  hits,
  accuracy: hits / shots,
  zones: { state: 'unknown' }, head: { state: 'unavailable' },
})

const block = (weapons: PrecisionLine[], over: Partial<PrecisionBlock> = {}): PrecisionBlock => ({
  total: { label: 'Toutes armes', shots: 3720, hits: 1500, accuracy: 1500 / 3720, zones: { state: 'unknown' }, head: { state: 'unavailable' } },
  weapons,
  zones_capable: true,
  detail: 'available',
  match_count: 6,
  ...over,
})

describe('C22 — contexte d’en-tête de la session', () => {
  it('« session du <jour mois> » en français, « session on <Month day> » en anglais', () => {
    expect(sessionPrecisionContext('2026-12-10T12:00:00Z', 'fr')).toBe('session du 10 décembre')
    expect(sessionPrecisionContext('2026-12-10T12:00:00Z', 'en')).toBe('session on December 10')
  })

  it('sans date, pas de contexte', () => {
    expect(sessionPrecisionContext(null, 'fr')).toBe('')
    expect(sessionPrecisionContext(undefined, 'fr')).toBe('')
    expect(sessionPrecisionContext('pas une date', 'fr')).toBe('')
  })
})

describe('C14 — note des films incomplets', () => {
  const ref = (_id: string, map: string) => ({ map_label: map })

  it('aucun match incomplet : pas de note', () => {
    expect(sessionPrecisionNote(block([]), 'fr')).toBeNull()
    expect(sessionPrecisionNote(block([], { incomplete_matches: [] }), 'fr')).toBeNull()
  })

  it('jusqu’à trois cartes : leurs noms', () => {
    const b = block([], { incomplete_matches: [ref('1', 'Streets'), ref('2', 'Live Fire')] })
    expect(sessionPrecisionNote(b, 'fr')).toBe('Streets, Live Fire : film incomplet, compté dans « Toutes armes » seulement.')
    const trois = block([], { incomplete_matches: [ref('1', 'Streets'), ref('2', 'Live Fire'), ref('3', 'Aquarius')] })
    expect(sessionPrecisionNote(trois, 'fr')).toBe(
      'Streets, Live Fire, Aquarius : film incomplet, compté dans « Toutes armes » seulement.',
    )
  })

  it('une carte jouée deux fois ne se nomme qu’une fois', () => {
    const b = block([], { incomplete_matches: [ref('1', 'Streets'), ref('2', 'Streets')] })
    expect(sessionPrecisionNote(b, 'fr')).toBe('Streets : film incomplet, compté dans « Toutes armes » seulement.')
  })

  it('au-delà de trois matchs : un compte', () => {
    const b = block([], {
      incomplete_matches: [ref('1', 'A'), ref('2', 'B'), ref('3', 'C'), ref('4', 'D')],
    })
    expect(sessionPrecisionNote(b, 'fr')).toBe('4 matchs au film incomplet, comptés dans « Toutes armes » seulement.')
  })

  it('anglais', () => {
    const en = (over: Partial<PrecisionBlock>) => {
      const b = block([], over)
      return { ...b, total: { ...b.total, label: 'All weapons' } }
    }
    const b = en({ incomplete_matches: [ref('1', 'Streets')] })
    expect(sessionPrecisionNote(b, 'en')).toBe('Streets: incomplete film, counted in “All weapons” only.')
    const many = en({ incomplete_matches: [ref('1', 'A'), ref('2', 'B'), ref('3', 'C'), ref('4', 'D')] })
    expect(sessionPrecisionNote(many, 'en')).toBe('4 matches with an incomplete film, counted in “All weapons” only.')
  })
})

describe('lignes d’une colonne', () => {
  const R = (id: string, label: string, role: string | undefined, shots: number, hits: number): PrecisionLine => ({
    ...w(id, label, shots, hits),
    ...(role ? { weapon_role: role } : {}),
  })
  const A = block([R('br75', 'BR75', 'precision', 200, 90), R('sidekick', 'Sidekick', 'sidearm', 100, 50)])
  const B = block([R('sidekick', 'Sidekick', 'sidearm', 300, 120), R('mk50', 'MK50', 'precision', 80, 20)])
  const input = (b: PrecisionBlock, over: Partial<SessionPrecisionInput> = {}): SessionPrecisionInput => ({
    block: b,
    isMain: true,
    sort: DEFAULT_PRECISION_SORT,
    expanded: new Set(),
    ...over,
  })

  it('pleine page : « Toutes armes » avec « 6 matchs · 3 720 tirs », puis une ligne par rôle repliée', () => {
    const view = sessionPrecisionView(input(A), 'fr')
    expect(view.total.sub).toBe('6 matchs · 3\u202f720 tirs')
    expect(view.rows.map((r) => r.key)).toEqual(['role:precision', 'role:sidearm'])
    expect(view.rows.every((r) => !r.off && r.group?.expanded === false)).toBe(true)
  })

  it('comparaison : les deux colonnes ont les mêmes rôles dans le même ordre, le rôle absent grisé', () => {
    const C = block([R('mk50', 'MK50', 'precision', 80, 20)])
    const left = sessionPrecisionView(input(A, { counterpart: C }), 'fr')
    const right = sessionPrecisionView(input(C, { counterpart: A, isMain: false }), 'fr')
    expect(left.rows.map((r) => r.key)).toEqual(['role:precision', 'role:sidearm'])
    expect(right.rows.map((r) => r.key)).toEqual(['role:precision', 'role:sidearm'])
    expect(right.rows.find((r) => r.key === 'role:sidearm')?.off).toBe('not_in_session')
  })

  it('comparaison : l’ordre est celui de la session principale, dans les deux colonnes', () => {
    const left = sessionPrecisionView(input(A, { counterpart: B }), 'fr')
    const right = sessionPrecisionView(input(B, { counterpart: A, isMain: false }), 'fr')
    expect(left.rows.map((r) => r.key)).toEqual(right.rows.map((r) => r.key))
    expect(left.rows.map((r) => r.key)).toEqual(['role:precision', 'role:sidearm'])
  })

  it('un rôle déplié l’est des deux côtés, avec les mêmes armes ; l’arme absente est grisée', () => {
    const open = new Set(['role:precision'])
    const left = sessionPrecisionView(input(A, { counterpart: B, expanded: open }), 'fr')
    const right = sessionPrecisionView(input(B, { counterpart: A, isMain: false, expanded: open }), 'fr')
    const kids = (v: typeof left) => {
      const row = v.rows.find((r) => r.key === 'role:precision')!
      return row.off ? [] : (row.group?.children ?? [])
    }
    expect(kids(left).map((r) => r.key)).toEqual(['br75', 'mk50'])
    expect(kids(right).map((r) => r.key)).toEqual(['br75', 'mk50'])
    expect(kids(left)[1].off).toBe('not_in_session')
    expect(kids(right)[0].off).toBe('not_in_session')
  })

  it('l’autre côté n’a pas de bloc : les lignes de la session seule', () => {
    const view = sessionPrecisionView(input(A, { counterpart: null }), 'fr')
    expect(view.rows.map((r) => r.key)).toEqual(['role:precision', 'role:sidearm'])
  })

  it('les armes sans rôle servi forment « Autres », en dernier', () => {
    const view = sessionPrecisionView(input(block([R('x', 'X', undefined, 500, 100), R('br75', 'BR75', 'precision', 10, 5)])), 'fr')
    expect(view.rows.map((r) => r.key)).toEqual(['role:precision', 'role:__other'])
    expect(view.rows[1].label).toBe('Autres')
  })
})
