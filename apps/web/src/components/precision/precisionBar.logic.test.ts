/**
 * Tests de la logique de la barre décomposée par zone (plan des zones, 4.2 et 4.5) : lignes Z13 à Z18 du
 * tableau de conformité. Le cas de référence est le BR75 de l'annexe : 4 824 tirs, 2 067 touches dont 703 à la
 * tête (34 %).
 */
import { describe, expect, it } from 'vitest'

import { BR75 as BR75_ZONES, plain } from '@/components/hitzones/hitZones.testutil'
import { zoneRampColor } from '@/lib/accessibility/zoneRamp'

import {
  PRECISION_SEGMENT_FILL,
  precisionBarAriaLabel,
  precisionBarSegments,
  precisionCaption,
  precisionFillStyle,
  precisionLegendKeys,
  precisionLegendLabel,
  precisionLegendSwatch,
  precisionMissTip,
  precisionSegmentTip,
  precisionZoneView,
} from './precisionBar.logic'
import { precisionLineRow, precisionOffRow } from './precisionBlock.logic'
import type { PrecisionLine } from '@/lib/api/types'

const LINE: PrecisionLine = {
  weapon_id: 'br75',
  label: 'BR75',
  shots: 4824,
  hits: 2067.2,
  accuracy: 2067.2 / 4824,
  head: { state: 'known', head_hits: 703, share: 703 / 2067 },
  zones: BR75_ZONES,
}
const ACCURACY_PCT = (2067.2 / 4824) * 100
const withZones = (zones: PrecisionLine['zones'], head = LINE.head): PrecisionLine => ({ ...LINE, zones, head })
const UNKNOWN = withZones({ state: 'unknown' }, { state: 'unknown' })
const UNAVAILABLE = withZones({ state: 'unavailable' }, { state: 'unavailable' })
const NOZONE = withZones({ state: 'known', hits: 140, none: 140 })
const PAINT = { palette: 'default', theme: 'light' } as const

describe('Z13 — huit segments dans l’ordre, largeurs sur les tirs', () => {
  const segs = precisionBarSegments(LINE)

  it('tête, torse, bassin, bras gauche, bras droit, jambe gauche, jambe droite, sans zone', () => {
    expect(segs.map((s) => s.kind)).toEqual([
      'head',
      'chest',
      'pelvis',
      'left_arm',
      'right_arm',
      'left_leg',
      'right_leg',
      'none',
    ])
  })

  it('largeur = précision × part de la zone ; la somme égale la précision, le reste est le manqué', () => {
    expect(ACCURACY_PCT).toBeCloseTo(42.85, 2)
    expect(segs[0].widthPct).toBeCloseTo((ACCURACY_PCT * 703) / 2067, 6)
    expect(segs[0].widthPct).toBeCloseTo(14.57, 2)
    expect(segs[1].widthPct).toBeCloseTo((ACCURACY_PCT * 480) / 2067, 6)
    expect(segs.reduce((n, s) => n + s.widthPct, 0)).toBeCloseTo(ACCURACY_PCT, 6)
  })

  it('une zone absente vaut zéro et le trait net ne se pose qu’après un segment visible', () => {
    const partial = precisionBarSegments(withZones({ state: 'known', hits: 100, chest: 60, right_arm: 40 }))
    expect(partial.find((s) => s.kind === 'head')?.widthPct).toBe(0)
    expect(partial.filter((s) => s.separator).map((s) => s.kind)).toEqual(['right_arm'])
    expect(precisionBarSegments(LINE).map((s) => s.separator)).toEqual([false, true, true, true, true, true, true, true])
  })

  it('une précision hors de 0..1 ne déborde pas de la piste', () => {
    const total = precisionBarSegments({ ...LINE, accuracy: 1.4 }).reduce((n, s) => n + s.widthPct, 0)
    expect(total).toBeCloseTo(100, 6)
  })
})

describe('Z14 — couleurs par palier, hachures à droite', () => {
  it('tête = jeton de tête ; torse 4, bassin 2, bras gauche 0, bras droit 0 hachuré, jambe gauche 3, jambe droite 3 hachurée', () => {
    expect(PRECISION_SEGMENT_FILL.head).toEqual({ token: 'precision-head' })
    expect(PRECISION_SEGMENT_FILL.chest).toEqual({ step: 4, hatched: false })
    expect(PRECISION_SEGMENT_FILL.pelvis).toEqual({ step: 2, hatched: false })
    expect(PRECISION_SEGMENT_FILL.left_arm).toEqual({ step: 0, hatched: false })
    expect(PRECISION_SEGMENT_FILL.right_arm).toEqual({ step: 0, hatched: true })
    expect(PRECISION_SEGMENT_FILL.left_leg).toEqual({ step: 3, hatched: false })
    expect(PRECISION_SEGMENT_FILL.right_leg).toEqual({ step: 3, hatched: true })
    expect(PRECISION_SEGMENT_FILL.none).toEqual({ token: 'precision-unknown' })
  })

  it('le style vient du jeton ou de la rampe de la palette et du thème', () => {
    expect(precisionFillStyle('head', PAINT)).toEqual({ backgroundColor: 'var(--ac-precision-head)' })
    expect(precisionFillStyle('chest', PAINT)).toEqual({ backgroundColor: zoneRampColor('default', 'light', 4) })
    expect(precisionFillStyle('chest', { palette: 'cividis', theme: 'dark' })).toEqual({
      backgroundColor: zoneRampColor('cividis', 'dark', 4),
    })
  })

  it('hachures à 135°, 45 % de fond de carte', () => {
    const style = precisionFillStyle('right_leg', PAINT)
    expect(style.backgroundColor).toBeUndefined()
    expect(style.backgroundImage).toBe(
      `repeating-linear-gradient(135deg, ${zoneRampColor('default', 'light', 3)} 0 3.3px, var(--card) 3.3px 6px)`,
    )
  })
})

describe('Z15 — barres grise, bleue et grise « sans zone »', () => {
  it('zones inconnues : un segment gris de la largeur de la précision', () => {
    const segs = precisionBarSegments(UNKNOWN)
    expect(segs).toEqual([{ kind: 'unknown', widthPct: ACCURACY_PCT, separator: false }])
  })

  it('zones inconnues ou titre sans zones : gris, sauf titre sans zones', () => {
    expect(precisionBarSegments({ ...LINE, zones: { state: 'unknown' } }).map((s) => s.kind)).toEqual(['unknown'])
    expect(precisionBarSegments({ ...LINE, zones: { state: 'unavailable' }, head: { state: 'unavailable' } }).map((s) => s.kind)).toEqual(['hit'])
  })

  it('titre sans zones : un segment bleu', () => {
    expect(precisionBarSegments(UNAVAILABLE)).toEqual([{ kind: 'hit', widthPct: ACCURACY_PCT, separator: false }])
    expect(PRECISION_SEGMENT_FILL.hit).toEqual({ token: 'precision-body' })
  })

  it('arme sans aucune zone (D-13) : un segment gris', () => {
    expect(precisionZoneView(NOZONE).state).toBe('nozone')
    expect(precisionBarSegments(NOZONE).map((s) => s.kind)).toEqual(['unknown'])
  })

  it('état known sans touche : inconnu, jamais 100 % sans zone', () => {
    expect(precisionZoneView(withZones({ state: 'known', hits: 0 })).state).toBe('unknown')
  })
})

describe('Z16 — petit texte', () => {
  it('têtes 34 % des touches avec le carré de tête', () => {
    expect(precisionCaption(LINE, 'fr')).toEqual({ dot: true, text: `têtes 34 % des touches`.replace(' %', ' %') })
    expect(precisionCaption(LINE, 'en')).toEqual({ dot: true, text: 'heads 34% of hits' })
  })

  it('têtes —, sans zone, rien sous un titre sans zones', () => {
    expect(precisionCaption(UNKNOWN, 'fr')).toEqual({ dot: false, text: 'têtes —' })
    expect(precisionCaption(NOZONE, 'fr')).toEqual({ dot: false, text: 'sans zone' })
    expect(precisionCaption(NOZONE, 'en')).toEqual({ dot: false, text: 'no zone' })
    expect(precisionCaption(UNAVAILABLE, 'fr')).toBeNull()
  })
})

describe('Z17 — légende', () => {
  const r = (line: PrecisionLine) => precisionLineRow(line, 'fr')

  it('neuf entrées : sept zones, sans zone, manqué', () => {
    const keys = precisionLegendKeys([r(LINE)], true)
    expect(keys).toEqual(['head', 'chest', 'pelvis', 'left_arm', 'right_arm', 'left_leg', 'right_leg', 'none', 'miss'])
    expect(keys.map((k) => precisionLegendLabel(k, 'fr'))).toEqual([
      'Tête',
      'Torse',
      'Bassin',
      'Bras gauche',
      'Bras droit',
      'Jambe gauche',
      'Jambe droite',
      'Sans zone',
      'Manqué',
    ])
    expect(keys.map((k) => precisionLegendLabel(k, 'en'))).toEqual([
      'Head',
      'Torso',
      'Pelvis',
      'Left arm',
      'Right arm',
      'Left leg',
      'Right leg',
      'No zone',
      'Missed',
    ])
  })

  it('titre sans zones : deux entrées', () => {
    const keys = precisionLegendKeys([r(UNAVAILABLE)], false)
    expect(keys).toEqual(['hit', 'miss'])
    expect(keys.map((k) => precisionLegendLabel(k, 'fr'))).toEqual(['Touché', 'Manqué'])
    expect(keys.map((k) => precisionLegendLabel(k, 'en'))).toEqual(['Hit', 'Missed'])
  })

  it('« ≈ estimé » si une ligne est approximative ; une ligne grisée ne compte pas', () => {
    expect(precisionLegendKeys([r({ ...LINE, approximate: true })], true).at(-1)).toBe('approx')
    expect(precisionLegendLabel('approx', 'fr')).toBe('≈ estimé')
    expect(precisionLegendKeys([r(LINE), precisionOffRow('x', 'X', 'film_incomplete')], true)).toHaveLength(9)
  })

  it('pastilles : celle de la zone ; ni « manqué » ni « estimé »', () => {
    expect(precisionLegendSwatch('right_arm')).toBe('right_arm')
    expect(precisionLegendSwatch('miss')).toBeNull()
    expect(precisionLegendSwatch('approx')).toBeNull()
  })
})

describe('Z18 — infobulles de segment et de piste', () => {
  const row = precisionLineRow(LINE, 'fr')
  const head = precisionBarSegments(LINE)[0]

  it('français', () => {
    expect(precisionSegmentTip(row, head, 'fr').map(plain)).toEqual([
      'BR75 · Tête',
      '703 touches : 34 % des touches, 14,6 % des tirs',
    ])
    expect(precisionMissTip(row, 'fr').map(plain)).toEqual(['BR75', '2 757 tirs manqués : 57,1 % des tirs'])
  })

  it('anglais américain', () => {
    expect(precisionSegmentTip(precisionLineRow(LINE, 'en'), head, 'en')).toEqual([
      'BR75 · Head',
      '703 hits: 34% of hits, 14.6% of shots',
    ])
    expect(precisionMissTip(precisionLineRow(LINE, 'en'), 'en')).toEqual(['BR75', '2,757 missed shots: 57.1% of shots'])
  })

  it('« Sans zone » nomme son segment', () => {
    const none = precisionBarSegments(LINE).find((s) => s.kind === 'none')!
    expect(precisionSegmentTip(row, none, 'fr').map(plain)).toEqual([
      'BR75 · Sans zone',
      '144 touches : 7 % des touches, 3,0 % des tirs',
    ])
  })
})

describe('Z18c — nom accessible de la barre', () => {
  const lines = ['BR75 · 4 824 tirs', 'Précision 42,9 %']

  it('liste les zones touchées avec leur part des touches, sans souris', () => {
    const label = precisionBarAriaLabel(LINE, lines, 'fr')
    expect(label.startsWith('BR75 · 4 824 tirs. Précision 42,9 %. Zones touchées : Tête 34')).toBe(true)
    expect(label).toContain('Torse 23')
    expect(label).toContain('Sans zone 7')
    expect(precisionBarAriaLabel(LINE, lines, 'en')).toContain('. Hit zones: Head 34')
  })

  it('zones inconnues, sans zone ou titre sans zones : les lignes seules', () => {
    for (const line of [UNKNOWN, NOZONE, UNAVAILABLE]) {
      expect(precisionBarAriaLabel(line, lines, 'fr')).toBe(lines.join('. '))
    }
  })
})

describe('Z18b — infobulle sur un périmètre mêlé', () => {
  it('« % des tirs » = précision × part de la zone dans les touches, comme la largeur du segment', () => {
    // 4 824 tirs et 2 067 touches au total, mais zones lues sur 1 000 touches seulement (moitié à la tête).
    const mixed = withZones({ state: 'known', hits: 1000, head: 500, none: 500 }, { state: 'known', head_hits: 500, share: 0.5 })
    const head = precisionBarSegments(mixed)[0]
    const tip = precisionSegmentTip(precisionLineRow(mixed, 'fr'), head, 'fr').map(plain)
    expect(tip[1]).toBe('500 touches : 50 % des touches, 21,4 % des tirs')
    expect(head.widthPct).toBeCloseTo(21.43, 2)
  })
})
