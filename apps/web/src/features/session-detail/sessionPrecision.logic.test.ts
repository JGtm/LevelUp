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
  const A = block([w('br75', 'BR75', 200, 90), w('sidekick', 'Sidekick', 100, 50)])
  const B = block([w('sidekick', 'Sidekick', 300, 120), w('mk50', 'MK50', 80, 20)])

  it('pleine page : « Toutes armes » avec « 6 matchs · 3 720 tirs », puis les armes triées', () => {
    const view = sessionPrecisionView({ block: A, isMain: true, sort: DEFAULT_PRECISION_SORT }, 'fr')
    expect(view.total.sub).toBe('6 matchs · 3\u202f720 tirs')
    expect(view.rows.map((r) => r.key)).toEqual(['br75', 'sidekick'])
  })

  it('comparaison : les deux colonnes ont les mêmes lignes dans le même ordre, l’arme absente grisée', () => {
    const left = sessionPrecisionView({ block: A, counterpart: B, isMain: true, sort: DEFAULT_PRECISION_SORT }, 'fr')
    const right = sessionPrecisionView({ block: B, counterpart: A, isMain: false, sort: DEFAULT_PRECISION_SORT }, 'fr')
    expect(left.rows.map((r) => r.key)).toEqual(['sidekick', 'br75', 'mk50'])
    expect(right.rows.map((r) => r.key)).toEqual(['sidekick', 'br75', 'mk50'])
    expect(left.rows.find((r) => r.key === 'mk50')?.off).toBe('not_in_session')
    expect(right.rows.find((r) => r.key === 'br75')?.off).toBe('not_in_session')
  })

  it('comparaison où l’autre côté n’a pas de bloc : l’ordre de la session seule', () => {
    const view = sessionPrecisionView({ block: A, counterpart: null, isMain: true, sort: DEFAULT_PRECISION_SORT }, 'fr')
    expect(view.rows.map((r) => r.key)).toEqual(['br75', 'sidekick'])
  })
})
