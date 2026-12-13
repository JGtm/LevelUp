/**
 * Tests — la logique du bloc « Précision » de la Synthèse (plan de l'affichage de la précision, 4.4 ; C16, C22) :
 * au plus vingt armes, avec le tri ; contexte = libellé de la période choisie.
 */
import { describe, expect, it } from 'vitest'

import { DEFAULT_PRECISION_SORT } from '@/components/precision/precisionBlock.logic'
import { presetPeriod } from '@/components/shell/_filter_pills/_hooks'
import type { PrecisionBlock, PrecisionLine } from '@/lib/api/types'

import { SYNTHESIS_PRECISION_MAX_WEAPONS, synthesisPrecisionContext, synthesisPrecisionView } from './synthesisPrecision.logic'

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

describe('C16 — vingt armes au plus, avec le tri', () => {
  it('la limite est de vingt armes', () => {
    expect(SYNTHESIS_PRECISION_MAX_WEAPONS).toBe(20)
    expect(synthesisPrecisionView(block(weapons), DEFAULT_PRECISION_SORT, 'fr').rows).toHaveLength(20)
  })

  it('les vingt armes les plus tirées, par tirs décroissants par défaut', () => {
    const rows = synthesisPrecisionView(block(weapons), DEFAULT_PRECISION_SORT, 'fr').rows
    expect(rows.map((r) => r.key)).toEqual(weapons.slice(0, 20).map((w) => w.weapon_id))
  })

  it('le tri par précision range ces vingt armes (les moins tirées restent écartées)', () => {
    const rows = synthesisPrecisionView(block(weapons), { key: 'accuracy', dir: 'desc' }, 'fr').rows
    expect(rows).toHaveLength(20)
    expect(rows[0].key).toBe('w20')
    expect(rows.map((r) => r.key)).not.toContain('w21')
  })

  it('le tri croissant des tirs commence par la vingtième arme', () => {
    const rows = synthesisPrecisionView(block(weapons), { key: 'shots', dir: 'asc' }, 'fr').rows
    expect(rows[0].key).toBe('w20')
    expect(rows.at(-1)?.key).toBe('w1')
  })

  it('moins de vingt armes : toutes ; « Toutes armes » garde ses tirs seuls en petit texte', () => {
    const view = synthesisPrecisionView(block(weapons.slice(0, 3)), DEFAULT_PRECISION_SORT, 'fr')
    expect(view.rows).toHaveLength(3)
    expect(view.total.sub).toBe('20 000 tirs')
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
