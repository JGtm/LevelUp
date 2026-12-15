/**
 * Tests — la logique du bloc « Précision » de la Synthèse (plan de l'affichage de la précision, 4.4 ; C16, C22) :
 * toutes les armes, avec le tri et le filtre de rôle ; contexte = libellé de la période choisie.
 */
import { describe, expect, it } from 'vitest'

import { DEFAULT_PRECISION_SORT } from '@/components/precision/precisionBlock.logic'
import { blockOf, classedLine } from '@/components/precision/precisionZones.testutil'
import { presetPeriod } from '@/components/shell/_filter_pills/_hooks'
import type { PrecisionBlock, PrecisionLine } from '@/lib/api/types'

import {
  resolveSynthesisRole,
  synthesisPrecisionContext,
  synthesisPrecisionView,
  synthesisRoleOptions,
} from './synthesisPrecision.logic'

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

describe('C16 — toutes les armes, avec le tri', () => {
  it('aucun plafond : les vingt-cinq armes sont là, par tirs décroissants par défaut', () => {
    const rows = synthesisPrecisionView(block(weapons), DEFAULT_PRECISION_SORT, 'fr').rows
    expect(rows.map((r) => r.key)).toEqual(weapons.map((w) => w.weapon_id))
  })

  it('le tri par précision range toutes les armes', () => {
    const rows = synthesisPrecisionView(block(weapons), { key: 'accuracy', dir: 'desc' }, 'fr').rows
    expect(rows).toHaveLength(25)
    expect(rows[0].key).toBe('w25')
  })

  it('le tri croissant des tirs commence par la dernière arme', () => {
    const rows = synthesisPrecisionView(block(weapons), { key: 'shots', dir: 'asc' }, 'fr').rows
    expect(rows[0].key).toBe('w25')
    expect(rows.at(-1)?.key).toBe('w1')
  })

  it('« Toutes armes » garde ses tirs seuls en petit texte', () => {
    const view = synthesisPrecisionView(block(weapons.slice(0, 3)), DEFAULT_PRECISION_SORT, 'fr')
    expect(view.rows).toHaveLength(3)
    expect(view.total.sub).toBe('20 000 tirs')
  })
})

describe('filtre de rôle', () => {
  const L = classedLine
  const b = blockOf([
    L('ar', 'AR', 'shoulder', 'automatic', 300, 120, 12),
    L('br75', 'BR75', 'shoulder', 'precision', 200, 90, 30),
    L('mk50', 'MK50', 'shoulder', 'precision', 100, 30, 6),
    L('sidekick', 'Sidekick', 'sidearm', 'sidearm', 100, 50, 5),
    L('vague', 'Vague', undefined, undefined, 40, 10, 1),
  ])

  it('les puces : « Tous » puis les rôles présents, dans l’ordre fixe', () => {
    expect(synthesisRoleOptions(b, 'fr').map((o) => o.value)).toEqual(['', 'precision', 'automatic', 'sidearm'])
    expect(synthesisRoleOptions(b, 'en')[0].label).toBe('All')
  })

  it('sans rôle servi, une seule puce : pas de filtre à montrer', () => {
    expect(synthesisRoleOptions(block(weapons), 'fr')).toHaveLength(1)
  })

  it('sans filtre : la ligne de tête est celle du serveur, chaque arme porte son rôle et ses tirs', () => {
    const view = synthesisPrecisionView(b, DEFAULT_PRECISION_SORT, 'fr')
    expect(view.total.line).toBe(b.total)
    expect(view.total.label).toBe('Toutes armes')
    expect(view.rows.find((r) => r.key === 'br75')?.sub).toMatch(/·\s+200\s+tirs$/)
    expect(view.rows.find((r) => r.key === 'br75')?.sub.startsWith('Précision')).toBe(true)
    expect(view.rows.find((r) => r.key === 'vague')?.sub).toBe('40 tirs')
  })

  it('avec un rôle : seules ses armes, la tête en est la somme, nommée du rôle, clé « total » conservée', () => {
    const view = synthesisPrecisionView(b, DEFAULT_PRECISION_SORT, 'fr', 'precision')
    expect(view.rows.map((r) => r.key)).toEqual(['br75', 'mk50'])
    expect(view.total.key).toBe('total')
    expect(view.total.label).toBe(view.rows[0].sub.split(' · ')[0])
    expect(view.total.line).toMatchObject({ shots: 300, hits: 120 })
    expect(view.total.line.accuracy).toBeCloseTo(0.4)
    expect(view.total.line.zones.head).toBe(36)
    expect(view.total.line.head.head_hits).toBe(36)
    expect(view.total.sub).toMatch(/^300\s+tirs$/)
  })

  it('un rôle qui n’existe plus retombe sur « Tous »', () => {
    expect(resolveSynthesisRole(b, 'sniper')).toBe('')
    expect(resolveSynthesisRole(b, 'sidearm')).toBe('sidearm')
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
