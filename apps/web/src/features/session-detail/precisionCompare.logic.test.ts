/**
 * Tests — l'ordre commun des armes d'une comparaison de deux sessions (plan de l'affichage de la précision, D-5 et
 * 4.3 ; C12 et C15) : union des armes, ordre calculé sur les deux sessions réunies, ligne grisée pour une arme absente
 * d'un côté.
 */
import { describe, expect, it } from 'vitest'

import { DEFAULT_PRECISION_SORT } from '@/components/precision/precisionBlock.logic'
import type { PrecisionBlock, PrecisionLine } from '@/lib/api/types'

import { commonWeaponOrder, precisionRowsInOrder } from './precisionCompare.logic'

const w = (id: string, label: string, shots: number, hits: number): PrecisionLine => ({
  weapon_id: id,
  label,
  shots,
  hits,
  accuracy: shots > 0 ? hits / shots : 0,
  zones: { state: 'unknown' }, head: { state: 'unavailable' },
})

const block = (weapons: PrecisionLine[]): PrecisionBlock => ({
  total: { label: 'Toutes armes', shots: 0, hits: 0, accuracy: 0, zones: { state: 'unknown' }, head: { state: 'unavailable' } },
  weapons,
  zones_capable: true,
  detail: 'available',
  match_count: 3,
})

const A = block([w('br75', 'BR75', 200, 90), w('sidekick', 'Sidekick', 100, 50), w('needler', 'Needler', 40, 20)])
const B = block([w('sidekick', 'Sidekick', 300, 120), w('br75', 'BR75', 50, 30), w('mk50', 'MK50', 80, 20)])
const keys = (order: { key: string }[]) => order.map((o) => o.key)

describe('C15 — l’ordre commun se calcule sur les deux sessions réunies', () => {
  it('tirs décroissants : les tirs des deux sessions sont additionnés', () => {
    // br75 250, sidekick 400, mk50 80, needler 40
    expect(keys(commonWeaponOrder(A, B, DEFAULT_PRECISION_SORT))).toEqual(['sidekick', 'br75', 'mk50', 'needler'])
  })

  it('tirs croissants : l’ordre inverse', () => {
    expect(keys(commonWeaponOrder(A, B, { key: 'shots', dir: 'asc' }))).toEqual(['needler', 'mk50', 'br75', 'sidekick'])
  })

  it('précision : touches des deux sessions sur tirs des deux sessions', () => {
    // br75 120/250 = 0,48 ; sidekick 170/400 = 0,425 ; mk50 0,25 ; needler 0,5
    expect(keys(commonWeaponOrder(A, B, { key: 'accuracy', dir: 'desc' }))).toEqual(['needler', 'br75', 'sidekick', 'mk50'])
  })

  it('l’union garde les armes d’un seul côté, avec leur libellé', () => {
    const order = commonWeaponOrder(A, B, DEFAULT_PRECISION_SORT)
    expect(order.find((o) => o.key === 'mk50')?.label).toBe('MK50')
    expect(order.find((o) => o.key === 'needler')?.label).toBe('Needler')
  })

  it('une seule session (pas de comparée) : l’ordre de cette session', () => {
    expect(keys(commonWeaponOrder(A, null, DEFAULT_PRECISION_SORT))).toEqual(['br75', 'sidekick', 'needler'])
    expect(keys(commonWeaponOrder(null, B, DEFAULT_PRECISION_SORT))).toEqual(['sidekick', 'mk50', 'br75'])
  })

  it('égalité de tirs : l’ordre ne dépend pas de la colonne qui le demande', () => {
    const X = block([w('a', 'A', 10, 5), w('b', 'B', 10, 5)])
    const Y = block([w('b', 'B', 10, 5), w('a', 'A', 10, 5)])
    // La fonction reçoit toujours (principale, comparée) : les deux colonnes lisent le même résultat.
    const order = keys(commonWeaponOrder(X, Y, DEFAULT_PRECISION_SORT))
    expect(order).toEqual(['a', 'b'])
    expect(keys(commonWeaponOrder(X, Y, DEFAULT_PRECISION_SORT))).toEqual(order)
  })
})

describe('C12 — la ligne grisée d’une arme absente d’une session', () => {
  const order = commonWeaponOrder(A, B, DEFAULT_PRECISION_SORT)

  it('les deux colonnes lisent les mêmes armes dans le même ordre', () => {
    const left = precisionRowsInOrder(A, order, 'fr')
    const right = precisionRowsInOrder(B, order, 'fr')
    expect(left.map((r) => r.key)).toEqual(right.map((r) => r.key))
    expect(left.map((r) => r.key)).toEqual(['sidekick', 'br75', 'mk50', 'needler'])
  })

  it('une arme absente reste à sa place, grisée « non utilisée dans cette session », petit texte « — »', () => {
    const left = precisionRowsInOrder(A, order, 'fr')
    const mk50 = left.find((r) => r.key === 'mk50')
    expect(mk50).toMatchObject({ off: 'not_in_session', label: 'MK50', sub: '—' })
    const right = precisionRowsInOrder(B, order, 'fr')
    expect(right.find((r) => r.key === 'needler')).toMatchObject({ off: 'not_in_session', label: 'Needler' })
    expect(right.find((r) => r.key === 'br75')?.off).toBeUndefined()
  })

  it('une ligne présente garde ses tirs en petit texte', () => {
    const left = precisionRowsInOrder(A, order, 'fr')
    expect(left.find((r) => r.key === 'br75')?.sub).toBe('200 tirs')
  })
})

describe('C12 — l\u2019autre session a un film incomplet', () => {
  it('une session sans d\u00e9tail par arme grise les armes de l\u2019autre en \u00ab film incomplet \u00bb', () => {
    const full = block([w('br75', 'BR75', 200, 100)])
    const partial: PrecisionBlock = { ...block([]), detail: 'incomplete' }
    const order = commonWeaponOrder(full, partial, DEFAULT_PRECISION_SORT)
    expect(precisionRowsInOrder(partial, order, 'fr')[0]).toMatchObject({ key: 'br75', off: 'film_incomplete' })
    expect(precisionRowsInOrder(full, order, 'fr')[0].off).toBeUndefined()
  })
})
