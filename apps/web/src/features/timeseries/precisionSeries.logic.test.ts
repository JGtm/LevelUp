/**
 * Logique de la carte « Précision » des Séries : points du graphique, état d'absence, contexte, choix de
 * l'arme. C10 (infobulle d'un point, fr et en), C20 (Halo 5), C22 (contexte « N matchs »).
 */
import { describe, expect, it } from 'vitest'

import type { PrecisionSeries, PrecisionSeriesPoint } from '@/lib/api/types'

import { precisionRoleLabel } from '@/components/precision/precisionClass.logic'

import {
  buildPrecisionSeriesView,
  effectivePrecisionChoice,
  effectivePrecisionWeapon,
  pickableWeapons,
  precisionChipOptions,
  pressedChip,
} from './precisionSeries.logic'

/** Espace insécable que `Intl` place avant « % » en français. */
const PS = '\u00a0'
const START = '2026-10-14T12:00:00Z'

function point(o: Partial<PrecisionSeriesPoint> = {}): PrecisionSeriesPoint {
  return { match_id: 'm1', start_time: START, map_label: 'Houseki', shots: 212, hits: 91, head_hits: 26, base_hits: 91, ...o }
}

function series(o: Partial<PrecisionSeries> = {}): PrecisionSeries {
  return {
    weapons: [
      { weapon_id: '', label: 'Toutes armes', head_state: 'known' },
      { weapon_id: 'br75', label: 'BR75', head_state: 'known' },
      { weapon_id: 'sidekick', label: 'Sidekick', head_state: 'known' },
    ],
    roles: ['automatic'],
    selected_weapon_id: '',
    selected_role: '',
    points: [point(), point({ match_id: 'm2', shots: 100, hits: 40, head_hits: undefined, base_hits: undefined })],
    ...o,
  }
}

describe('buildPrecisionSeriesView — points', () => {
  it('precision = touches / tirs, part = tetes / touches de base, trou si les tetes manquent', () => {
    const v = buildPrecisionSeriesView(series(), 'fr')
    expect(v.kind).toBe('chart')
    expect(v.points[0].accuracy).toBeCloseTo(91 / 212, 10)
    expect(v.points[0].headShare).toBeCloseTo(26 / 91, 10)
    expect(v.points[1].accuracy).toBeCloseTo(0.4, 10)
    expect(v.points[1].headShare).toBeNull()
  })

  it('C10 fr : date, carte, tirs / Precision / Tetes', () => {
    const v = buildPrecisionSeriesView(series(), 'fr')
    expect(v.points[0].tooltip).toEqual([
      '14 oct. · Houseki · 212 tirs',
      `Précision 42,9${PS}% (91 touches)`,
      `Têtes 29${PS}% des touches (26)`,
    ])
  })

  it('C10 fr : arme choisie, tetes en part des touches', () => {
    const v = buildPrecisionSeriesView(series({ selected_weapon_id: 'br75' }), 'fr')
    expect(v.points[0].tooltip[2]).toBe(`Têtes 29${PS}% des touches (26)`)
  })

  it('C10 en : anglais americain', () => {
    const v = buildPrecisionSeriesView(series({ selected_weapon_id: 'br75' }), 'en')
    expect(v.points[0].tooltip).toEqual([
      'Oct 14 · Houseki · 212 shots',
      'Accuracy 42.9% (91 hits)',
      'Heads 29% of hits (26)',
    ])
  })

  it('C10 : tetes inconnues sur un point sans tetes', () => {
    const v = buildPrecisionSeriesView(series(), 'fr')
    expect(v.points[1].tooltip[2]).toBe('Têtes inconnues : film incomplet')
  })

})

describe('buildPrecisionSeriesView — absences', () => {
  it('arme jamais utilisee : pas de courbe, texte dedie', () => {
    const v = buildPrecisionSeriesView(series({ selected_weapon_id: 'br75', points: [] }), 'fr')
    expect(v.kind).toBe('unused')
    expect(v.message).toBe('Arme non utilisée sur la période.')
    expect(v.points).toEqual([])
  })

  it('C20 Halo 5 : pas d axe droit', () => {
    const v = buildPrecisionSeriesView(
      series({
        weapons: [{ weapon_id: '', label: 'Toutes armes', head_state: 'unavailable' }],
        points: [point({ head_hits: undefined, base_hits: undefined })],
      }),
      'fr',
    )
    expect(v.headAxis).toBe(false)
    expect(v.points[0].tooltip).toHaveLength(2)
  })

  it('tetes connues : axe droit', () => {
    const v = buildPrecisionSeriesView(series(), 'fr')
    expect(v.headAxis).toBe(true)
  })

  it('tetes toutes inconnues : pas d axe droit', () => {
    const v = buildPrecisionSeriesView(
      series({ points: [point({ head_hits: undefined, base_hits: undefined })] }),
      'fr',
    )
    expect(v.headAxis).toBe(false)
  })

  it('serie absente : etat vide sans message', () => {
    const v = buildPrecisionSeriesView(undefined, 'fr')
    expect(v.kind).toBe('none')
  })
})

describe('buildPrecisionSeriesView — toutes les touches sans zone (D-13)', () => {
  const noZone = point({ head_hits: undefined, base_hits: 40 })

  it('« Têtes : sans zone », jamais « Têtes inconnues » ni 0 %, et un trou dans la courbe', () => {
    const v = buildPrecisionSeriesView(series({ points: [noZone] }), 'fr')
    expect(v.points[0].headShare).toBeNull()
    expect(v.points[0].tooltip[2]).toBe('Têtes : sans zone')
    const en = buildPrecisionSeriesView(series({ points: [noZone] }), 'en')
    expect(en.points[0].tooltip[2]).toBe('Heads: no zone')
  })

  it('une tête de 0 avec des touches aux zones nommées reste « 0 % »', () => {
    const v = buildPrecisionSeriesView(series({ points: [point({ head_hits: 0, base_hits: 40 })] }), 'fr')
    expect(v.points[0].headShare).toBe(0)
    expect(v.points[0].tooltip[2]).toContain(`0${PS}%`)
  })
})

describe('buildPrecisionSeriesView — match sans touche aux zones connues', () => {
  it('base_hits = 0 avec zones : « Têtes inconnues », comme le bloc', () => {
    const v = buildPrecisionSeriesView(series({ points: [point({ head_hits: 0, base_hits: 0 })] }), 'fr')
    expect(v.points[0].headShare).toBeNull()
    expect(v.points[0].tooltip).toHaveLength(3)
    expect(v.points[0].tooltip[2]).toBe('Têtes inconnues : film incomplet')
    const en = buildPrecisionSeriesView(series({ points: [point({ head_hits: 0, base_hits: 0 })] }), 'en')
    expect(en.points[0].tooltip[2]).toBe('Heads unknown: incomplete film')
  })

  it('base_hits = 0 sur un titre sans zones : aucune ligne de tête', () => {
    const v = buildPrecisionSeriesView(
      series({
        weapons: [{ weapon_id: '', label: 'Toutes armes', head_state: 'unavailable' }],
        points: [point({ head_hits: 0, base_hits: 0 })],
      }),
      'fr',
    )
    expect(v.points[0].tooltip).toHaveLength(2)
  })
})

describe('buildPrecisionSeriesView — contexte (C22)', () => {
  it('« N matchs », au singulier et au pluriel, en francais et en anglais', () => {
    expect(buildPrecisionSeriesView(series(), 'fr').context).toBe('2 matchs')
    expect(buildPrecisionSeriesView(series({ points: [point()] }), 'fr').context).toBe('1 match')
    expect(buildPrecisionSeriesView(series(), 'en').context).toBe('2 matches')
    expect(buildPrecisionSeriesView(series({ selected_weapon_id: 'br75', points: [] }), 'fr').context).toBe('0 match')
  })
})

describe('effectivePrecisionWeapon', () => {
  const weapons = series().weapons ?? []
  it('garde l arme choisie quand la liste la propose', () => {
    expect(effectivePrecisionWeapon('br75', weapons)).toBe('br75')
  })
  it('retombe sur « Toutes armes » quand les filtres l ont retiree de la liste', () => {
    expect(effectivePrecisionWeapon('mg50', weapons)).toBe('')
  })
})

describe('choix de la ligne : arme, rôle ou « Toutes armes »', () => {
  const s = series()
  const roles = ['automatic', 'sniper']

  it('garde l’arme, sinon le rôle, sinon « Toutes armes »', () => {
    expect(effectivePrecisionChoice({ weaponId: 'br75', role: 'sniper' }, s.weapons, roles)).toEqual({ weaponId: 'br75', role: '' })
    expect(effectivePrecisionChoice({ weaponId: '', role: 'sniper' }, s.weapons, roles)).toEqual({ weaponId: '', role: 'sniper' })
    expect(effectivePrecisionChoice({ weaponId: 'gone', role: 'gone' }, s.weapons, roles)).toEqual({ weaponId: '', role: '' })
    expect(effectivePrecisionChoice({ weaponId: '', role: 'sniper' }, s.weapons, null)).toEqual({ weaponId: '', role: '' })
  })

  it('puces : « Toutes armes » puis les rôles ; pressée = rôle, ou aucune quand une arme est choisie', () => {
    const o = precisionChipOptions('Toutes armes', roles, 'fr')
    expect(o.map((x) => [x.value, x.label])).toEqual([['', 'Toutes armes'], ['automatic', 'Automatique'], ['sniper', 'Sniper']])
    expect(pressedChip({ weaponId: '', role: '' })).toBe('')
    expect(pressedChip({ weaponId: '', role: 'sniper' })).toBe('sniper')
    expect(o.map((x) => x.value)).not.toContain(pressedChip({ weaponId: 'br75', role: '' }))
  })

  it('un rôle hors manifeste s’écrit tel quel, jamais en clé brute', () => {
    expect(precisionRoleLabel('zeta', 'fr')).toBe('zeta')
    expect(precisionRoleLabel('sidearm', 'en')).toBe('Sidearm')
  })

  it('la liste d’armes ne reprend pas « Toutes armes »', () => {
    expect(pickableWeapons(s.weapons).map((w) => w.weapon_id)).toEqual(['br75', 'sidekick'])
  })

  it('rôle sans tir : texte du rôle', () => {
    const v = buildPrecisionSeriesView(series({ selected_role: 'sniper', points: [] }), 'en')
    expect(v.kind).toBe('unused')
    expect(v.message).toBe('No shots with this role in this period.')
  })
})
