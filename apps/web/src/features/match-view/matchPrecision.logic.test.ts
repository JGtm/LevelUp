/**
 * Tests — la logique du bloc « Précision » de l'onglet Arsenal (plan de l'affichage de la précision, 4.2) :
 * contexte « carte · mode » (C22), armes rangées par tirs décroissants sans tri (D-19), cadre « film
 * incomplet » et « film absent » (C13).
 */
import { describe, expect, it } from 'vitest'

import type { PrecisionBlock, PrecisionLine } from '@/lib/api/types'

import { matchPrecisionContext, matchPrecisionView } from './matchPrecision.logic'

const line = (id: string, label: string, shots: number, hits: number): PrecisionLine => ({
  weapon_id: id,
  label,
  shots,
  hits,
  accuracy: hits / shots,
  zones: { state: 'unknown' }, head: { state: 'known', head_hits: 1, share: 1 / hits, bar_share: 1 / hits },
})

const TOTAL: PrecisionLine = {
  label: 'Toutes armes',
  shots: 400,
  hits: 160,
  accuracy: 0.4,
  zones: { state: 'unknown' }, head: { state: 'known', head_hits: 20, share: 20 / 150, bar_share: 20 / 160 },
}

const block = (over: Partial<PrecisionBlock> = {}): PrecisionBlock => ({
  total: TOTAL,
  weapons: [line('mk50', 'MK50', 30, 12), line('br75', 'BR75', 212, 91), line('sidekick', 'Sidekick', 158, 57)],
  zones_capable: true,
  detail: 'available',
  match_count: 1,
  ...over,
})

describe('C22 — contexte d’en-tête du match', () => {
  it('« carte · mode », le mode normalisé sans la carte collée', () => {
    expect(matchPrecisionContext('Houseki', 'Assassin sur Houseki')).toBe('Houseki · Assassin')
    expect(matchPrecisionContext('Houseki', 'Arena:Slayer')).toBe('Houseki · Slayer')
  })

  it('une moitié manquante ne laisse pas de séparateur', () => {
    expect(matchPrecisionContext('Houseki', null)).toBe('Houseki')
    expect(matchPrecisionContext(undefined, 'Assassin')).toBe('Assassin')
    expect(matchPrecisionContext(undefined, undefined)).toBe('')
  })
})

describe('D-19 — armes rangées par tirs, du plus au moins, sans tri', () => {
  it('film lu : « Toutes armes » puis une ligne par arme, par tirs décroissants', () => {
    const view = matchPrecisionView(block(), 'fr')
    expect(view.total.label).toBe('Toutes armes')
    expect(view.rows.map((r) => r.label)).toEqual(['BR75', 'Sidekick', 'MK50'])
    expect(view.notice).toBeNull()
  })
})

describe('C13 — film incomplet et film absent : deux textes', () => {
  it('incomplet : « Toutes armes » seule et le cadre « incomplet »', () => {
    const view = matchPrecisionView(block({ detail: 'incomplete', weapons: [] }), 'fr')
    expect(view.rows).toEqual([])
    expect(view.notice).toBe(
      'Le film de ce match est incomplet : ni détail par arme, ni part des têtes. La précision vient du compteur du jeu.',
    )
  })

  it('absent : « Toutes armes » seule et le cadre « pas lu », texte différent', () => {
    const view = matchPrecisionView(block({ detail: 'unread', weapons: null }), 'fr')
    expect(view.rows).toEqual([])
    expect(view.notice).toBe(
      'Le film de ce match n’est pas lu : ni détail par arme, ni part des têtes. La précision vient du compteur du jeu.',
    )
  })

  it('les deux textes existent en anglais, distincts', () => {
    const inc = matchPrecisionView(block({ detail: 'incomplete' }), 'en').notice
    const unread = matchPrecisionView(block({ detail: 'unread' }), 'en').notice
    expect(inc).toContain('incomplete')
    expect(unread).toContain('has not been read')
    expect(inc).not.toBe(unread)
  })

  it('un détail lu : pas de cadre', () => {
    expect(matchPrecisionView(block({ detail: 'available' }), 'fr').notice).toBeNull()
  })
})
