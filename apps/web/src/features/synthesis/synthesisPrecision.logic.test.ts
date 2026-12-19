/**
 * Tests — la logique du bloc « Précision » de la Synthèse (plan de l'affichage de la précision, 4.4 ; C16, C22) :
 * toutes les armes sous leur rôle, avec le tri ; contexte = libellé de la période choisie.
 */
import { describe, expect, it } from 'vitest'

import { DEFAULT_PRECISION_SORT, type PrecisionSort } from '@/components/precision/precisionBlock.logic'
import { blockOf, classedLine } from '@/components/precision/precisionZones.testutil'
import { presetPeriod } from '@/components/shell/_filter_pills/_hooks'
import type { PrecisionBlock, PrecisionLine } from '@/lib/api/types'

import { synthesisPrecisionContext, synthesisPrecisionView } from './synthesisPrecision.logic'

const weapon = (i: number, shots: number, hits: number): PrecisionLine => ({
  weapon_id: `w${i}`,
  label: `Arme ${i}`,
  shots,
  hits,
  accuracy: hits / shots,
  zones: { state: 'unknown' }, head: { state: 'unavailable' },
})

/** 25 armes : `w1` en a le plus (1 000 tirs), `w25` le moins (760). La précision monte avec le numéro. */
const weapons = Array.from({ length: 25 }, (_, k) => weapon(k + 1, 1_000 - k * 10, Math.round((1_000 - k * 10) * (0.2 + k * 0.01))))
const block = (ws: PrecisionLine[]): PrecisionBlock => ({
  total: { label: 'Toutes armes', shots: 20_000, hits: 8_000, accuracy: 0.4, zones: { state: 'unknown' }, head: { state: 'unavailable' } },
  weapons: ws,
  zones_capable: true,
  detail: 'available',
  match_count: 40,
})

const NONE: ReadonlySet<string> = new Set()
/** Clés des armes du groupe « Autres » (les armes de `weapons` n'ont pas de rôle). */
const othersOf = (sort: PrecisionSort) => {
  const [group] = synthesisPrecisionView(block(weapons), sort, 'fr', NONE).rows
  return group.off ? [] : (group.group?.children ?? []).map((r) => r.key)
}

describe('C16 — toutes les armes sous leur rôle, avec le tri', () => {
  it('aucun plafond : les vingt-cinq armes sont là, par tirs décroissants par défaut', () => {
    expect(othersOf(DEFAULT_PRECISION_SORT)).toEqual(weapons.map((w) => w.weapon_id))
  })

  it('le tri range les armes à l’intérieur du rôle', () => {
    expect(othersOf({ key: 'accuracy', dir: 'desc' })[0]).toBe('w25')
    expect(othersOf({ key: 'shots', dir: 'asc' })[0]).toBe('w25')
  })

  it('« Toutes armes » du serveur en tête, ses tirs seuls en petit texte', () => {
    const b = block(weapons.slice(0, 3))
    const view = synthesisPrecisionView(b, DEFAULT_PRECISION_SORT, 'fr', NONE)
    expect(view.total.line).toBe(b.total)
    expect(view.total.sub).toMatch(/^20\s000\stirs$/)
  })

  it('une ligne par rôle, les armes sans rôle en dernier, dépliée quand sa clé est donnée', () => {
    const L = classedLine
    const b = blockOf([
      L('vague', 'Vague', undefined, undefined, 900, 10, 1),
      L('ar', 'AR', 'shoulder', 'automatic', 300, 120, 12),
      L('br75', 'BR75', 'shoulder', 'precision', 200, 90, 30),
    ])
    const rows = synthesisPrecisionView(b, DEFAULT_PRECISION_SORT, 'fr', new Set(['role:precision'])).rows
    expect(rows.map((r) => r.key)).toEqual(['role:automatic', 'role:precision', 'role:__other'])
    expect(rows.map((r) => !r.off && r.group?.expanded)).toEqual([false, true, false])
  })
})

describe('C22 — contexte d’en-tête : la période choisie', () => {
  it('sans période : « Toutes les périodes »', () => {
    expect(synthesisPrecisionContext(undefined, 'fr')).toBe('Toutes les périodes')
  })

  it('un raccourci : « Période : 30 jours » ; en anglais « Period: 30 days »', () => {
    expect(synthesisPrecisionContext(presetPeriod(30)!, 'fr')).toBe('Période : 30 jours')
    expect(synthesisPrecisionContext(presetPeriod(30)!, 'en')).toBe('Period: 30 days')
  })
})
