import { describe, expect, it } from 'vitest'

import {
  compactContext,
  hitZoneNone,
  hitZoneNoneTip,
  hitZoneRows,
  hitZoneTip,
  hitZoneValue,
  zoneGroupHits,
  hitZonesContext,
  nextPin,
  stepLabels,
  zonesAreKnown,
} from './hitZones.logic'
import { BR75, plain } from './hitZones.testutil'

describe('hitZoneRows', () => {
  it('rend cinq zones affichées dans l’ordre, avec part et palier', () => {
    const rows = hitZoneRows(BR75)!
    expect(rows.map((r) => r.key)).toEqual(['head', 'chest', 'pelvis', 'arms', 'legs'])
    expect(rows[0]).toMatchObject({ key: 'head', hits: 703, step: 3 })
    expect(rows[0]!.share).toBeCloseTo(703 / 2067, 6)
    expect(rows.find((r) => r.key === 'pelvis')!.step).toBe(0)
  })

  it('réunit les deux bras (left_arm + right_arm) et les deux jambes (left_leg + right_leg)', () => {
    const rows = hitZoneRows({ state: 'known', hits: 100, left_arm: 7, right_arm: 11, left_leg: 3, right_leg: 20, head: 59 })!
    expect(rows.find((r) => r.key === 'arms')).toMatchObject({ hits: 18, share: 0.18, step: 1 })
    expect(rows.find((r) => r.key === 'legs')).toMatchObject({ hits: 23, share: 0.23, step: 2 })
    expect(zoneGroupHits(BR75, 'arms')).toBe(170 + 180)
    expect(zoneGroupHits(BR75, 'legs')).toBe(140 + 140)
    expect(zoneGroupHits(BR75, 'head')).toBe(703)
    expect(rows.reduce((n, r) => n + r.hits, 0)).toBe(100)
  })

  it('rend null sans lecture : état inconnu, titre sans zones ou aucune touche répartie', () => {
    expect(hitZoneRows({ state: 'unknown' })).toBeNull()
    expect(hitZoneRows({ state: 'unavailable' })).toBeNull()
    expect(hitZoneRows({ state: 'known', hits: 0 })).toBeNull()
    expect(zonesAreKnown(BR75)).toBe(true)
  })

  it('compte une zone absente comme zéro touche, jamais comme inconnue', () => {
    const rows = hitZoneRows({ state: 'known', hits: 100, head: 60, none: 40 })!
    expect(rows.find((r) => r.key === 'legs')).toMatchObject({ hits: 0, share: 0, step: 0 })
  })
})

describe('textes des zones (Z6, Z12)', () => {
  const rows = hitZoneRows(BR75)

  it('écrit l’infobulle d’une zone en français et en anglais', () => {
    expect(plain(hitZoneTip('head', rows, 'fr'))).toBe('Tête · 34 % des touches (703)')
    expect(hitZoneTip('head', rows, 'en')).toBe('Head · 34% of hits (703)')
    expect(hitZoneTip('legs', rows, 'en')).toBe('Legs · 14% of hits (280)')
    expect(plain(hitZoneTip('arms', rows, 'fr'))).toBe('Bras · 17 % des touches (350)')
  })

  it('écrit l’infobulle d’une zone inconnue', () => {
    expect(hitZoneTip('head', null, 'fr')).toBe('Tête · zone inconnue, film sans zone')
    expect(hitZoneTip('head', null, 'en')).toBe('Head · zone unknown, film without zone data')
  })

  it('écrit l’infobulle de « Sans zone » sur deux lignes', () => {
    const none = hitZoneNone(BR75)!
    expect(none.hits).toBe(144)
    expect(plain(hitZoneNoneTip(none, 'fr'))).toBe(
      'Sans zone · 7 % des touches (144)\nLe film ne dit pas quelle zone a été touchée',
    )
    expect(hitZoneNoneTip(none, 'en')).toBe('No zone · 7% of hits (144)\nThe film does not say which zone was hit')
  })

  it('affiche la part d’une zone ou un tiret', () => {
    expect(plain(hitZoneValue('head', rows, 'fr'))).toBe('34 %')
    expect(hitZoneValue('head', null, 'fr')).toBe('—')
    expect(hitZoneNone({ state: 'unknown' })).toBeNull()
  })

  it('écrit le contexte gris : touches, ou tiret sans lecture', () => {
    expect(plain(hitZonesContext({ ...BR75, hits: 11208 }, 'fr'))).toBe('11 208 touches')
    expect(hitZonesContext({ ...BR75, hits: 11208 }, 'en')).toBe('11,208 hits')
    expect(hitZonesContext({ state: 'unknown' }, 'fr')).toBe('—')
    expect(compactContext('Spartan A', 'BR75')).toBe('Spartan A · BR75')
  })

  it('écrit la légende des cinq paliers', () => {
    expect(stepLabels('fr').map(plain)).toEqual(['< 10 %', '10–20 %', '20–30 %', '30–40 %', '≥ 40 %'])
    expect(stepLabels('en')).toEqual(['< 10%', '10–20%', '20–30%', '30–40%', '≥ 40%'])
  })
})

describe('nextPin', () => {
  it('épingle, remplace, retire', () => {
    expect(nextPin(null, 'head')).toBe('head')
    expect(nextPin('head', 'chest')).toBe('chest')
    expect(nextPin('head', 'head')).toBeNull()
  })
})
